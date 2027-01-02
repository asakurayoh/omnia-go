package sessions

import (
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/signincodes"
	"app/models"
	"app/places"
)

var limitPerNetwork = rate.Per(30, 15*time.Minute)

type newSession struct {
	Code string `json:"code" transform:"uppercase"`
}

func (f *newSession) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "Check your email")})

	return inertia.Render("Sessions/Create", inertia.Props{
		"place": places.Current(r),
		"email": signincodes.SentTo(r),
		"code": map[string]any{
			"characters": models.SignInCodeLetters + models.SignInCodeDigits,
			"length":     models.SignInCodeLength,
			"minutes":    models.SignInCodeMinutes(),
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newSession]()
	if err != nil {
		return web.Fail(err)
	}

	const refusal = "You tried too many times. Try again in a few minutes."
	if err := signincodes.Attempt(r, "sign-ins:"+r.IPNetwork(), limitPerNetwork, "code", refusal); err != nil {
		return web.Fail(err)
	}

	user, err := actions.RedeemSignInCode(r, places.Current(r), signincodes.SentTo(r), form.Code)
	if errors.Is(err, actions.ErrSignInCodeRefused) {
		return web.Invalid("code", lang.Get(r, "This code is wrong or expired. Try again, or get a new one."))
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := Start(r, user); err != nil {
		return web.Fail(err)
	}

	return places.RedirectIntended(r)
}

// Start signs the user in to the current place, in a session with a new ID.
func Start(r *web.Request, user *models.User) error {
	if err := auth.Login(r, user, false); err != nil {
		return err
	}
	if err := places.BindSession(r, user); err != nil {
		return err
	}
	signincodes.Forget(r)
	// The session may have belonged to another account.
	inertia.ClearHistory(r)

	return nil
}

// Destroy leads back to where the account came from: the admin, when it opened the
// space from there, or else the sign-in page.
func Destroy(r *web.Request) *web.Response {
	// Signing out empties the session, which knows it.
	fromAdmin := places.OpenedFromAdmin(r)
	if places.Current(r).ID == places.Admin.ID {
		if err := places.EndAdminSignIn(r); err != nil {
			return web.Fail(err)
		}
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	if fromAdmin {
		return places.RedirectToAdmin(r)
	}

	return web.Redirect(places.Current(r).SignInPath())
}
