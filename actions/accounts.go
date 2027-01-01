package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type SuperAdminGrant int

const (
	AlreadySuperAdmin SuperAdminGrant = iota
	PromotedToSuperAdmin
	CreatedSuperAdmin
)

// GrantSuperAdmin gives the super admin role to the account with this
// normalized email, and creates the account when there is none.
func GrantSuperAdmin(ctx context.Context, email string) (SuperAdminGrant, error) {
	user, created, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": email},
		db.Values{"super_admin": true},
	)
	if err != nil {
		return AlreadySuperAdmin, err
	}

	if created {
		return CreatedSuperAdmin, nil
	}
	if user.SuperAdmin {
		return AlreadySuperAdmin, nil
	}

	return PromotedToSuperAdmin, model.Update(ctx, &user, db.Values{"super_admin": true})
}
