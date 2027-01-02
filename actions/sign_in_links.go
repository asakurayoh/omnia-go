package actions

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
	"app/places"
)

// ErrSignInLinkRefused says nothing of the reason: an altered, expired or used
// link, one for another space, or an account that is no longer a super admin.
var ErrSignInLinkRefused = errors.New("the sign-in link is refused")

// CreateSignInLink returns a link that signs the super admin in, once, to the
// space that they open from this sign-in to the admin. Whoever has the link can use
// it: never show or log it.
func CreateSignInLink(ctx context.Context, space *models.Space, admin *models.User, signInID int64) (string, error) {
	now := date.Now(ctx)
	if _, err := model.Query[models.SignInLink]().WhereLe("expires_at", now).Delete(ctx); err != nil {
		return "", err
	}

	expiresAt := now.Add(models.SignInLinkLifetime)
	link := models.SignInLink{SpaceID: space.ID, UserID: admin.ID, AdminSignInID: signInID, ExpiresAt: expiresAt}
	if err := model.Create(ctx, &link); err != nil {
		return "", err
	}

	return signInLinkSigner(ctx, space).TemporarySignedURLUntil(
		places.OfSpace(space).SignInLinkPath(),
		expiresAt,
		url.Values{"link": {strconv.FormatInt(link.ID, 10)}},
	)
}

// RedeemSignInLink uses up the link, requested at this address of the space, and
// returns its account and the ID of its sign-in to the admin, or ErrSignInLinkRefused.
func RedeemSignInLink(ctx context.Context, space *models.Space, address *url.URL) (*models.User, int64, error) {
	err := signInLinkSigner(ctx, space).Verify(address)
	if errors.Is(err, urls.ErrInvalidSignature) || errors.Is(err, urls.ErrExpired) {
		return nil, 0, ErrSignInLinkRefused
	}
	if err != nil {
		return nil, 0, err
	}

	link, err := useSignInLink(ctx, space, address.Query().Get("link"))
	if err != nil {
		return nil, 0, refusedIfMissing(err)
	}
	user, err := model.Find[models.User](ctx, link.UserID)
	if err != nil {
		return nil, 0, refusedIfMissing(err)
	}
	// The access to the space isn't enough: its owner has it without being a super admin.
	if !places.Admin.Allows(&user) {
		return nil, 0, ErrSignInLinkRefused
	}

	return &user, link.AdminSignInID, nil
}

// useSignInLink deletes the link and returns it, or a db.NotFoundError. Its lock
// makes simultaneous requests wait for each other, so that a link signs in once.
func useSignInLink(ctx context.Context, space *models.Space, id string) (models.SignInLink, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.SignInLink, error) {
		link, err := model.Query[models.SignInLink]().
			WhereEq("id", id).
			WhereEq("space_id", space.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return link, err
		}

		return link, model.Delete(ctx, &link)
	})
}

func refusedIfMissing(err error) error {
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return ErrSignInLinkRefused
	}

	return err
}

// signInLinkSigner signs for the host of the address of the space. The functions of
// urls sign for the host of the request, which is that of the admin when the link is
// created.
func signInLinkSigner(ctx context.Context, space *models.Space) *urls.Generator {
	app := config.From(ctx).App

	return &urls.Generator{
		Root:         places.OfSpace(space).Root(ctx),
		Key:          app.Key,
		PreviousKeys: app.PreviousKeys,
		Now:          func() time.Time { return date.Now(ctx) },
	}
}
