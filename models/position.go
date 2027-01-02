package models

import (
	"context"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/model"
)

// InOrder is the scope that sorts rows by their position.
func InOrder[T any](q *model.Builder[T]) *model.Builder[T] {
	return q.OrderBy("position").OrderBy("id")
}

// placeLast gives a new row of the current space the position after all the others,
// unless it has one. Two rows created at once can share a position, hence the ID in InOrder.
func placeLast[T any](ctx context.Context, position *int64) error {
	if *position != 0 {
		return nil
	}

	last, err := tenancy.Query[T](ctx).Max[*int64](ctx, "position")
	if err != nil {
		return err
	}
	*position = 1
	if last != nil {
		*position = *last + 1
	}

	return nil
}
