package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// User is an account. Its email is always normalized with NormalizeEmail.
type User struct {
	ID int64 `json:"id"`
	// Name is empty until the person gives it, at their first sign-in.
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	SuperAdmin      bool       `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Role is what gives a user access to a part of the application. Pages translate it.
type Role string

const (
	NoRole         Role = ""
	OwnerRole      Role = "owner"
	SuperAdminRole Role = "super_admin"
)

// AdminRole returns the role of the user in the admin.
func (u *User) AdminRole() Role {
	if u.SuperAdmin {
		return SuperAdminRole
	}

	return NoRole
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// AuthPassword returns no hash, which refuses every password: accounts have none.
func (User) AuthPassword() string {
	return ""
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// NormalizeEmail returns the form of an email to store and look up, so that
// each email has a single account.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// EmailRules validates an email that identifies an account.
func EmailRules() []validation.Rule {
	return []validation.Rule{rule.Required, rule.Email, rule.Max(255)}
}

// NameRules validates the name that a person gives.
func NameRules() []validation.Rule {
	return []validation.Rule{
		rule.Required.Message("Enter your name."),
		rule.Max(255).Message("Use 255 characters or fewer."),
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
