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

var (
	ErrShortNameTaken = errors.New("another space has this short name")
	ErrDomainTaken    = errors.New("another space has this domain")
)

// NewSpace is what CreateSpace needs, already validated.
type NewSpace struct {
	Name      string
	ShortName string
	Access    models.SpaceAccess
	// Domain counts only for a models.DomainSpace.
	Domain string
	// OwnerEmail is normalized.
	OwnerEmail string
	Language   models.Language
}

// CreateSpace creates a space, its tenant, and the account of its owner when the
// email has none. It creates all of them or none, then emails the address of the
// space to the owner.
func CreateSpace(ctx context.Context, details NewSpace) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		err := tenancy.Create(ctx, &tenancy.Tenant{ID: details.ShortName})
		if db.IsUniqueViolation(err) {
			return ErrShortNameTaken
		}
		if err != nil {
			return err
		}

		owner, _, err := model.FirstOrCreate[models.User](ctx, db.Values{"email": details.OwnerEmail}, nil)
		if err != nil {
			return err
		}

		space := models.Space{
			TenantID: details.ShortName,
			Name:     details.Name,
			Access:   details.Access,
			OwnerID:  owner.ID,
			Language: details.Language,
		}
		if space.Access == models.DomainSpace {
			space.Domain = &details.Domain
		}
		err = model.Create(ctx, &space)
		// The short name is unique too, but creating the tenant already took it.
		if db.IsUniqueViolation(err) {
			return ErrDomainTaken
		}
		if err != nil {
			return err
		}

		// Queue alone waits for the commit too, but it renders the email at once: an
		// address that the mailer refuses would undo the space.
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			// The request is in the language of the admin, and the email in the space's.
			return mail.To(mail.Addr(owner.Email)).Locale(string(space.Language)).Queue(ctx, mails.SpaceCreated{
				Address: space.Address(ctx),
				Owner:   owner.Email,
			})
		})
	})
}

// DeleteSpace deletes the space, its tenant and the sign-in codes sent for it, all
// or nothing, then the images of its items. The accounts remain. When the space is already deleted, the error is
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

		// The disk is that of the tenant, which an admin isn't in.
		tenant := &tenancy.Tenant{ID: space.TenantID}
		inSpace, err := tenancy.Initialize(ctx, tenant)
		if err != nil {
			return err
		}
		// Nothing can be added meanwhile, whose image would stay behind. The types first,
		// as for an item being saved: the other order could lock them both out.
		if _, err := tenancy.Query[models.ItemType](inSpace).LockForUpdate().Pluck[int64](inSpace, "id"); err != nil {
			return err
		}
		if _, err := db.Table("tenants").WhereEq("id", tenant.ID).LockForUpdate().Pluck[string](ctx, "id"); err != nil {
			return err
		}
		// By their names, as a newer space can have the same disk by then.
		if err := deleteImagesWith(inSpace, tenancy.Query[models.Item](inSpace)); err != nil {
			return err
		}

		// Deleting the tenant deletes the space too, and its sign-in links.
		return tenancy.Delete(ctx, tenant)
	})
}
