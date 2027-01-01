package actions

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrShortNameTaken = errors.New("another space has this short name")

// CreateSpace creates an internal space, its tenant, and the account of its
// owner when this normalized email has none. It creates all of them or none.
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

		return model.Create(ctx, &models.Space{
			TenantID: shortName,
			Name:     name,
			Access:   models.InternalSpace,
			OwnerID:  owner.ID,
		})
	})
}
