package models

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

const (
	maxFields   = 100
	maxHeadings = 20
	maxAffix    = 50
)

// Rules validates a definition that comes from a request, which isn't trusted.
func (d *ItemDefinition) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.ImageLabel,
			rule.Required.Message("Enter a label for the image."),
			rule.Max(255).Message("Use 255 characters or fewer."),
		),
		rule.Field(&d.Fields,
			rule.Required.Message("Add at least one field."),
			rule.Max(maxFields).Message("A type can have 100 fields at most."),
			rule.Func(distinctFields),
		),
		rule.Field(&d.Headings,
			rule.Required.Message("Add at least one header model."),
			rule.Max(maxHeadings).Message("A type can have 20 header models at most."),
			rule.Func(d.checkHeadings),
		),
		rule.Field(&d.Page, rule.Func(d.checkPage)),
	)
}

var fieldID = rule.Regex(`^[a-z0-9-]{1,36}$`)

func (f *ItemField) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required.Message("A field has no valid ID."), fieldID.Message("A field has no valid ID.")),
		rule.Field(&f.Name,
			rule.Required.Message("Enter a name for the field."),
			rule.Max(255).Message("Use 255 characters or fewer."),
		),
		rule.Field(&f.Kind,
			rule.Required.Message("Choose a kind of field."),
			rule.In(FieldKinds...).Message("Choose a kind of field."),
		),
		rule.Field(&f.Required,
			rule.When(f.Kind == BooleanField, rule.Declined.Message("A “Yes or no” field can't be required.")),
		),
	)
}

func distinctFields(_ context.Context, field validation.Field) error {
	fields, _ := field.Value.([]ItemField)
	ids, names := map[string]bool{}, map[string]bool{}
	for _, f := range fields {
		name := strings.ToLower(f.Name)
		if ids[f.ID] {
			return field.Fail("Two fields have the same ID.")
		}
		if names[name] {
			return field.Fail("This field already exists.")
		}
		ids[f.ID], names[name] = true, true
	}

	return nil
}

// checkHeadings reports the first heading that has no title, a text that is too
// long, or a field that it can't name.
func (d *ItemDefinition) checkHeadings(_ context.Context, field validation.Field) error {
	for _, heading := range d.Headings {
		if len(heading.Title) == 0 {
			return field.Fail("Put at least one field in the title zone of every header model.")
		}
		var shown []string
		for _, f := range slices.Concat(heading.Title, heading.Subtitle) {
			// rule.Max skips a text of spaces only, which these can be.
			if max(utf8.RuneCountInString(f.Before), utf8.RuneCountInString(f.After)) > maxAffix {
				return field.Fail("Use 50 characters or fewer before and after a field.")
			}
			shown = append(shown, f.FieldID)
		}
		if !d.namesFieldsOnce(shown) {
			return field.Fail("A header model names a field that doesn't exist, or names it twice.")
		}
		for i, id := range heading.Needs {
			if !slices.Contains(shown, id) || slices.Contains(heading.Needs[:i], id) {
				return field.Fail("The condition of a header model can only name its own fields, once each.")
			}
		}
	}

	return nil
}

func (d *ItemDefinition) checkPage(_ context.Context, field validation.Field) error {
	var shown []string
	for _, f := range slices.Concat(d.Page.Wide, d.Page.Narrow, d.Page.Full) {
		shown = append(shown, f.FieldID)
	}
	if !d.namesFieldsOnce(shown) {
		return field.Fail("The page names a field that doesn't exist, or names it twice.")
	}

	return nil
}

// namesFieldsOnce reports whether every ID is the one of a field, and appears once.
func (d *ItemDefinition) namesFieldsOnce(ids []string) bool {
	for i, id := range ids {
		known := slices.ContainsFunc(d.Fields, func(f ItemField) bool { return f.ID == id })
		if !known || slices.Contains(ids[:i], id) {
			return false
		}
	}

	return true
}
