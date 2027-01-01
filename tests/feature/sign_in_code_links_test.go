package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func lastCodeLink(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()
	lastCode(t, emails)
	sent := emails.Sent[mails.SignInCode]()

	return sent[len(sent)-1].Mailable.Link
}

func TestTheLinkOfTheCodeOpensItsPageInAnyBrowser(t *testing.T) {
	for access, address := range map[models.SpaceAccess]string{
		models.InternalSpace:  "http://example.com/spaces/vinyl",
		models.SubdomainSpace: "http://vinyl.example.com",
	} {
		t.Run(string(access), func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			spaceIn(t, client, "vinyl", access, models.French)
			owner := findUser(t, client, "marie@example.com")
			askForCodeAt(client, address, owner.Email)
			link := lastCodeLink(t, emails)
			if !strings.HasPrefix(link, address+"/sign-in/code/link?") {
				t.Errorf("the link is %s", link)
			}

			path := "/sign-in/code"
			if access == models.InternalSpace {
				path = "/spaces/vinyl" + path
			}
			other := client.NewBrowser()
			other.Get(link).
				AssertRedirect(path).
				AssertInertia("Sessions/Create").
				AssertProp("email", owner.Email).
				AssertGuest()

			enterCodeAt(other, address, lastCode(t, emails)).AssertAuthenticatedAs(&owner)
		})
	}
}

func TestTheLinkOfTheCodeRevealsNeitherTheEmailNorTheCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	askForCode(client, admin.Email)
	link := lastCodeLink(t, emails)

	emails.AssertSent(func(_ mails.SignInCode, email *mail.Email) bool {
		return strings.Contains(email.Text, "Continuer la connexion: "+link)
	})
	if !strings.HasPrefix(link, "http://example.com/admin/sign-in/code/link?") {
		t.Errorf("the link is %s", link)
	}
	address, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	held, err := crypt.DecryptString(client.Context(), address.Query().Get("link"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(address.Query().Encode(), url.QueryEscape(admin.Email)) || strings.Contains(held, lastCode(t, emails)) {
		t.Errorf("the link reveals the email or holds the code: %s, %s", link, held)
	}

	client.NewBrowser().WithoutRedirects().Get(link).
		AssertRedirect("/admin/sign-in/code").
		AssertHeader("Cache-Control", "no-store").
		AssertHeader("Referrer-Policy", "no-referrer")
}

func TestRefusedLinksOfACodeLeadToTheSignInPage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "cameras", "marie@example.com")
	client.Freeze()
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	link := lastCodeLink(t, emails)
	otherValue, err := crypt.EncryptString(client.Context(), "another value")
	if err != nil {
		t.Fatal(err)
	}
	refuse := func(client *laraveltest.Client, place, link string) {
		t.Helper()
		client.NewBrowser().Get(link).AssertRedirect(place + "/sign-in").AssertInertia("SignInCodes/Create")
	}

	refuse(client, "/spaces/vinyl", "/spaces/vinyl/sign-in/code/link")
	refuse(client, "/spaces/vinyl", "/spaces/vinyl/sign-in/code/link?link=altered")
	refuse(client, "/spaces/vinyl", "/spaces/vinyl/sign-in/code/link?"+url.Values{"link": {otherValue}}.Encode())
	refuse(client, "/spaces/cameras", strings.Replace(link, "/vinyl/", "/cameras/", 1))

	client.Travel(10*time.Minute - time.Second)
	client.NewBrowser().Get(link).AssertRedirect("/spaces/vinyl/sign-in/code")
	client.Travel(time.Second)
	refuse(client, "/spaces/vinyl", link)
}
