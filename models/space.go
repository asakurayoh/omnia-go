package models

import (
	"context"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// SpaceAccess is where a space answers.
type SpaceAccess string

// InternalSpace answers under the main domain, at /spaces/<short name>.
const InternalSpace SpaceAccess = "internal"

// ShortNamePattern is the form of every short name.
const ShortNamePattern = `[a-z0-9]+(-[a-z0-9]+)*`

// ReservedNames can't name a space: they are, or could become, addresses of the
// application itself.
var ReservedNames = []string{
	"admin", "api", "app", "assets", "auth", "blog", "cdn", "dev", "docs", "ftp", "help", "login", "mail", "smtp",
	"spaces", "staging", "static", "status", "support", "test", "www",
}

// Space is what a tenant of the application is. TenantID is its short name,
// which appears in its address.
type Space struct {
	model.Model

	ID        int64       `json:"id"`
	TenantID  string      `json:"tenant_id"`
	Name      string      `json:"name"`
	Access    SpaceAccess `json:"access"`
	OwnerID   int64       `json:"owner_id"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`

	Owner *User `json:"owner,omitzero" model:"belongs_to"`
}

// Path is the address of the space on the main domain.
func (s Space) Path() string {
	return "/spaces/" + s.TenantID
}

// Address is the full address of the space.
func (s Space) Address(ctx context.Context) string {
	return config.From(ctx).App.URL + s.Path()
}

// RoleOf returns the role of the user in the space. A super admin who owns the
// space is its owner first.
func (s Space) RoleOf(user *User) Role {
	if user.ID == s.OwnerID {
		return OwnerRole
	}

	return user.AdminRole()
}

// ShortNameRules validates the short name of a new space, already in lowercase.
func ShortNameRules() []validation.Rule {
	return []validation.Rule{
		rule.Bail,
		rule.Required.Message("Enter a short name."),
		rule.Max(63).Message("Use 63 characters or fewer."),
		rule.Regex("^" + ShortNamePattern + "$").
			Message("Use lowercase letters, numbers and single hyphens, not at the start or the end."),
		rule.NotIn(ReservedNames...).Message("This short name is reserved. Choose another one."),
	}
}
