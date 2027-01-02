package models

import "slices"

// Has tells whether the field is filled. A "yes or no" field is when it's on.
func (v ItemValues) Has(fieldID string) bool {
	return v[fieldID] != ""
}

// HeadingFor returns the heading that an item with these values uses: the first one
// whose needs are all filled, with a title to show. Without any, the item is untitled.
func (d ItemDefinition) HeadingFor(values ItemValues) (heading ItemHeading, found bool) {
	for _, heading := range d.Headings {
		suits := !slices.ContainsFunc(heading.Needs, func(id string) bool { return !values.Has(id) })
		if suits && slices.ContainsFunc(heading.Title, func(f HeadingField) bool { return values.Has(f.FieldID) }) {
			return heading, true
		}
	}

	return ItemHeading{}, false
}

// KeepsValuesAs tells whether a value of this kind still reads the same in a field
// of the other kind.
func (k FieldKind) KeepsValuesAs(other FieldKind) bool {
	switch k {
	case other:
		return true
	case TextField:
		return other == LongTextField
	case NumberField:
		return other == TextField || other == LongTextField
	default:
		return false
	}
}
