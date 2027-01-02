package actions

import (
	"context"
	"maps"
	"strconv"
	"strings"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/number"

	"app/models"
)

// UnconfirmedError means that a change to a type would cost its items something that
// the person wasn't told, or was told differently.
type UnconfirmedError struct {
	// Effects says what would happen, one sentence per line, in the language of the
	// request. Sent back as ItemTypeDetails.ConfirmedEffects, it lets the change through.
	Effects string
}

func (e *UnconfirmedError) Error() string {
	return "the change to the type has effects to confirm: " + e.Effects
}

// applyToItems erases the values that the change from the old definition of the type
// leaves without a field to hold them. It refuses unless the effects are confirmed as
// they are now. The type must be locked, so that no item is saved meanwhile.
func applyToItems(ctx context.Context, itemType *models.ItemType, old models.ItemDefinition, confirmed string) error {
	lost := lostFields(old, itemType.Definition.V)
	erased, untitled := map[string]int{}, 0
	for item, err := range tenancy.Query[models.Item](ctx).WhereEq("item_type_id", itemType.ID).LazyByID(ctx, 500) {
		if err != nil {
			return err
		}
		kept := maps.Clone(item.Values.V)
		for _, field := range lost {
			if kept.Has(field.ID) {
				erased[field.ID]++
				delete(kept, field.ID)
			}
		}
		_, hadTitle := old.HeadingFor(item.Values.V)
		if _, hasTitle := itemType.Definition.V.HeadingFor(kept); hadTitle && !hasTitle {
			untitled++
		}
	}

	if effects := describeEffects(ctx, itemType, lost, erased, untitled); effects != confirmed && effects != "" {
		return &UnconfirmedError{Effects: effects}
	}

	for _, field := range lost {
		if erased[field.ID] == 0 {
			continue
		}
		_, err := tenancy.Query[models.Item](ctx).
			WhereEq("item_type_id", itemType.ID).
			WhereRaw(`jsonb_exists("values", ?)`, field.ID).
			Update(ctx, db.Values{
				"values":  db.Raw(`"values" - ?::text`, field.ID),
				"version": db.Raw("version + 1"),
			})
		if err != nil {
			return err
		}
	}

	return nil
}

// lostFields returns the old fields whose values the new definition can't keep.
func lostFields(old, changed models.ItemDefinition) []models.ItemField {
	kinds := map[string]models.FieldKind{}
	for _, field := range changed.Fields {
		kinds[field.ID] = field.Kind
	}

	var lost []models.ItemField
	for _, field := range old.Fields {
		if kind, remains := kinds[field.ID]; !remains || !field.Kind.KeepsValuesAs(kind) {
			lost = append(lost, field)
		}
	}

	return lost
}

func describeEffects(
	ctx context.Context,
	itemType *models.ItemType,
	lost []models.ItemField,
	erased map[string]int,
	untitled int,
) string {
	var effects []string
	for _, field := range lost {
		if count := erased[field.ID]; count > 0 {
			effects = append(effects, lang.Choice(ctx, count,
				":count item: the value of the field “:field” will be erased.",
				":count items: the value of the field “:field” will be erased.",
				"field", field.Name, "count", writtenCount(ctx, count)))
		}
	}
	if untitled > 0 {
		effects = append(effects, lang.Choice(ctx, untitled,
			":count item: no header model suits it. Omnia will call it “:type without a title”.",
			":count items: no header model suits them. Omnia will call them “:type without a title”.",
			"type", itemType.Name, "count", writtenCount(ctx, untitled)))
	}

	return strings.Join(effects, "\n")
}

// writtenCount writes a number of items as the pages do: French puts nothing between
// the thousands.
func writtenCount(ctx context.Context, count int) string {
	if lang.Locale(ctx) == string(models.French) {
		return strconv.Itoa(count)
	}

	return number.Format(count)
}
