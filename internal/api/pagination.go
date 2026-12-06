package api

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"
)

// PageParams is the parsed page/per_page query for list endpoints.
type PageParams struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Offset  int `json:"-"`
	Total   int `json:"total"`
}

// ParsePage reads page and per_page from the query string, clamping per_page
// to max and rejecting values outside 1..max.
func ParsePage(r *web.Request, max int) PageParams {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	per, err := strconv.Atoi(r.URL.Query().Get("per_page"))
	if err != nil || per < 1 {
		per = 20
	}
	if per > max {
		per = max
	}

	return PageParams{Page: page, PerPage: per, Offset: (page - 1) * per}
}

// Paged wraps items and pagination metadata in the success envelope.
func Paged(items any, params PageParams) *web.Response {
	return Data(struct {
		Items   any `json:"items"`
		Page    int `json:"page"`
		PerPage int `json:"per_page"`
		Total   int `json:"total"`
	}{items, params.Page, params.PerPage, params.Total})
}

// BadPage is the response for an out-of-range page number.
func BadPage() *web.Response {
	return web.Fail(Fail(http.StatusBadRequest, "Invalid page parameters."))
}
