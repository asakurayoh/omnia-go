package models

import (
	"context"
	"net/url"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// SpaceAccess is where a space answers.
type SpaceAccess string

const (
	// InternalSpace answers under the main domain, at /spaces/<short name>.
	InternalSpace SpaceAccess = "internal"
	// SubdomainSpace answers on the subdomain of the main domain that is its short name.
	SubdomainSpace SpaceAccess = "subdomain"
	// DomainSpace answers on its Domain.
	DomainSpace SpaceAccess = "domain"
)

// SpaceAccesses are all the accesses that a space can have.
var SpaceAccesses = []SpaceAccess{InternalSpace, SubdomainSpace, DomainSpace}

// InternalSpacesPath is the prefix of the addresses of the internal spaces.
const InternalSpacesPath = "/spaces/"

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

	ID       int64       `json:"id"`
	TenantID string      `json:"tenant_id"`
	Name     string      `json:"name"`
	Access   SpaceAccess `json:"access"`
	// Domain is the host of a DomainSpace, and nil for every other access.
	Domain   *string  `json:"domain"`
	OwnerID  int64    `json:"owner_id"`
	Language Language `json:"language"`
	// LanguageConfirmed is false until the owner chooses the language, at their first
	// sign-in. Until then, it is the one that the super admin chose for them.
	LanguageConfirmed bool      `json:"language_confirmed"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Owner *User `json:"owner,omitzero" model:"belongs_to"`
}

// Path is the prefix of the addresses of the pages on the host of the space. It is
// empty when the space has that host to itself.
func (s Space) Path() string {
	if s.Access != InternalSpace {
		return ""
	}

	return InternalSpacesPath + s.TenantID
}

// Address is the full address of the space, with the scheme and the port of APP_URL.
func (s Space) Address(ctx context.Context) string {
	app := config.From(ctx).App.URL
	if s.Access == InternalSpace {
		return app + s.Path()
	}

	// The application refuses to start when APP_URL isn't a full address.
	main, err := url.Parse(app)
	if err != nil {
		panic(err)
	}
	if s.Access == SubdomainSpace {
		return main.Scheme + "://" + s.TenantID + "." + main.Host
	}

	address := main.Scheme + "://" + *s.Domain
	if port := main.Port(); port != "" {
		address += ":" + port
	}

	return address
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

// A name of two labels or more. The last one has a letter, which refuses IP addresses.
const domainPattern = `^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+([a-z]{2,63}|xn--[a-z0-9-]{0,58}[a-z0-9])$`

// DomainRules validates the form of the domain of a new space, already in lowercase.
func DomainRules() []validation.Rule {
	return []validation.Rule{
		rule.Bail,
		rule.Required.Message("Enter a domain."),
		rule.Max(253).Message("Use 253 characters or fewer."),
		rule.Regex(`^[[:ascii:]]*$`).
			Message("Enter the form of this domain that starts with xn--, without accents or other special letters."),
		rule.Regex(domainPattern).
			Message("Enter only a domain, such as collection.example.com, without https://, a port or a path."),
	}
}
