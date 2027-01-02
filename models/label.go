package models

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// LabelRules validates the name that people give to a thing, such as a space or a
// collection. NameRules is for their own name.
func LabelRules() []validation.Rule {
	return []validation.Rule{
		rule.Required.Message("Enter a name."),
		rule.Max(255).Message("Use 255 characters or fewer."),
	}
}
