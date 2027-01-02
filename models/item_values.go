package models

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
)

const (
	maxText     = 255
	maxLongText = 20000
)

var number = regexp.MustCompile(`^-?\d{1,20}(\.\d{1,10})?$`)

// unixLines undoes what browsers do to the line breaks of a form that has a file.
var unixLines = strings.NewReplacer("\r\n", "\n")

// Check returns the values to store of what someone typed in the fields, by the ID
// of the field, or an error for each field that is wrong, in the language of ctx.
func (d ItemDefinition) Check(ctx context.Context, typed map[string]string) (ItemValues, validation.Errors) {
	values, invalid := ItemValues{}, validation.Errors{}
	known := 0
	for _, field := range d.Fields {
		value, sent := typed[field.ID]
		if sent {
			known++
		}
		value, problem := field.check(ctx, strings.TrimSpace(unixLines.Replace(value)))
		if problem != "" {
			invalid.Add("values."+field.ID, problem)
		} else if value != "" {
			values[field.ID] = value
		}
	}
	// Someone changed the type since the form opened: what was typed would be lost silently.
	if known < len(typed) {
		invalid.Add("values", lang.Get(ctx, "The fields of this type have changed. Check what you typed, then save again."))
	}

	return values, invalid
}

// check returns the value to store, or what is wrong with it.
func (f ItemField) check(ctx context.Context, value string) (stored, problem string) {
	if value == "" {
		if f.Required {
			return "", lang.Get(ctx, "This field is required.")
		}

		return "", ""
	}

	switch f.Kind {
	case BooleanField:
		if value != Checked {
			return "", ""
		}
	case NumberField:
		value = strings.Replace(value, decimalMark(ctx), ".", 1)
		if !number.MatchString(value) {
			return "", lang.Get(ctx, "Enter a number, such as 12.5.")
		}
	case LongTextField:
		if utf8.RuneCountInString(value) > maxLongText {
			return "", lang.Get(ctx, "Use 20,000 characters or fewer.")
		}
	default:
		if utf8.RuneCountInString(value) > maxText {
			return "", lang.Get(ctx, "Use 255 characters or fewer.")
		}
	}

	return value, ""
}

// decimalMark is what comes before the decimals of a number, in the language of ctx.
func decimalMark(ctx context.Context) string {
	if lang.Locale(ctx) == string(French) {
		return ","
	}

	return "."
}
