// Package places describes the parts of the application that people sign in to,
// and guards their routes.
package places

import (
	"context"
	"fmt"

	"go.laravel.com/web"

	"app/models"
)

// Place is a part of the application with its own sign-in page.
type Place struct {
	// ID identifies the place in the session, in jobs and in the database.
	ID string `json:"-"`
	// Name appears on the sign-in page and in the email.
	Name string `json:"name"`
	// Label appears in the top bar.
	Label string `json:"label"`
	// Path is the address of the home page, and the prefix of the others.
	Path string `json:"path"`

	// Allows reports whether the user has access to the place.
	Allows func(user *models.User) bool `json:"-"`
}

var Admin = Place{
	ID:     "admin",
	Name:   "Admin",
	Label:  "Spaces",
	Path:   "/admin",
	Allows: func(user *models.User) bool { return user.SuperAdmin },
}

// Find returns the place with this ID.
func Find(id string) (Place, error) {
	if id == Admin.ID {
		return Admin, nil
	}

	return Place{}, fmt.Errorf("places: no place has the ID %q", id)
}

func (p Place) SignInPath() string {
	return p.Path + "/sign-in"
}

func (p Place) SignInCodePath() string {
	return p.SignInPath() + "/code"
}

// SessionKey returns the key of a value that the session keeps for this place only.
func (p Place) SessionKey(name string) string {
	return "place:" + p.ID + ":" + name
}

type contextKey struct{}

// Enter is a middleware that makes the place available through Current.
func (p Place) Enter() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, p)))
	})
}

// Current returns the place of the request. It panics on a route outside of any place.
func Current(ctx context.Context) Place {
	return ctx.Value(contextKey{}).(Place)
}
