package actions

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/places"
)

var ErrShortNameTaken = errors.New("another space has this short name")

// CreateSpace creates an internal space, its tenant, and the account of its
// owner when this normalized email has none. It creates all of them or none, then
// emails the address of the space to the owner.
func CreateSpace(ctx context.Context, name, shortName, ownerEmail string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		err := tenancy.Create(ctx, &tenancy.Tenant{ID: shortName})
		if db.IsUniqueViolation(err) {
			return ErrShortNameTaken
		}
		if err != nil {
			return err
		}

		owner, _, err := model.FirstOrCreate[models.User](ctx, db.Values{"email": ownerEmail}, nil)
		if err != nil {
			return err
		}

		space := models.Space{
			TenantID: shortName,
			Name:     name,
			Access:   models.InternalSpace,
			OwnerID:  owner.ID,
		}
		if err := model.Create(ctx, &space); err != nil {
			return err
		}

		// Queue alone waits for the commit too, but it renders the email at once: an
		// address that the mailer refuses would undo the space.
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			return mail.To(mail.Addr(owner.Email)).Queue(ctx, mails.SpaceCreated{
				Space:   space.Name,
				Address: space.Address(ctx),
				Owner:   owner.Email,
			})
		})
	})
}

// DeleteSpace deletes the space, its tenant and the sign-in codes sent for it, all
// or nothing. The accounts remain. When the space is already deleted, the error is
// a db.NotFoundError.
func DeleteSpace(ctx context.Context, space models.Space) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The tenant is found by the short name, which a newer space has if this one
		// was deleted since it was loaded. The lock on the ID rules that out.
		if _, err := model.Query[models.Space]().LockForUpdate().Find(ctx, space.ID); err != nil {
			return err
		}

		codes := model.Query[models.SignInCode]().WhereEq("place", places.OfSpace(&space).ID)
		if _, err := codes.Delete(ctx); err != nil {
			return err
		}

		// Deleting the tenant deletes the space too.
		return tenancy.Delete(ctx, &tenancy.Tenant{ID: space.TenantID})
	})
}
