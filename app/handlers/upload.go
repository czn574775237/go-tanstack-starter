package handlers

import (
	appapi "go-tanstack-starter.local/internal/api"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type uploadForm struct {
	File *web.Upload `json:"file"`
}

func (f *uploadForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File))
}

// Upload stores a validated file on the configured disk (local or S3).
func Upload(r *web.Request) *web.Response {
	form, err := r.Validate[uploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	path, err := form.File.Store(r, storage.From(r).Disk("public"), "uploads")
	if err != nil {
		return web.Fail(err)
	}

	return appapi.Data(map[string]string{"path": path})
}
