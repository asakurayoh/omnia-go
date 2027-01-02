package models

import (
	"context"
	"time"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Collection groups items of a space that belong together, of the types that it accepts.
type Collection struct {
	model.Model

	ID       int64  `json:"id"`
	TenantID string `json:"-"`
	Name     string `json:"name"`
	// Position orders the collections of a space.
	Position  int64     `json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	// The rows of the join table hold the tenant too: write them with actions.SetItemTypes.
	ItemTypes []ItemType `json:"item_types,omitzero" model:"belongs_to_many"`
}

func (c *Collection) Creating(ctx context.Context) error {
	if err := tenancy.Fill(ctx, &c.TenantID); err != nil {
		return err
	}

	return placeLast[Collection](ctx, &c.Position)
}

func (c *Collection) Updating(ctx context.Context, _ db.Values) error {
	return tenancy.Guard(ctx, c.TenantID)
}

func (c *Collection) Deleting(ctx context.Context) error {
	return tenancy.Guard(ctx, c.TenantID)
}
