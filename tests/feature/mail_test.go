package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"

	"app/tests"
)

func TestLocalCopiesCanSendThroughMailpit(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":     "local",
		"MAIL_MAILER": "mailpit",
	}))

	if _, err := mail.Use("mailpit").Render(client.Context(), mail.Message{Text: "Hi"}); err != nil {
		t.Fatal(err)
	}
}

func TestProductionHasNoMailpitMailer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	defer func() {
		if problem := fmt.Sprint(recover()); !strings.Contains(problem, `no mailer named "mailpit"`) {
			t.Errorf("rendering through mailpit in production recovered %s", problem)
		}
	}()
	_, _ = mail.Use("mailpit").Render(client.Context(), mail.Message{Text: "Hi"})
}
