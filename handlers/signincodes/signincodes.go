package signincodes

import (
	"errors"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/queue"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/places"
)

var (
	limitPerEmail   = rate.Per(5, 15*time.Minute)
	limitPerNetwork = rate.Per(20, 15*time.Minute)
)

type newSignInCode struct {
	Email string `json:"email"`
}

func (f *newSignInCode) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, models.EmailRules()...),
	)
}

func Create(r *web.Request) *web.Response {
	// The session can have ended in another tab, or with the one of the admin: the
	// back button of this one must not show the earlier pages again.
	inertia.ClearHistory(r)
	head.Merge(r, head.Head{Title: lang.Get(r, "Sign in")})

	return inertia.Render("SignInCodes/Create", inertia.Props{"place": places.Current(r)})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newSignInCode]()
	if err != nil {
		return web.Fail(err)
	}

	place, email := places.Current(r), models.NormalizeEmail(form.Email)
	if err := limit(r, email); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.SendSignInCode{PlaceID: place.ID, Email: email}); err != nil {
		return web.Fail(err)
	}
	Remember(r, email)

	return web.Redirect(place.SignInCodePath())
}

// Require sends people who haven't asked for a code in the current place to its sign-in page.
type Require struct{}

func (Require) Handle(r *web.Request, next web.Next) *web.Response {
	if SentTo(r) == "" {
		return web.Redirect(places.Current(r).SignInPath())
	}

	return next(r)
}

// SentTo returns the email of the last code requested in this session for the
// current place, or of the last link opened from the email of a code. Behind Require, there is always one.
func SentTo(r *web.Request) string {
	email, _ := r.Session().Value[string](emailKey(places.Current(r)))

	return email
}

// Remember makes SentTo return this normalized email for the current place.
func Remember(r *web.Request, email string) {
	r.Session().Put(emailKey(places.Current(r)), email)
}

// Forget makes SentTo return nothing until the next request for a code.
func Forget(r *web.Request) {
	r.Session().Forget(emailKey(places.Current(r)))
}

func emailKey(place places.Place) string {
	return place.SessionKey("email")
}

func limit(r *web.Request, email string) error {
	const refusal = "You asked for too many codes. Try again in a few minutes."

	if err := Attempt(r, "sign-in-codes:network:"+r.IPNetwork(), limitPerNetwork, "email", refusal); err != nil {
		return err
	}

	return Attempt(r, "sign-in-codes:email:"+email, limitPerEmail, "email", refusal)
}

// Attempt counts an attempt for the key, and returns a refusal, translated, as an error on the field.
func Attempt(r *web.Request, key string, limit rate.Limit, field, refusal string) error {
	_, err := rate.Attempt(r, key, limit)
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On(field, lang.Get(r, refusal))
	}

	return err
}
