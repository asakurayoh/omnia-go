package places

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Setup is what the home page of a place must still ask an account, at its first
// sign-in there (see docs/first-sign-in.md).
type Setup struct {
	Name     bool `json:"name"`
	Language bool `json:"language"`
}

// Pending reports whether there is anything to ask.
func (s Setup) Pending() bool {
	return s.Name || s.Language
}

// SetupOf returns what to ask the user, who has access to the place.
func SetupOf(ctx context.Context, place Place, user *models.User) (Setup, error) {
	setup := Setup{Name: user.Name == ""}

	if place.Space != nil {
		// The language is up to the owner: a super admin can enter before them.
		setup.Language = !place.Space.LanguageConfirmed && place.RoleOf(user) == models.OwnerRole

		return setup, nil
	}

	settings, err := model.Find[models.AdminSettings](ctx, models.AdminSettingsID)
	setup.Language = !settings.LanguageConfirmed

	return setup, err
}

// RequireSetup sends people to the home page of the current place, which asks them
// what SetupOf returns, until they answer. Put it after RequireAccess, on every
// route except the home page, the one that receives the answers and sign-out.
type RequireSetup struct{}

func (RequireSetup) Handle(r *web.Request, next web.Next) *web.Response {
	place := Current(r)
	setup, err := SetupOf(r, place, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !setup.Pending() {
		return next(r)
	}
	rememberIntended(r)

	return web.Redirect(place.HomePath())
}
