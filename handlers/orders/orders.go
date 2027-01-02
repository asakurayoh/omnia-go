// Package orders changes the order of the rows that a space sorts by position.
package orders

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/places"
)

type newOrder struct {
	// IDs are those of the rows, in their new order.
	IDs []int64 `json:"ids"`
}

func (f *newOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required),
	)
}

// Update returns the handler that orders the rows of T, then goes back to their list.
func Update[T any](list func(places.Place) string) web.Handler {
	return func(r *web.Request) *web.Response {
		form, err := r.Validate[newOrder]()
		if err != nil {
			return web.Fail(err)
		}
		if err := actions.SetOrder[T](r, form.IDs); err != nil {
			return web.Fail(err)
		}

		return web.Redirect(list(places.Current(r)))
	}
}
