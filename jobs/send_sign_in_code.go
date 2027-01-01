package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/places"
)

// SendSignInCode carries no code and is dispatched for every email, so that
// neither the queue nor the response reveals anything.
type SendSignInCode struct {
	PlaceID string
	Email   string
}

func (SendSignInCode) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{5 * time.Second}}
}

func (j SendSignInCode) Handle(ctx context.Context) error {
	place, err := places.Find(j.PlaceID)
	if err != nil {
		return queue.Fail(err)
	}

	return actions.SendSignInCode(ctx, place, j.Email)
}
