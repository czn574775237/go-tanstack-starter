package tests

import (
	"context"
	"testing"
	"time"

	"go-tanstack-starter.local/app/mails"
	"go-tanstack-starter.local/app/models"
	"go-tanstack-starter.local/internal/authx"
	"go-tanstack-starter.local/internal/jobs"
	"go-tanstack-starter.local/internal/workflows"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"
	"go.laravel.com/workflowtest"
)

func TestJWTSignsVerifiesAndExpires(t *testing.T) {
	jwt := authx.NewJWT("unit-test-secret", time.Minute)
	token, err := jwt.IssueToken("42", []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := jwt.Parse(token, "access")
	if err != nil || claims.Sub != "42" || claims.JTI == "" || claims.IAT == 0 || claims.EXP <= claims.IAT {
		t.Fatalf("unexpected claims %+v, err %v", claims, err)
	}
	if _, err := jwt.Parse(token+"x", "access"); err == nil {
		t.Fatal("a tampered token was accepted")
	}
	now := time.Now()
	jwt.SetClock(func() time.Time { return now.Add(2 * time.Hour) })
	if _, err := jwt.Parse(token, "access"); err == nil {
		t.Fatal("an expired token was accepted")
	}
}

func TestRefreshRotationAndRevocation(t *testing.T) {
	client := New(t)
	user := seedUser(t, client, "refresh-unit@example.test", `["user"]`, "secret123")
	provider := authx.ProviderFrom(client.Context())

	access, refresh, err := provider.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if verified, err := provider.Verify(client.Context(), access); err != nil || verified.ID != user.ID {
		t.Fatalf("verify failed: %v", err)
	}
	_, rotated, err := provider.Refresh(client.Context(), refresh)
	if err != nil {
		t.Fatal(err)
	}
	if rotated == refresh {
		t.Fatal("refresh token was not rotated")
	}
	if _, _, err := provider.Refresh(client.Context(), refresh); err == nil {
		t.Fatal("the original refresh token was replayable")
	}
	if err := provider.Revoke(client.Context(), rotated); err != nil {
		t.Fatal(err)
	}
	if _, _, err := provider.Refresh(client.Context(), rotated); err == nil {
		t.Fatal("a revoked refresh token was accepted")
	}
}

func TestModelsEagerLoadingTransactionAndCacheAside(t *testing.T) {
	client := New(t)
	user := seedUser(t, client, "posts@example.test", `["user"]`, "secret123")
	ctx := client.Context()
	for _, title := range []string{"First", "Second"} {
		if err := db.Table("posts").Insert(ctx, db.Values{
			"user_id": user.ID, "title": title, "body": "body",
			"created_at": time.Now(), "updated_at": time.Now(),
		}); err != nil {
			t.Fatal(err)
		}
	}
	posts, err := model.Query[models.Post]().With("user").Get(ctx)
	if err != nil || len(posts) != 2 {
		t.Fatalf("want 2 posts, got %d (%v)", len(posts), err)
	}
	if posts[0].User == nil || posts[0].User.Email != user.Email {
		t.Fatalf("eager loading did not resolve author: %+v", posts[0])
	}

	err = db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.Table("posts").WhereEq("title", "First").Delete(tx); err != nil {
			return err
		}

		return context.Canceled
	})
	if err == nil {
		t.Fatal("a rolled-back transaction reported success")
	}
	count, err := db.Table("posts").Count(ctx)
	if err != nil || count != 2 {
		t.Fatalf("transaction committed despite error: count=%d err=%v", count, err)
	}

	client.GetJSON("/api/v1/posts/count").AssertOK().AssertJSONPath("data.count", 2)
	if err := cache.Forget(ctx, "posts:count"); err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/api/v1/posts/count").AssertOK().AssertJSONPath("data.count", 2)
}

func TestQueueFakeRecordsChainAndBatch(t *testing.T) {
	client := New(t)
	fake := queuetest.New(client)
	client.PostJSON("/api/v1/jobs/demo", map[string]any{}).AssertOK()
	fake.AssertPushed[jobs.SendWelcomeEmail]()
	fake.AssertChained[jobs.SendWelcomeEmail](jobs.CleanupExpiredTokens{})
	fake.AssertBatched(func(batch queue.Batched) bool { return batch.Name == "starter-demo" })
}

func TestQueuedWelcomeEmailIsSent(t *testing.T) {
	client := New(t)
	sent := mailtest.New(client)
	seedUser(t, client, "welcome@example.test", `["user"]`, "secret123")
	client.PostJSON("/api/v1/posts", map[string]string{"title": "Hello", "body": "World"}).AssertCreated()
	sent.AssertSent[mails.Welcome]()
}

func TestWorkflowSleepResumeAndStepReplay(t *testing.T) {
	client := New(t)
	run := workflowtest.Start(client, workflows.OnboardUser{UserID: 7, Email: "onboard@example.test"})
	run.AssertSleeping().AssertStepRan("send welcome email")
	client.Travel(time.Hour)
	run.Advance().AssertStepTries("send welcome email", 1)
	run.Resume(workflows.ApprovalToken(7), "approved").AssertCompleted()
}

type uploadBody struct {
	Data struct {
		Path string `json:"path"`
	} `json:"data"`
}

func TestUploadStoresFileOnConfiguredDisk(t *testing.T) {
	client := New(t, laraveltest.FakeDisk("public"))
	res := client.Upload("/api/v1/uploads", nil, webtest.FakeImage("file", "hello.png", 2, 2)).AssertOK()
	body := res.JSON[uploadBody]()
	if body.Data.Path == "" {
		t.Fatalf("no upload path returned: %s", res.Body)
	}
	exists, err := storage.From(client.Context()).Disk("public").Exists(client.Context(), body.Data.Path)
	if err != nil || !exists {
		t.Fatalf("uploaded file missing at %s: %v", body.Data.Path, err)
	}
}
