package feature_test

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/places"
	"app/tests"
)

const (
	codeRefused     = "Ce code est erroné ou expiré. Réessayez ou demandez-en un nouveau."
	tooManyCodes    = "Vous avez demandé trop de codes. Réessayez dans quelques minutes."
	tooManyAttempts = "Vous avez fait trop d’essais. Réessayez dans quelques minutes."
)

func askForCode(client *laraveltest.Client, email string) *webtest.Response {
	return askForCodeAt(client, "/admin", email)
}

func askForCodeAt(client *laraveltest.Client, place, email string) *webtest.Response {
	return client.From(place+"/sign-in").Post(place+"/sign-in", url.Values{"email": {email}})
}

func enterCode(client *laraveltest.Client, code string) *webtest.Response {
	return enterCodeAt(client, "/admin", code)
}

func enterCodeAt(client *laraveltest.Client, place, code string) *webtest.Response {
	return client.From(place+"/sign-in/code").Post(place+"/sign-in/code", url.Values{"code": {code}})
}

func lastCode(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	sent := emails.Sent[mails.SignInCode]()
	if len(sent) == 0 {
		t.Fatal("no code was sent")
	}

	return sent[len(sent)-1].Mailable.Code
}

// wrongCode returns a well-formed code other than this one.
func wrongCode(code string) string {
	if code == "ACDEF3" {
		return "ACDEF4"
	}

	return "ACDEF3"
}

func TestSuperAdminsSignInWithTheEmailedCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	client.Get("/admin/sign-in").
		AssertOK().
		AssertInertia("SignInCodes/Create").
		AssertTitle("Se connecter · Omnia").
		AssertProp("place", map[string]string{"name": "Atrium", "path": "/admin"})

	askForCode(client, " "+strings.ToUpper(admin.Email)+" ").
		AssertRedirect("/admin/sign-in/code").
		AssertInertia("Sessions/Create").
		AssertTitle("Consultez vos courriels · Omnia").
		AssertProp("email", admin.Email).
		AssertProp("code", map[string]any{"characters": "ACDEFHJKMNPQRTVWXY34679", "length": 6, "minutes": 10})

	code := lastCode(t, emails)
	emails.AssertSent(func(_ mails.SignInCode, email *mail.Email) bool {
		return email.HasTo(admin.Email) &&
			!strings.Contains(email.Subject, code) &&
			strings.Contains(email.Text, code) &&
			strings.Contains(email.Text, "Entrez ce code sur la page de connexion.") &&
			strings.Contains(email.Text, "10 minutes") &&
			strings.Contains(email.Text, "ignorez ce courriel")
	})

	enterCode(client, code).
		AssertRedirect("/admin").
		AssertAuthenticatedAs(&admin).
		AssertInertia("Homes/Show")

	client.Get("/admin/profile").
		AssertOK().
		AssertInertia("Profiles/Show").
		AssertProp("email", admin.Email).
		AssertProp("role", "super_admin")
}

func TestTheCodeIsAcceptedInLowerCaseAndWithSpacesAround(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	askForCode(client, admin.Email)

	enterCode(client, " "+strings.ToLower(lastCode(t, emails))+" ").AssertAuthenticatedAs(&admin)
}

func TestSigningInGivesTheSessionANewID(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	before := askForCode(client, admin.Email).Request.Session().ID()
	after := enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin).Request.Session().ID()

	if after == before {
		t.Error("the session kept its ID")
	}
}

func TestEmailsWithoutAccessGetTheSameAnswersAndNoCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	member := client.Create(factories.User)

	answers := func(email string) string {
		visitor := client.NewBrowser()
		asked := askForCode(visitor, email).
			AssertRedirect("/admin/sign-in/code").
			AssertInertia("Sessions/Create").
			AssertProp("email", email).
			AssertValid()
		refused := enterCode(visitor, "ACDEF").AssertInvalidMessage("code", codeRefused).AssertGuest()

		// Each page quotes the email, and nothing else may differ.
		return strings.ReplaceAll(fmt.Sprint(asked.Prop[map[string]any]("errors"), refused.Prop[map[string]any]("errors"),
			asked.Prop[map[string]any]("place"), asked.Prop[string]("email")), email, "EMAIL")
	}

	want := answers(admin.Email)
	emails.AssertSentTimes[mails.SignInCode](1)

	for _, email := range []string{member.Email, "nobody@example.com"} {
		if got := answers(email); got != want {
			t.Errorf("answers for %s = %s, want %s", email, got, want)
		}
	}
	emails.AssertSentTimes[mails.SignInCode](1)
	client.AssertDatabaseCount("sign_in_codes", 3)
}

func TestTheEmailMustBeValid(t *testing.T) {
	client := tests.New(t)

	askForCode(client, "marie").AssertInvalid("email")
	askForCode(client, "").AssertInvalid("email")

	client.AssertDatabaseEmpty("sign_in_codes")
}

func TestWrongCodesAreRefusedAndNotKeptInTheSession(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	askForCode(client, client.Create(factories.User.State(factories.SuperAdmin)).Email)

	enterCode(client, wrongCode(lastCode(t, emails))).
		AssertRedirect("/admin/sign-in/code").
		AssertInvalidMessage("code", codeRefused).
		AssertSessionMissing("_old_input.code").
		AssertGuest()
}

func TestCodesExpireAfterTenMinutes(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	client.Freeze()

	askForCode(client, admin.Email)
	client.Travel(10 * time.Minute)
	enterCode(client, lastCode(t, emails)).AssertInvalidMessage("code", codeRefused).AssertGuest()

	askForCode(client, admin.Email)
	client.Travel(10*time.Minute - time.Second)
	enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
}

func TestACodeWorksOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
	owner := findUser(t, client, "marie@example.com")
	askForCodeAt(client, vinyl.Path(), owner.Email)
	code := lastCode(t, emails)
	other := askedForCode(client, vinyl, owner.Email)

	enterCodeAt(client, vinyl.Path(), code).AssertAuthenticatedAs(&owner)
	enterCodeAt(other, vinyl.Path(), code).AssertInvalidMessage("code", codeRefused).AssertGuest()
}

// askedForCode returns another browser at the page of the code, without sending a newer one.
func askedForCode(client *laraveltest.Client, space models.Space, email string) *laraveltest.Client {
	return client.NewBrowser().WithSession(map[string]any{places.OfSpace(&space).SessionKey("email"): email})
}

func TestANewCodeCancelsTheOldOne(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	askForCode(client, admin.Email)
	old := lastCode(t, emails)
	askForCode(client, admin.Email)

	enterCode(client, old).AssertInvalidMessage("code", codeRefused).AssertGuest()
	enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
}

func TestFiveWrongTriesBlockTheCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	askForCode(client, admin.Email)
	for range 4 {
		enterCode(client, wrongCode(lastCode(t, emails))).AssertInvalidMessage("code", codeRefused)
	}
	enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
	client.Post("/admin/sign-out", nil)

	askForCode(client, admin.Email)
	for range 5 {
		enterCode(client, wrongCode(lastCode(t, emails))).AssertInvalidMessage("code", codeRefused)
	}
	enterCode(client, lastCode(t, emails)).AssertInvalidMessage("code", codeRefused).AssertGuest()

	askForCode(client, admin.Email)
	enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
}

func TestACodeWorksOnlyForItsEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	first := client.Create(factories.User.State(factories.SuperAdmin))
	second := client.Create(factories.User.State(factories.SuperAdmin))

	askForCode(client, first.Email)
	code := lastCode(t, emails)
	askForCode(client, second.Email)

	enterCode(client, code).AssertInvalidMessage("code", codeRefused).AssertGuest()
}

func TestLosingTheRoleBeforeEnteringTheCodeRefusesIt(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	askForCode(client, admin.Email)
	removeRole(t, client, &admin)

	enterCode(client, lastCode(t, emails)).AssertInvalidMessage("code", codeRefused).AssertGuest()
}

func TestTheCodePageNeedsAnEmail(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/sign-in/code").AssertRedirect("/admin/sign-in")
	enterCode(client, "ACDEF3").AssertRedirect("/admin/sign-in")
}

func TestRequestsForCodesAreLimitedPerEmail(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	mailtest.New(client)

	for network, email := range []string{admin.Email, "nobody@example.com"} {
		visitor := client.NewBrowser().WithIP(fmt.Sprintf("203.0.113.%d", network))
		for range 5 {
			askForCode(visitor, email).AssertValid()
		}
		askForCode(visitor, strings.ToUpper(email)).
			AssertRedirect("/admin/sign-in").
			AssertOK().
			AssertInvalidMessage("email", tooManyCodes)
		askForCode(visitor, "other-"+email).AssertValid()
	}

	client.Travel(3 * time.Minute)
	askForCode(client, admin.Email).AssertValid()
}

func TestRequestsForCodesAreLimitedPerNetwork(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)

	for i := range 20 {
		askForCode(client, fmt.Sprintf("person%d@example.com", i)).AssertValid()
	}

	askForCode(client, "last@example.com").AssertInvalidMessage("email", tooManyCodes)
	askForCode(client.WithIP("203.0.113.7"), "last@example.com").AssertValid()
}

func TestTriesAreLimitedPerNetwork(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	askForCode(client, "nobody@example.com")

	for range 30 {
		enterCode(client, "ACDEF3").AssertInvalidMessage("code", codeRefused)
	}

	enterCode(client, "ACDEF3").AssertOK().AssertInvalidMessage("code", tooManyAttempts)
	enterCode(client.WithIP("203.0.113.7"), "ACDEF3").AssertInvalidMessage("code", codeRefused)
}

func TestTheCodeReachesOnlyTheEmail(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database"))
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	askForCode(client, admin.Email)
	askForCode(client, "nobody@example.com")

	emails.AssertNothingSent()
	client.AssertDatabaseEmpty("sign_in_codes")
	client.AssertDatabaseCount("jobs", 2)
	payloads, err := db.Table("jobs").Pluck[string](client.Context(), "payload")
	if err != nil {
		t.Fatal(err)
	}

	client.Command("queue:work --stop-when-empty").AssertSuccessful()

	code := lastCode(t, emails)
	for _, payload := range payloads {
		if strings.Contains(payload, code) {
			t.Errorf("the job holds the code: %s", payload)
		}
	}
	stored, err := model.Query[models.SignInCode]().WhereEq("email", admin.Email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%+v", stored), code) {
		t.Errorf("the row holds the code: %+v", stored)
	}
}

func TestExpiredCodesAreDeleted(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	askForCode(client, "first@example.com")
	client.Travel(11 * time.Minute)
	askForCode(client, "second@example.com")

	client.AssertDatabaseCount("sign_in_codes", 1)
	client.AssertDatabaseHas("sign_in_codes", db.Values{"email": "second@example.com"})
}

func TestCodesHaveALetterAndADigitAndNoLookalikes(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	for range 200 {
		if err := queue.DispatchSync(client.Context(), jobs.SendSignInCode{PlaceID: places.Admin.ID, Email: admin.Email}); err != nil {
			t.Fatal(err)
		}
	}

	wellFormed := regexp.MustCompile(`^[ACDEFHJKMNPQRTVWXY34679]{6}$`)
	for _, sent := range emails.Sent[mails.SignInCode]() {
		code := sent.Mailable.Code
		if !wellFormed.MatchString(code) || !strings.ContainsAny(code, "34679") || strings.Trim(code, "34679") == "" {
			t.Errorf("the code %q is malformed", code)
		}
	}
}
