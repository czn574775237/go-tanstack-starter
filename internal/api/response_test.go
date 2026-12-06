package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func TestCodesAndEnvelopes(t *testing.T) {
	if Code(401) != "unauthenticated" || Code(403) != "forbidden" || Code(422) != "validation_error" || Code(500) != "server_error" {
		t.Fatal("unexpected error codes")
	}
	data := Data(map[string]string{"status": "ok"})
	if !strings.Contains(string(data.Body), `"data":{"status":"ok"}`) {
		t.Fatalf("unexpected success envelope: %s", data.Body)
	}
	err := Fail(http.StatusConflict, "Already exists.")
	if err.StatusCode() != 409 || err.Error() != "Already exists." {
		t.Fatalf("unexpected error: %+v", err)
	}
	invalid := Invalid(validation.Errors{{Field: "email", Messages: []string{"required"}}})
	if invalid.Status != 422 || len(invalid.Fields) != 1 {
		t.Fatalf("unexpected validation error: %+v", invalid)
	}
}

func TestRenderProducesRFC9457(t *testing.T) {
	req := web.NewRequest(httptest.NewRequest("GET", "/api/v1/things", nil))
	req.SetRoute(web.Route{JSON: true})
	res := Render(req, Fail(http.StatusForbidden, "Not permitted."))
	if res.Status != http.StatusForbidden || res.Header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("unexpected problem response: %d %v", res.Status, res.Header)
	}
	for _, field := range []string{`"type":"about:blank"`, `"title":"Forbidden"`, `"status":403`, `"detail":"Not permitted."`, `"instance":"/api/v1/things"`} {
		if !strings.Contains(string(res.Body), field) {
			t.Fatalf("problem body is missing %s: %s", field, res.Body)
		}
	}

	invalid := &web.InputError{Fields: validation.Errors{{Field: "email", Messages: []string{"The email field is required."}}}}
	res = Render(req, invalid)
	if res.Status != 422 || !strings.Contains(string(res.Body), `"field":"email"`) {
		t.Fatalf("field errors missing: %s", res.Body)
	}
}

func TestRenderLeavesBrowserRequestsAlone(t *testing.T) {
	req := web.NewRequest(httptest.NewRequest("GET", "/admin", nil))
	if res := Render(req, Fail(http.StatusNotFound, "missing")); res != nil {
		t.Fatalf("browser requests should use Laravel's HTML errors, got %d", res.Status)
	}
}
