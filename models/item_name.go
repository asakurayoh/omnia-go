package models

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/lang"
)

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

// NamePiece is a part of the name of an item.
type NamePiece struct {
	Text  string `json:"text"`
	Muted bool   `json:"muted"`
}

// ItemName is how the pages name an item. Only its subtitle can be empty.
type ItemName struct {
	Title    []NamePiece `json:"title"`
	Subtitle []NamePiece `json:"subtitle"`
}

// String returns the title without its appearance, nor the space that can end it.
func (n ItemName) String() string {
	var title strings.Builder
	for _, piece := range n.Title {
		title.WriteString(piece.Text)
	}

	return strings.TrimSpace(title.String())
}

// NameOf names an item of the type that has these values, in the language of ctx.
func (t *ItemType) NameOf(ctx context.Context, values ItemValues) ItemName {
	heading, found := t.Definition.V.HeadingFor(values)
	if !found {
		untitled := lang.Get(ctx, ":type without a title", "type", t.Name)

		return ItemName{Title: []NamePiece{{Text: untitled}}, Subtitle: []NamePiece{}}
	}

	return ItemName{
		Title:    t.Definition.V.pieces(ctx, heading.Title, values),
		Subtitle: t.Definition.V.pieces(ctx, heading.Subtitle, values),
	}
}

const (
	// separators make no sense before the first field of a name. Only the texts of the
	// heading lose them: what people typed stays as it is.
	separators = " \t\u00a0,;:·–-"
	// closing are the characters that start the text before a field without a space.
	closing = " \u00a0,;:.)!?…"
)

// pieces writes the filled fields one after the other, with a space between two that
// have nothing else to keep them apart.
func (d ItemDefinition) pieces(ctx context.Context, shown []HeadingField, values ItemValues) []NamePiece {
	pieces, last := []NamePiece{}, ""
	for _, entry := range shown {
		if !values.Has(entry.FieldID) {
			continue
		}
		before := entry.Before
		if last == "" {
			before = strings.TrimLeft(before, separators)
		} else if !strings.HasSuffix(last, " ") && !strings.HasSuffix(last, "(") && !strings.ContainsAny(firstRune(before), closing) {
			before = " " + before
		}
		text := before + d.write(ctx, entry.FieldID, values) + entry.After
		pieces, last = append(pieces, NamePiece{Text: text, Muted: entry.Muted}), text
	}

	return pieces
}

// write returns the value of a filled field, as a name shows it: a "yes or no" field
// that is on shows its own name.
func (d ItemDefinition) write(ctx context.Context, fieldID string, values ItemValues) string {
	i := slices.IndexFunc(d.Fields, func(f ItemField) bool { return f.ID == fieldID })
	switch {
	case i >= 0 && d.Fields[i].Kind == BooleanField:
		return d.Fields[i].Name
	case i >= 0 && d.Fields[i].Kind == NumberField:
		return strings.Replace(values[fieldID], ".", decimalMark(ctx), 1)
	default:
		return values[fieldID]
	}
}

func firstRune(text string) string {
	_, size := utf8.DecodeRuneInString(text)

	return text[:size]
}
