package actions

import (
	"context"
	"slices"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"

	"app/models"
)

// SetOrder puts the rows of the current space in the order of the IDs, through
// their position. It ignores the IDs that the space doesn't have. The rows that
// the list misses keep their order, after the listed ones.
func SetOrder[T any](ctx context.Context, ids []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := tenancy.Query[T](ctx).Scope(models.InOrder).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}

		ordered := make([]int64, 0, len(current))
		for _, id := range slices.Concat(ids, current) {
			if slices.Contains(current, id) && !slices.Contains(ordered, id) {
				ordered = append(ordered, id)
			}
		}

		for i, id := range ordered {
			if _, err := tenancy.Query[T](ctx).WhereEq("id", id).Update(ctx, db.Values{"position": i + 1}); err != nil {
				return err
			}
		}

		return nil
	})
}
