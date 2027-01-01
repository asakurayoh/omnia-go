package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

// ownedSpace creates an internal space whose short name is also its name, and its owner's account.
func ownedSpace(t *testing.T, client *laraveltest.Client, shortName, owner string) models.Space {
	t.Helper()

	return spaceWith(t, client, newSpace(shortName, owner))
}

func newSpace(shortName, owner string) actions.NewSpace {
	return actions.NewSpace{Name: shortName, ShortName: shortName, Access: models.InternalSpace, OwnerEmail: owner, Language: models.French}
}

// spaceWith creates a space whose owner already completed their first sign-in.
func spaceWith(t *testing.T, client *laraveltest.Client, details actions.NewSpace) models.Space {
	t.Helper()

	untouchedSpace(t, client, details)

	return completeSetup(t, client, details.ShortName)
}

// completeSetup does the first sign-in of the owner of the space.
func completeSetup(t *testing.T, client *laraveltest.Client, shortName string) models.Space {
	t.Helper()

	space, err := model.Query[models.Space]().With("owner").WhereEq("tenant_id", shortName).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	updateSpace(t, client, &space, db.Values{"language_confirmed": true})
	if space.Owner.Name == "" {
		if err := model.Update(client.Context(), space.Owner, db.Values{"name": "Marie Tremblay"}); err != nil {
			t.Fatal(err)
		}
	}

	return space
}

// untouchedSpace creates a space that its owner never entered.
func untouchedSpace(t *testing.T, client *laraveltest.Client, details actions.NewSpace) models.Space {
	t.Helper()

	if err := actions.CreateSpace(client.Context(), details); err != nil {
		t.Fatal(err)
	}
	space, err := model.Query[models.Space]().WhereEq("tenant_id", details.ShortName).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return space
}

func updateSpace(t *testing.T, client *laraveltest.Client, space *models.Space, values db.Values) {
	t.Helper()

	if err := model.Update(client.Context(), space, values); err != nil {
		t.Fatal(err)
	}
}

func deleteSpace(t *testing.T, client *laraveltest.Client, shortName string) {
	t.Helper()

	if err := tenancy.Delete(client.Context(), &tenancy.Tenant{ID: shortName}); err != nil {
		t.Fatal(err)
	}
}

func actingAs(t *testing.T, client *laraveltest.Client, email string) *laraveltest.Client {
	t.Helper()
	user := findUser(t, client, email)

	return client.NewBrowser().ActingAs(&user)
}

func TestOwnersSignInToTheirSpaceWithTheEmailedCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	details := newSpace("vinyl", "marie@example.com")
	details.Name = "Vinyl Club"
	spaceWith(t, client, details)
	owner := findUser(t, client, "marie@example.com")

	client.Get("/spaces/vinyl").
		AssertRedirect("/spaces/vinyl/sign-in").
		AssertInertia("SignInCodes/Create").
		AssertProp("place", map[string]any{"path": "/spaces/vinyl", "isSpace": true})
	askForCodeAt(client, "/spaces/vinyl", owner.Email).
		AssertRedirect("/spaces/vinyl/sign-in/code").
		AssertInertia("Sessions/Create")
	emails.AssertSent(func(_ mails.SignInCode, email *mail.Email) bool {
		return email.HasTo(owner.Email) && strings.Contains(email.Text, "Entrez ce code sur la page de connexion.") &&
			!strings.Contains(email.HTML+email.Text, "Vinyl Club")
	})

	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).
		AssertRedirect("/spaces/vinyl").
		AssertAuthenticatedAs(&owner).
		AssertInertia("Homes/Show").
		AssertTitle("Omnia").
		AssertDontSee("Vinyl Club").
		AssertProp("address", "http://example.com/spaces/vinyl").
		AssertProp("email", owner.Email).
		AssertProp("role", "owner")
	client.Get("/spaces/vinyl/profile").
		AssertInertia("Profiles/Show").
		AssertProp("email", owner.Email).
		AssertProp("role", "owner")
	client.Get("/spaces/vinyl/sign-in").AssertRedirect("/spaces/vinyl")
}

func TestGuestsReturnToTheSpacePageTheyWanted(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "stamps", "marie@example.com")

	client.Get("/spaces/vinyl/profile?from=email").AssertRedirect("/spaces/vinyl/sign-in")
	askForCodeAt(client, "/spaces/stamps", "marie@example.com")
	enterCodeAt(client, "/spaces/stamps", lastCode(t, emails)).AssertRedirect("/spaces/stamps")
	client.Post("/spaces/stamps/sign-out", nil)

	client.Get("/spaces/vinyl/profile?from=email").AssertRedirect("/spaces/vinyl/sign-in")
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).AssertRedirect("/spaces/vinyl/profile?from=email")
}

func TestSuperAdminsEnterOnlyTheInternalSpacesThatTheyOpened(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
	stamps := ownedSpace(t, client, "stamps", "marie@example.com")
	ownedSpace(t, client, "cameras", admin.Email)
	askForCode(client, admin.Email)
	enterCode(client, lastCode(t, emails)).AssertRedirect("/admin")

	// Signed in to the admin, they get the sign-in page like anyone else.
	for _, space := range []string{"/spaces/vinyl", "/spaces/stamps", "/spaces/cameras"} {
		client.Get(space).AssertRedirect(space + "/sign-in").AssertInertia("SignInCodes/Create").AssertGuest()
	}

	enter(t, client, vinyl)
	client.Get("/spaces/vinyl/profile").AssertOK().AssertProp("role", "super_admin")
	client.Get("/spaces/stamps").AssertRedirect("/spaces/stamps/sign-in").AssertPropMissing("account")
	client.Get("/spaces/cameras").AssertOK().AssertProp("role", "owner")

	enter(t, client, stamps)
	client.Get("/spaces/vinyl").AssertOK().AssertProp("role", "super_admin")

	removeRole(t, client, &admin)
	client.Get("/spaces/vinyl").AssertRedirect("/spaces/vinyl/sign-in")
	client.Get("/spaces/cameras").AssertOK()
}

func TestAnOpenedSpaceIsNotInheritedByAnotherAccount(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	first := client.Create(factories.User.State(factories.SuperAdmin))
	second := client.Create(factories.User.State(factories.SuperAdmin))
	vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "cameras", second.Email)
	client.Get(signInLink(t, client.NewBrowser().ActingAs(&first), vinyl)).AssertAuthenticatedAs(&first)

	askForCodeAt(client, "/spaces/cameras", second.Email)
	enterCodeAt(client, "/spaces/cameras", lastCode(t, emails)).AssertAuthenticatedAs(&second)

	client.Get("/spaces/vinyl").AssertRedirect("/spaces/vinyl/sign-in")
}

func TestOwnersOfTwoSpacesSignInOnceAndStayOutOfTheRest(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "stamps", "marie@example.com")
	ownedSpace(t, client, "cameras", "sam@example.com")
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).AssertRedirect("/spaces/vinyl")

	client.Get("/spaces/stamps").AssertOK().AssertInertia("Homes/Show")
	client.Get("/spaces/vinyl").AssertOK().AssertInertia("Homes/Show")
	client.Get("/spaces/cameras").AssertRedirect("/spaces/cameras/sign-in")
	client.Get("/spaces/cameras/profile").AssertRedirect("/spaces/cameras/sign-in")
	client.Get("/admin").AssertRedirect("/admin/sign-in")
	createSpace(client, "Mine", "mine", "marie@example.com").AssertRedirect("/admin/sign-in")
	client.AssertDatabaseMissing("tenants", db.Values{"id": "mine"})
}

func TestSigningInAsAnotherAccountHidesThePagesOfTheFirst(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "cameras", "sam@example.com")
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails))

	sam := findUser(t, client, "sam@example.com")
	askForCodeAt(client, "/spaces/cameras", sam.Email)
	enterCodeAt(client, "/spaces/cameras", lastCode(t, emails)).
		AssertAuthenticatedAs(&sam).
		AssertInertia("Homes/Show").
		AssertSee(`"clearHistory":true`)
}

func TestPeopleWithoutAccessToASpaceGetTheSameAnswersAndNoCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "cameras", "sam@example.com")
	stranger := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	answers := func(visitor *laraveltest.Client, email string) string {
		refused := visitor.Get("/spaces/vinyl").
			AssertRedirect("/spaces/vinyl/sign-in").
			AssertOK().
			AssertInertia("SignInCodes/Create").
			AssertValid()
		asked := askForCodeAt(visitor, "/spaces/vinyl", email).
			AssertRedirect("/spaces/vinyl/sign-in/code").
			AssertInertia("Sessions/Create").
			AssertValid()
		wrong := enterCodeAt(visitor, "/spaces/vinyl", "ACDEF").AssertInvalidMessage("code", codeRefused)

		return strings.ReplaceAll(refused.Body+asked.Body+wrong.Body, email, "EMAIL")
	}

	want := answers(client.NewBrowser(), "marie@example.com")
	emails.AssertSentTimes[mails.SignInCode](1)

	for email, visitor := range map[string]*laraveltest.Client{
		"nobody@example.com": client.NewBrowser(),
		"sam@example.com":    actingAs(t, client, "sam@example.com"),
		stranger.Email:       actingAs(t, client, stranger.Email),
		admin.Email:          client.NewBrowser(),
	} {
		if got := answers(visitor, email); got != want {
			t.Errorf("answers for %s = %s, want %s", email, got, want)
		}
	}
	emails.AssertSentTimes[mails.SignInCode](1)
}

func TestAccessToASpaceIsCheckedOnEveryRequest(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "cameras", "sam@example.com")
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails))
	client.Get("/spaces/vinyl").AssertOK().AssertInertia("Homes/Show")

	updateSpace(t, client, &space, db.Values{"owner_id": findUser(t, client, "sam@example.com").ID})

	client.Get("/spaces/vinyl").AssertRedirect("/spaces/vinyl/sign-in")
	client.Get("/spaces/vinyl/profile").AssertRedirect("/spaces/vinyl/sign-in")
	actingAs(t, client, "sam@example.com").Get("/spaces/vinyl").AssertOK().AssertInertia("Homes/Show")
}

func TestACodeWorksOnlyForItsPlace(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	ownedSpace(t, client, "vinyl", admin.Email)
	ownedSpace(t, client, "stamps", admin.Email)
	places := []string{"/spaces/vinyl", "/spaces/stamps", "/admin"}

	codes := map[string]string{}
	for _, place := range places {
		askForCodeAt(client, place, admin.Email)
		codes[place] = lastCode(t, emails)
	}

	for _, place := range places {
		for from, code := range codes {
			if from != place && code != codes[place] {
				enterCodeAt(client, place, code).AssertInvalidMessage("code", codeRefused).AssertGuest()
			}
		}
	}
	enterCodeAt(client, "/spaces/vinyl", codes["/spaces/vinyl"]).AssertAuthenticatedAs(&admin)
}

func TestANewSpaceInheritsNothingFromADeletedOne(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	client.Get("/spaces/vinyl/profile")
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	code := lastCode(t, emails)

	deleteSpace(t, client, "vinyl")
	client.Get("/spaces/vinyl/sign-in/code").AssertNotFound()
	ownedSpace(t, client, "vinyl", "marie@example.com")

	// The session kept neither the email nor the page wanted.
	client.Get("/spaces/vinyl/sign-in/code").AssertRedirect("/spaces/vinyl/sign-in")
	visitor := client.NewBrowser()
	askForCodeAt(visitor, "/spaces/vinyl", "nobody@example.com")
	enterCodeAt(visitor, "/spaces/vinyl", code).AssertInvalidMessage("code", codeRefused).AssertGuest()
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")
	if fresh := lastCode(t, emails); fresh != code {
		enterCodeAt(client, "/spaces/vinyl", code).AssertInvalidMessage("code", codeRefused).AssertGuest()
	}
	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).AssertRedirect("/spaces/vinyl")
}

func TestTheCodeOfADeletedSpaceIsNotSent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	deleteSpace(t, client, "vinyl")

	client.Attempt(jobs.SendSignInCode{PlaceID: fmt.Sprintf("space:%d", space.ID), Email: "marie@example.com"}).AssertDeleted()

	emails.AssertNotSent[mails.SignInCode]()
	client.AssertNothingReported()
}

func TestUnknownSpacesAreNotFound(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	ownedSpace(t, client, "vinyl", "marie@example.com")
	signedIn := client.NewBrowser().ActingAs(&admin)

	for _, address := range []string{"/spaces/unknown", "/spaces/VINYL", "/spaces/%FF", "/spaces/%00"} {
		for _, visitor := range []*laraveltest.Client{client, signedIn} {
			visitor.Get(address).AssertNotFound().AssertInertia("Error").AssertProp("error.message", "Not Found")
			assertNoSpaceAt(visitor, address)
		}
	}

	signedIn.Get("/spaces").AssertNotFound()
	signedIn.Get("/spaces/vinyl/unknown").AssertNotFound()
	signedIn.Get("/spaces/vinyl").AssertOK()
}

// assertNoSpaceAt checks that no page of a space answers under the address.
func assertNoSpaceAt(client *laraveltest.Client, address string) {
	for _, page := range []string{"/profile", "/settings", "/sign-in", "/sign-in/code"} {
		client.Get(address + page).AssertNotFound()
	}
	client.Post(address+"/sign-in", url.Values{"email": {"marie@example.com"}}).AssertNotFound()
	client.Post(address+"/sign-in/code", url.Values{"code": {"ACDEF3"}}).AssertNotFound()
	client.Post(address+"/sign-out", nil).AssertNotFound()
}

func TestSpacesAnswerOnTheRemoteAddressOnlyLocally(t *testing.T) {
	remote := "https://my-computer.example.ts.net"

	for env, status := range map[string]int{"local": 200, "testing": 404} {
		t.Run(env, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": env, "REMOTE_URL": remote}))
			ownedSpace(t, client, "vinyl", "marie@example.com")
			owner := actingAs(t, client, "marie@example.com")

			owner.Get(remote + "/spaces/vinyl").AssertStatus(status)
			client.Get(remote + "/spaces/vinyl/sign-in").AssertStatus(status)
			client.Get("/spaces/vinyl/sign-in").AssertOK()
		})
	}
}

func TestTheAdminAndTheInternalSpacesHaveSeparateSessions(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "stamps", "marie@example.com")
	owner := findUser(t, client, "marie@example.com")
	signIn := func() {
		askForCode(client, admin.Email)
		enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
		askForCodeAt(client, "/spaces/vinyl", owner.Email)
		enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).AssertAuthenticatedAs(&owner)
	}

	signIn()
	client.Get("/admin").AssertOK().AssertAuthenticatedAs(&admin)
	client.Get("/spaces/stamps").AssertOK().AssertAuthenticatedAs(&owner)

	client.Post("/admin/sign-out", nil).
		AssertRedirect("/admin/sign-in").
		AssertGuest().
		AssertSee(`"clearHistory":true`)
	client.Get("/spaces/vinyl").AssertOK().AssertAuthenticatedAs(&owner)

	signIn()
	client.Post("/spaces/stamps/sign-out", nil).
		AssertRedirect("/spaces/stamps/sign-in").
		AssertGuest().
		AssertSee(`"clearHistory":true`)
	client.Get("/spaces/vinyl").AssertRedirect("/spaces/vinyl/sign-in")
	client.Get("/admin").AssertOK().AssertAuthenticatedAs(&admin)
}

func TestTheSessionOfTheAdminStaysInTheAdmin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	ownedSpace(t, client, "vinyl", admin.Email)

	for _, cookie := range client.Get("/admin/sign-in").Header["Set-Cookie"] {
		if !strings.Contains(strings.ToLower(cookie), "path=/admin;") {
			t.Errorf("browsers send a cookie of the admin elsewhere: %s", cookie)
		}
	}
	askForCode(client, admin.Email)
	enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
	askForCodeAt(client, "/spaces/vinyl", admin.Email)
	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).AssertAuthenticatedAs(&admin)

	// The value of one cookie is refused under the name of the other.
	const shared, own = "laravel_session", "laravel_session_admin"
	ofSpaces, _ := client.Cookie(shared)
	ofAdmin, _ := client.Cookie(own)
	thief := client.NewBrowser()
	thief.SetCookie(shared, ofAdmin)
	thief.SetCookie(own, ofSpaces)
	thief.Get("/admin").AssertRedirect("/admin/sign-in").AssertGuest()
	thief.Get("/spaces/vinyl").AssertRedirect("/spaces/vinyl/sign-in").AssertGuest()
}

// The jobs of a request carry its current tenant, which shows what the handlers get.
func TestTheTenantOfASpaceIsTheCurrentOne(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database"))
	mailtest.New(client)
	ownedSpace(t, client, "vinyl", "marie@example.com")

	askForCode(client, "marie@example.com")
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com")

	payloads, err := db.Table("jobs").OrderBy("id").Pluck[string](client.Context(), "payload")
	if err != nil {
		t.Fatal(err)
	}
	const tenant = `"tenant":"vinyl"`
	if len(payloads) != 2 || strings.Contains(payloads[0], tenant) || !strings.Contains(payloads[1], tenant) {
		t.Errorf("only the job of the space should carry its tenant: %v", payloads)
	}
}
