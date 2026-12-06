package handlers

import (
	"context"
	"net/http"
	"time"

	"go-tanstack-starter.local/app/models"
	"go-tanstack-starter.local/app/policies"
	appapi "go-tanstack-starter.local/internal/api"
	"go-tanstack-starter.local/internal/jobs"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Health is the single-port liveness endpoint.
func Health(*web.Request) *web.Response {
	return appapi.Data(map[string]string{"status": "ok"})
}

type postForm struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *postForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

// Posts demonstrates a generic model query with eager-loaded author.
func Posts(r *web.Request) *web.Response {
	params := appapi.ParsePage(r, 100)
	total, err := model.Query[models.Post]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	posts, err := model.Query[models.Post]().With("user").OrderByDesc("id").
		Limit(params.PerPage).Offset(params.Offset).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	params.Total = total

	return appapi.Paged(posts, params)
}

// ShowPost is an example resource with an owner policy: user A cannot read
// user B's post, while an admin can.
func ShowPost(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}
	post, err := model.Find[models.Post](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewPost(&post)); err != nil {
		return web.Fail(err)
	}

	return appapi.Data(post)
}

// StorePost writes inside a transaction, invalidates the cache-aside entry,
// and dispatches an example queued job.
func StorePost(r *web.Request) *web.Response {
	form, err := r.Validate[postForm]()
	if err != nil {
		return web.Fail(err)
	}
	var post models.Post
	err = db.Transaction(r, func(ctx context.Context) error {
		post = models.Post{Title: form.Title, Body: form.Body}
		if err := model.Create(ctx, &post); err != nil {
			return err
		}
		_, err := queue.Dispatch(ctx, jobs.SendWelcomeEmail{Email: "noreply@example.test", UserID: post.UserID})

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := cache.Forget(r, "posts:count"); err != nil {
		return web.Fail(err)
	}

	return appapi.Data(post).WithStatus(http.StatusCreated)
}

// PostsCount is a cache-aside read backed by the configured cache store.
func PostsCount(r *web.Request) *web.Response {
	count, err := cache.Remember(r, "posts:count", time.Minute, func(ctx context.Context) (int, error) {
		return db.Table("posts").Count(ctx)
	})
	if err != nil {
		return web.Fail(err)
	}

	return appapi.Data(map[string]int{"count": count})
}
