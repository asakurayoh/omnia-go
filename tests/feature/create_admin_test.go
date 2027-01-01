package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCommandCreatesASuperAdmin(t *testing.T) {
	client := tests.New(t)

	client.Command("admin:create marie@example.com").
		AssertSuccessful().
		AssertErrorOutputContains("Created the super admin marie@example.com.")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"email": "marie@example.com", "super_admin": true})
}

func TestTheCommandPromotesOnlyTheExistingAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.Command("admin:create " + user.Email).
		AssertSuccessful().
		AssertErrorOutputContains("The existing account " + user.Email + " is now a super admin.")

	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseHas("users", db.Values{
		"id":                user.ID,
		"email":             user.Email,
		"email_verified_at": user.EmailVerifiedAt,
		"super_admin":       true,
	})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "super_admin": false})
}

func TestTheCommandAcceptsAnExistingSuperAdmin(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	client.Command("admin:create " + admin.Email).
		AssertSuccessful().
		AssertErrorOutputContains(admin.Email + " is already a super admin.")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "super_admin": true})
}

func TestTheCommandNormalizesTheEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Email = "marie@example.com" })

	client.CommandArgs([]string{"admin:create", " Marie@Example.com "}).AssertSuccessful()
	client.Command("admin:create Paul@Example.com").AssertSuccessful()

	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "marie@example.com", "super_admin": true})
	client.AssertDatabaseHas("users", db.Values{"email": "paul@example.com", "super_admin": true})
}

func TestTheCommandRejectsAnInvalidEmail(t *testing.T) {
	client := tests.New(t)

	client.Command("admin:create " + strings.Repeat("m", 250) + "@example.com").
		AssertExitCode(1).
		AssertErrorOutputContains("255 characters")

	client.Command("admin:create marie").
		AssertExitCode(1).
		AssertErrorOutputContains("valid email address")

	client.AssertDatabaseEmpty("users")
}
