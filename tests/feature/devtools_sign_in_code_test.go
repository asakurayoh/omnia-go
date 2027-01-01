package feature_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const mailedCodePath = "/admin/sign-in/code/mailpit"

// mailpit answers as Mailpit does once it received the emails that the application sent.
type mailpit struct {
	emails *mailtest.Fake
	api    *httpclienttest.Fake
}

func fakeMailpit(client *laraveltest.Client) mailpit {
	box := mailpit{emails: mailtest.New(client), api: httpclienttest.New(client)}
	box.api.Respond("127.0.0.1:8025/api/v1/*", httpclienttest.AnswerFunc(box.answer)).PreventStrayRequests()

	return box
}

func (box mailpit) answer(request *httpclienttest.Request) httpclienttest.Answer {
	sent := box.emails.Sent[mails.SignInCode]()
	if id, ok := strings.CutPrefix(request.URL, "http://127.0.0.1:8025/api/v1/message/"); ok {
		var index int
		if _, err := fmt.Sscan(id, &index); err != nil || index >= len(sent) {
			return httpclienttest.Status(404)
		}

		return httpclienttest.JSON(map[string]any{"Text": sent[index].Email.Text})
	}

	// Newest first, and whatever the address: the application checks it.
	messages := []any{}
	for index, email := range slices.Backward(sent) {
		to := []any{}
		for _, recipient := range email.Email.To {
			to = append(to, map[string]string{"Address": recipient.Email})
		}
		messages = append(messages, map[string]any{"ID": fmt.Sprint(index), "To": to})
	}

	return httpclienttest.JSON(map[string]any{"messages": messages})
}

func local(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "MAIL_MAILER": "mailpit"}))
}

func assertMailedCode(client *laraveltest.Client, address, code string) {
	client.Get(address).
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSON(map[string]any{"code": code})
}

func TestTheDevtoolsReadTheCodeWithoutUsingItUp(t *testing.T) {
	client := local(t)
	box := fakeMailpit(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	other := client.Create(factories.User.State(factories.SuperAdmin))
	askForCode(client, admin.Email)
	code := lastCode(t, box.emails)
	askForCode(client.NewBrowser(), other.Email)

	for range models.SignInCodeTries + 1 {
		assertMailedCode(client, mailedCodePath, code)
	}

	box.api.AssertSent(func(request *httpclienttest.Request) bool {
		return strings.Contains(request.URL, "/search?") && strings.Contains(request.URL, "to%3A%22")
	})
	client.AssertDatabaseHas("sign_in_codes", map[string]any{"email": admin.Email, "failed_tries": 0})
	client.Get("/admin/sign-in/code").AssertInertia("Sessions/Create")
	enterCode(client, code).AssertAuthenticatedAs(&admin)
}

func TestTheDevtoolsShowOnlyACodeThatStillWorks(t *testing.T) {
	client := local(t)
	box := fakeMailpit(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	client.Freeze()

	askForCode(client, admin.Email)
	replaced := lastCode(t, box.emails)
	askForCode(client, admin.Email)
	code := lastCode(t, box.emails)
	if code == replaced {
		t.Skip("the same code was drawn twice")
	}
	assertMailedCode(client, mailedCodePath, code)

	client.Travel(10 * time.Minute)
	assertMailedCode(client, mailedCodePath, "")

	askForCode(client, admin.Email)
	for range models.SignInCodeTries {
		enterCode(client, wrongCode(lastCode(t, box.emails)))
	}
	assertMailedCode(client, mailedCodePath, "")

	vinyl := ownedSpace(t, client, "vinyl", admin.Email)
	askForCodeAt(client, vinyl.Path(), admin.Email)
	other := askedForCode(client, vinyl, admin.Email)
	enterCodeAt(client, vinyl.Path(), lastCode(t, box.emails)).AssertAuthenticatedAs(&admin)
	assertMailedCode(other, vinyl.Path()+"/sign-in/code/mailpit", "")
}

func TestTheDevtoolsShowTheCodeOfThePlaceOnly(t *testing.T) {
	client := local(t)
	box := fakeMailpit(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	ownedSpace(t, client, "vinyl", admin.Email)
	subdomainSpace(t, client, "acme", admin.Email)
	domainSpace(t, client, "stamps", "collection-acme.test", admin.Email)

	// Each host has its own session, as in a browser.
	visitors := map[string]*laraveltest.Client{
		"/admin": client, "/spaces/vinyl": client,
		subdomainAddress: client.NewBrowser(), domainAddress: client.NewBrowser(),
	}
	codes := map[string]string{}
	for place, visitor := range visitors {
		askForCodeAt(visitor, place, admin.Email)
		codes[place] = lastCode(t, box.emails)
	}

	// All but one have newer emails of other places before theirs.
	for place, visitor := range visitors {
		assertMailedCode(visitor, place+"/sign-in/code/mailpit", codes[place])
	}
}

func TestTheDevtoolsShowNoCodeToAnEmailWithoutAccess(t *testing.T) {
	client := local(t)
	box := fakeMailpit(client)
	member := client.Create(factories.User)
	askForCode(client, member.Email)

	assertMailedCode(client, mailedCodePath, "")
	box.emails.AssertNothingSent()
}

func TestTheDevtoolsShowNoCodeWhenMailpitFails(t *testing.T) {
	answers := map[string]httpclienttest.Answer{
		"down":      httpclienttest.FailedConnection(),
		"error":     httpclienttest.Status(500),
		"garbage":   httpclienttest.Text("<html>"),
		"empty":     httpclienttest.JSON(map[string]any{}),
		"malformed": nil,
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			client := local(t)
			emails := mailtest.New(client)
			admin := client.Create(factories.User.State(factories.SuperAdmin))
			askForCode(client, admin.Email)
			if answer == nil {
				answer = httpclienttest.AnswerFunc(func(request *httpclienttest.Request) httpclienttest.Answer {
					if strings.Contains(request.URL, "/search") {
						return httpclienttest.JSON(map[string]any{"messages": []any{map[string]any{
							"ID": "1", "To": []any{map[string]string{"Address": admin.Email}},
						}}})
					}

					// The right code, but not alone on its line.
					return httpclienttest.JSON(map[string]any{"Text": "code: " + lastCode(t, emails)})
				})
			}
			httpclienttest.New(client).Respond("*", answer)

			assertMailedCode(client, mailedCodePath, "")
		})
	}
}

func TestTheDevtoolsAskMailpitNothingWithAnotherMailer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	mailtest.New(client)
	api := httpclienttest.New(client)
	askForCode(client, client.Create(factories.User.State(factories.SuperAdmin)).Email)

	assertMailedCode(client, mailedCodePath, "")
	api.AssertNothingSent()
}

func TestTheMailedCodeNeedsAnEmail(t *testing.T) {
	client := local(t)

	client.Get(mailedCodePath).AssertRedirect("/admin/sign-in")
}

func TestTheMailedCodeHasNoRouteOutsideLocal(t *testing.T) {
	for _, environment := range []string{"testing", "production"} {
		t.Run(environment, func(t *testing.T) {
			client := inEnvironment(t, environment)
			ownedSpace(t, client, "vinyl", "marie@example.com")
			subdomainSpace(t, client, "acme", "marie@example.com")
			client.WithSession(map[string]any{"place:admin:email": "marie@example.com"})

			for _, place := range []string{"/admin", "/spaces/vinyl", subdomainAddress} {
				client.Get(place + "/sign-in/code/mailpit").AssertNotFound()
			}
		})
	}
}
