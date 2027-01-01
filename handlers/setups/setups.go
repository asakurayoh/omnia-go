// Package setups receives what the home page of any place asks at the first sign-in.
package setups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
)

type answers struct {
	Name     string          `json:"name"`
	Language models.Language `json:"language"`

	asked places.Setup
}

func (f *answers) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.When(f.asked.Name, models.NameRules()...)),
		rule.Field(&f.Language, rule.When(f.asked.Language, models.LanguageRules()...)),
	)
}

func Store(r *web.Request) *web.Response {
	place, user := places.Current(r), models.CurrentUser(r)
	setup, err := places.SetupOf(r, place, user)
	if err != nil {
		return web.Fail(err)
	}

	form := answers{asked: setup}
	// Untranslated: the page is in the language that the person is choosing, which it
	// translates the errors to.
	english := r.WithContext(lang.WithLocale(r, string(models.English)))
	if err := english.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	err = actions.CompleteSetup(r, place, user, setup, actions.SetupAnswers{Name: form.Name, Language: form.Language})
	if err != nil {
		return web.Fail(err)
	}
	// The back button must not show the questions again, nor the previous language.
	inertia.ClearHistory(r)

	return places.RedirectIntended(r)
}
