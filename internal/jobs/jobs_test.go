package jobs

import (
	"testing"
	"time"
)

func TestJobOptionsAndRegistration(t *testing.T) {
	options := SendWelcomeEmail{}.JobOptions()
	if options.Tries != 3 || len(options.Backoff) != 2 || options.Timeout != 30*time.Second {
		t.Fatalf("unexpected job options: %+v", options)
	}
	cleanup := CleanupExpiredTokens{}.JobOptions()
	if cleanup.Tries != 2 || cleanup.Queue != "maintenance" {
		t.Fatalf("unexpected cleanup options: %+v", cleanup)
	}
	if len(All) != 2 {
		t.Fatalf("want 2 registered jobs, got %d", len(All))
	}
}
