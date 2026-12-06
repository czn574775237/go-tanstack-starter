package features_test

import (
	"testing"

	"go-tanstack-starter.local/internal/features"
	"go-tanstack-starter.local/tests"

	"go.laravel.com/feature"
)

func TestAdminDashboardFlagIsRealAndPersisted(t *testing.T) {
	client := tests.New(t)
	active, err := feature.Active(client.Context(), features.AdminDashboard)
	if err != nil || !active {
		t.Fatalf("flag should be active: %v %v", active, err)
	}
	if len(features.All) != 1 || features.All[0].Name() != "admin_dashboard" {
		t.Fatalf("unexpected flag registration: %+v", features.All)
	}
}
