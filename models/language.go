package models

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Language is one that the application speaks. It belongs to a place, not to a
// person (see docs/languages.md).
type Language string

const (
	English Language = "en"
	French  Language = "fr"
)

// Languages are all of them, in the order that people choose from.
var Languages = []Language{English, French}

// DefaultLanguage is the one of the places where none was chosen.
const DefaultLanguage = French

// LanguageRules validates the choice of a language.
func LanguageRules() []validation.Rule {
	return []validation.Rule{rule.Required, rule.In(Languages...)}
}
