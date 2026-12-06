// Package features declares the starter's feature flags.
package features

import (
	"context"

	"go.laravel.com/feature"
)

// AdminDashboard gates the admin area. It is real, evaluated on first use and
// persisted in the configured feature store.
var AdminDashboard = feature.Define("admin_dashboard", func(ctx context.Context, scope feature.Global) (bool, error) {
	return true, nil
})

var All = []feature.Definition{AdminDashboard}
