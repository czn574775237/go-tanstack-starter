// Package api implements the shared JSON envelope for /api/v1.
//
// Successes are wrapped as {"data": ...}. Failures are RFC 9457
// application/problem+json with type/title/status/detail/instance and an
// errors[] array; a legacy "error" object is also included so the frontend's
// typed client can keep reading code/message/fields during the beta.
package api

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Error is a handler-visible API failure. It carries an HTTP status, a stable
// machine code, a visitor-safe message, and optional field errors.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  validation.Errors
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Status }

// Fail builds an API error with a code derived from the status.
func Fail(status int, message string) *Error {
	return &Error{Status: status, Code: Code(status), Message: message}
}

// Invalid builds a 422 error with field errors mapped to the contract.
func Invalid(fields validation.Errors) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "validation_error", Message: "The given data was invalid.", Fields: fields}
}

// Code maps a status to a stable error code for clients.
func Code(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return "unauthenticated"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusUnprocessableEntity:
		return "validation_error"
	case http.StatusConflict:
		return "conflict"
	case http.StatusTooManyRequests:
		return "too_many_requests"
	default:
		if status >= 500 {
			return "server_error"
		}

		return "request_failed"
	}
}

// Data wraps value in the success envelope.
func Data(value any) *web.Response {
	return web.JSON(struct {
		Data any `json:"data"`
	}{Data: value})
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type legacyError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  validation.Errors `json:"fields,omitempty"`
}

type problem struct {
	Type     string       `json:"type"`
	Title    string       `json:"title"`
	Status   int          `json:"status"`
	Detail   string       `json:"detail"`
	Instance string       `json:"instance"`
	Errors   []fieldError `json:"errors,omitempty"`
	Legacy   *legacyError `json:"error,omitempty"`
}

// Render converts any framework error into RFC 9457 for JSON requests.
// Returning nil for browser requests leaves Laravel's HTML pages untouched.
func Render(r *web.Request, err error) *web.Response {
	if !r.ExpectsJSON() && !r.Route().JSON {
		return nil
	}

	status := web.StatusOf(err)
	apiErr := &Error{Status: status, Code: Code(status), Message: web.PublicMessage(r, err)}
	var own *Error
	if errors.As(err, &own) {
		apiErr = own
	}
	var invalid *web.InputError
	if errors.As(err, &invalid) {
		apiErr.Status = http.StatusUnprocessableEntity
		apiErr.Code = "validation_error"
		apiErr.Message = "The given data was invalid."
		apiErr.Fields = invalid.Fields
	}

	code := apiErr.Code
	if code == "" {
		code = Code(status)
	}
	message := strings.TrimSpace(apiErr.Message)
	if message == "" {
		message = http.StatusText(status)
	}
	body := problem{
		Type: "about:blank", Title: http.StatusText(status), Status: status,
		Detail: message, Instance: r.URL.Path,
	}
	fields := apiErr.Fields
	if len(fields) > 0 {
		for _, field := range fields {
			for _, msg := range field.Messages {
				body.Errors = append(body.Errors, fieldError{Field: field.Field, Message: msg})
			}
		}
		body.Legacy = &legacyError{Code: code, Message: message, Fields: fields}
	} else if code != Code(status) || message != http.StatusText(status) {
		body.Legacy = &legacyError{Code: code, Message: message}
	}

	res := web.JSON(body).WithStatus(status)
	res.Header.Set("Content-Type", "application/problem+json")

	return res
}
