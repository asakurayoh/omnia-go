package actions

import (
	"context"
	"errors"
	"net/url"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"

	"app/places"
)

// ErrSignInCodeLinkRefused says nothing of the reason: an altered or expired link,
// or one for another place.
var ErrSignInCodeLinkRefused = errors.New("the link to the page of the code is refused")

// signInCodeLink is what the link holds, encrypted: the address of a page ends up
// in histories and logs, where the email must not be readable.
type signInCodeLink struct {
	PlaceID   string    `json:"place_id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
}

// createSignInCodeLink returns the address that leads any browser to the page where
// this email types its code. It doesn't hold the code, and signs nobody in.
func createSignInCodeLink(ctx context.Context, place places.Place, email string, expiresAt time.Time) (string, error) {
	payload, err := crypt.Encrypt(ctx, signInCodeLink{PlaceID: place.ID, Email: email, ExpiresAt: expiresAt})
	if err != nil {
		return "", err
	}

	return place.Root(ctx) + place.SignInCodeLinkPath() + "?" + url.Values{"link": {payload}}.Encode(), nil
}

// EmailOfSignInCodeLink returns the email that the link holds for the place, or
// ErrSignInCodeLinkRefused.
func EmailOfSignInCodeLink(ctx context.Context, place places.Place, payload string) (string, error) {
	link, err := crypt.Decrypt[signInCodeLink](ctx, payload)
	if errors.Is(err, crypt.ErrMissingKey) {
		return "", err
	}
	// Any other error comes from the payload, which anyone can write.
	if err != nil || link.PlaceID != place.ID || !date.Now(ctx).Before(link.ExpiresAt) {
		return "", ErrSignInCodeLinkRefused
	}

	return link.Email, nil
}
