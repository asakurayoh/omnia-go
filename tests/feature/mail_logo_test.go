package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/mail"

	"app/mails"
	"app/tests"
)

func TestEveryEmailShowsTheLogo(t *testing.T) {
	client := tests.New(t)

	for _, mailable := range []mail.Mailable{
		mails.SignInCode{Code: "K7M4QX", Link: "http://example.com/admin/sign-in/code/link?link=x"},
		mails.SpaceCreated{Address: "http://example.com/spaces/vinyl", Owner: "marie@example.com"},
	} {
		email, err := mail.Render(client.Context(), mailable)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(email.HTML, `<img src="cid:logo" alt="Omnia"`) {
			t.Errorf("%T doesn't show the logo: %s", mailable, email.HTML)
		}
		if len(email.Attachments) != 1 || email.Attachments[0].ContentID() != "logo" || email.Attachments[0].ContentType() != "image/png" {
			t.Errorf("%T doesn't hold the logo: %v", mailable, email.Attachments)
		}
		if strings.Contains(email.Text, "cid:") {
			t.Errorf("the text of %T mentions the image: %s", mailable, email.Text)
		}
	}
}
