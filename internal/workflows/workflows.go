// Package workflows holds durable multi-step workflows.
package workflows

import (
	"context"
	"fmt"
	"time"

	"go-tanstack-starter.local/app/mails"

	"go.laravel.com/mail"
	"go.laravel.com/workflow"
)

// OnboardUser demonstrates a multi-step run with a sleep and a resumable
// external signal. Every advance replays the journal, so completed steps run
// exactly once even across worker restarts.
type OnboardUser struct {
	UserID int64
	Email  string
}

// ApprovalToken names the external signal that resumes the wait step.
func ApprovalToken(userID int64) workflow.Token[string] {
	return workflow.Token[string](fmt.Sprintf("onboarding.%d.approval", userID))
}

func (w OnboardUser) Handle(run *workflow.Run) error {
	if err := run.Do("send welcome email", func(ctx context.Context) error {
		return mail.To(mail.Addr(w.Email)).Send(ctx, mails.Welcome{Email: w.Email, Name: "member"})
	}); err != nil {
		return err
	}
	if err := run.Sleep(time.Hour); err != nil {
		return err
	}
	_, err := run.WaitFor(ApprovalToken(w.UserID))

	return err
}

// All lists zero values for every workflow in this package.
var All = []any{OnboardUser{}}
