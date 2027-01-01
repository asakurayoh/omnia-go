// Package settings shows and changes the settings of any place.
package settings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
)

// Form is what people change in the settings. The devtools receive it too.
type Form struct {
	Language models.Language `json:"language"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Language, models.LanguageRules()...),
	)
}

// Edit is the settings page of the current place. Its language is the one of the page.
func Edit(r *web.Request) *web.Response {
	place := places.Current(r)
	head.Merge(r, head.Head{Title: lang.Get(r, "Settings")})

	props := inertia.Props{"place": place}
	if place.Space != nil {
		props["id"] = place.Space.ID
		props["shortName"] = place.Space.TenantID
		props["canDelete"] = place.OwnedBy(models.CurrentUser(r))
	}

	return inertia.Render("Settings/Edit", props)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	place := places.Current(r)
	changed, err := actions.SetLanguage(r, place, form.Language)
	if err != nil {
		return web.Fail(err)
	}
	if changed {
		// The back button must not show the pages in the previous language.
		inertia.ClearHistory(r)
	}

	return web.Redirect(place.Path + "/settings")
}
