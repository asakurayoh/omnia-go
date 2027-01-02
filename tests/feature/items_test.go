package feature_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/models"
	"app/tests"
)

func itemBody(values map[string]string) map[string]any {
	return map[string]any{"values": values}
}

// bookShelf creates a type of books in a collection, and returns their page too.
func bookShelf(t *testing.T, ctx context.Context, owner *laraveltest.Client) (models.Collection, models.ItemType, string) {
	t.Helper()
	shelf := createCollection(t, ctx, "Shelf")
	owner.From(vinylTypes).PostJSON(vinylTypes, typeBody("Book", shelf)).AssertValid()
	book := onlyType(t, ctx)

	return shelf, book, typePage("/spaces/vinyl", shelf, book)
}

func named(title string) func(*models.Item) {
	return func(i *models.Item) { i.Values = db.NewJSON(models.ItemValues{"title": title}) }
}

func TestOwnersAddItems(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, page := bookShelf(t, vinyl, owner)

	owner.From(page).
		PostJSON(page+"/items", itemBody(map[string]string{"title": "  Dune ", "volume": "1,50", "read": "true"})).
		AssertRedirect(page).
		AssertValid().
		AssertFlash("toast", "The item was added.")
	owner.From(page).
		PostJSON(page+"/items", itemBody(map[string]string{"title": "Emma", "volume": "  ", "read": "false"})).
		AssertValid()

	assertItems(t, vinyl,
		models.ItemValues{"title": "Dune", "volume": "1.50", "read": models.Checked},
		models.ItemValues{"title": "Emma"},
	)
	client.AssertDatabaseHas("items", db.Values{
		"tenant_id": "vinyl", "collection_id": shelf.ID, "item_type_id": book.ID, "version": 1,
	})
}

func TestTheFieldsOfATypeRefuseWhatTheyCannotHold(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	_, _, page := bookShelf(t, vinyl, owner)

	for name, invalid := range map[string]struct {
		values       map[string]string
		field, error string
	}{
		"no title":     {map[string]string{"title": "  "}, "values.title", "Ce champ est obligatoire."},
		"nothing":      {nil, "values.title", "Ce champ est obligatoire."},
		"a long title": {map[string]string{"title": strings.Repeat("é", 256)}, "values.title", "Utilisez au plus 255 caractères."},
		"not a number": {map[string]string{"title": "Dune", "volume": "un"}, "values.volume", "Entrez un nombre, par exemple 12,5."},
		"two decimals": {map[string]string{"title": "Dune", "volume": "1,2,3"}, "values.volume", "Entrez un nombre, par exemple 12,5."},
		"an old field": {
			map[string]string{"title": "Dune", "author": "Herbert"}, "values",
			"Les champs de ce type ont changé. Vérifiez votre saisie, puis enregistrez de nouveau.",
		},
	} {
		t.Log(name)
		owner.From(page).PostJSON(page+"/items", itemBody(invalid.values)).
			AssertInvalidMessage(invalid.field, invalid.error)
	}

	client.AssertDatabaseCount("items", 0)
}

func TestTheItemsOfATypeInACollectionAreListedLastAddedFirst(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, page := bookShelf(t, vinyl, owner)
	film := createType(t, vinyl)
	attic := createCollection(t, vinyl, "Attic", book)
	createItem(t, vinyl, attic, book, named("Elsewhere"))
	emma := createItem(t, vinyl, shelf, book, named("Emma"))
	dune := createItem(t, vinyl, shelf, book, func(i *models.Item) {
		i.Values = db.NewJSON(models.ItemValues{"title": "Dune", "volume": "1.5"})
	})
	piece := func(text string, muted bool) map[string]any { return map[string]any{"text": text, "muted": muted} }

	owner.Get(page).
		AssertInertia("CollectionTypes/Show").
		AssertProp("type.name", "Book").
		AssertProp("type.definition.image_label", "Cover").
		AssertProp("items.data", []any{
			map[string]any{
				"id": dune.ID, "thumbnail": "", "subtitle": []any{},
				"title": []any{piece("Dune", false), piece(", volume 1,5 ", true)},
			},
			// No heading suits it: the only one needs a volume.
			map[string]any{
				"id": emma.ID, "thumbnail": "", "subtitle": []any{}, "title": []any{piece("Book sans titre", false)},
			},
		})
	owner.Get(typePage("/spaces/vinyl", shelf, film)).AssertNotFound()
}

func TestALongListComesInPages(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, page := bookShelf(t, vinyl, owner)
	first := createItem(t, vinyl, shelf, book)
	for range 50 {
		createItem(t, vinyl, shelf, book)
	}

	owner.Get(page).
		AssertPropCount("items.data", 50).
		AssertProp("items.current_page", 1).
		AssertProp("items.last_page", 2)
	owner.Get(page+"?page=2").
		AssertPropCount("items.data", 1).
		AssertProp("items.data.0.id", first.ID)

	// The last page is gone with its only item.
	if err := actions.DeleteItem(vinyl, first); err != nil {
		t.Fatal(err)
	}
	owner.Get(page+"?page=2").AssertPropCount("items.data", 50).AssertProp("items.current_page", 1)
}

func TestAnItemIsNotAddedWithATypeThatItsCollectionStoppedAccepting(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	_, book, _ := bookShelf(t, vinyl, owner)
	attic := createCollection(t, vinyl, "Attic")

	if err := actions.CreateItem(vinyl, attic.ID, book.ID, actions.ItemDetails{Typed: map[string]string{"title": "Dune"}}); !db.IsNotFound(err) {
		t.Errorf("the error is %v", err)
	}
}

func TestItemsAreOnlyAddedWhereTheirTypeIsAccepted(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, page := bookShelf(t, vinyl, owner)
	attic := createCollection(t, vinyl, "Attic")
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "paul@example.com"))
	stamp := createType(t, stamps)
	album := createCollection(t, stamps, "Album", stamp)
	body := itemBody(map[string]string{"title": "Dune"})

	for name, address := range map[string]string{
		"a collection without the type": typePage("/spaces/vinyl", attic, book),
		"another space":                 typePage("/spaces/vinyl", album, stamp),
		"the type of another space":     typePage("/spaces/vinyl", shelf, stamp),
	} {
		t.Log(name)
		owner.From(page).PostJSON(address+"/items", body).AssertNotFound()
	}
	for name, browser := range map[string]*laraveltest.Client{
		"a guest":       client.NewBrowser(),
		"another owner": actingAs(t, client, "paul@example.com"),
	} {
		t.Log(name)
		browser.Post(page+"/items", nil).AssertRedirect("/spaces/vinyl/sign-in")
	}

	client.AssertDatabaseCount("items", 0)
}

func TestTheNameOfAnItemFollowsTheHeadings(t *testing.T) {
	client := tests.New(t)
	field := func(id, before, after string) models.HeadingField {
		return models.HeadingField{FieldID: id, Before: before, After: after}
	}
	itemType := models.ItemType{Name: "Book", Definition: db.NewJSON(models.ItemDefinition{
		Fields: []models.ItemField{
			{ID: "title", Name: "Title", Kind: models.TextField}, {ID: "series", Name: "Series", Kind: models.TextField},
			{ID: "volume", Name: "Volume", Kind: models.NumberField}, {ID: "read", Name: "Read", Kind: models.BooleanField},
		},
		Headings: []models.ItemHeading{
			{Title: []models.HeadingField{field("series", "", ""), field("volume", ", volume ", "")}, Needs: []string{"volume"}},
			{Title: []models.HeadingField{field("title", "", ""), field("series", "(", ")"), field("read", "", "")}},
		},
	})}

	for want, values := range map[string]models.ItemValues{
		"Dune, volume 1.5":     {"series": "Dune", "volume": "1.5", "title": "Messiah"},
		"volume 2":             {"volume": "2"},
		"Dune, volume -2":      {"series": "Dune", "volume": "-2"},
		"Messiah (Dune) Read":  {"title": "Messiah", "series": "Dune", "read": models.Checked},
		"- Intro (...And)":     {"title": "- Intro", "series": "...And"},
		"Emma":                 {"title": "Emma"},
		"Read":                 {"read": models.Checked},
		"Book without a title": {},
	} {
		if name := itemType.NameOf(lang.WithLocale(client.Context(), "en"), values).String(); name != want {
			t.Errorf("the name is %q, want %q", name, want)
		}
	}
	name := itemType.NameOf(lang.WithLocale(client.Context(), "fr"), models.ItemValues{"series": "Dune", "volume": "1.5"})
	if want := []string{"Dune", ", volume 1,5"}; len(name.Title) != 2 || !reflect.DeepEqual([]string{name.Title[0].Text, name.Title[1].Text}, want) {
		t.Errorf("the French name is %v, want %v", name.Title, want)
	}
	glued := itemType.Definition.V
	glued.Headings = []models.ItemHeading{{Title: []models.HeadingField{field("title", "", ""), field("series", "", "")}}}
	itemType.Definition = db.NewJSON(glued)
	if name := itemType.NameOf(client.Context(), models.ItemValues{"title": "1988", "series": "...And Justice"}).String(); name != "1988 ...And Justice" {
		t.Errorf("a value that starts with a point is written %q", name)
	}
	temperature := models.ItemType{Definition: db.NewJSON(models.ItemDefinition{
		Fields:   []models.ItemField{{ID: "degrees", Name: "Degrees", Kind: models.NumberField}},
		Headings: []models.ItemHeading{{Title: []models.HeadingField{field("degrees", " - ", " °C")}}},
	})}
	if name := temperature.NameOf(client.Context(), models.ItemValues{"degrees": "-5"}).String(); name != "-5 °C" {
		t.Errorf("a negative number at the start is written %q", name)
	}
}

func itemPage(item models.Item) string {
	return fmt.Sprintf("/spaces/vinyl/collections/%d/item-types/%d/items/%d", item.CollectionID, item.ItemTypeID, item.ID)
}

func withVersion(version int, values map[string]string) map[string]any {
	return map[string]any{"values": values, "version": version}
}

func TestOwnersSeeChangeAndDeleteAnItem(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, list := bookShelf(t, vinyl, owner)
	dune := createItem(t, vinyl, shelf, book, func(i *models.Item) {
		i.Values = db.NewJSON(models.ItemValues{"title": "Dune", "volume": "1.5"})
	})
	kept := createItem(t, vinyl, shelf, book, named("Emma"))
	page := itemPage(dune)

	owner.Get(page).
		AssertOK().
		AssertInertia("Items/Show").
		AssertTitle("Dune, volume 1,5 · Omnia").
		AssertProp("collection", map[string]any{"id": shelf.ID, "name": "Shelf"}).
		AssertProp("type.name", "Book").
		AssertProp("item.version", 1).
		AssertProp("item.values", map[string]any{"title": "Dune", "volume": "1.5"}).
		AssertProp("item.title.0.text", "Dune")

	owner.From(page).PutJSON(page, withVersion(1, map[string]string{"title": "Dune Messiah", "read": "true"})).
		AssertRedirect(page).
		AssertValid().
		AssertFlash("toast", "The changes were saved.")
	assertItems(t, vinyl, models.ItemValues{"title": "Dune Messiah", "read": models.Checked}, kept.Values.V)
	client.AssertDatabaseHas("items", db.Values{"id": dune.ID, "version": 2})

	owner.From(page).PutJSON(page, withVersion(2, map[string]string{"title": ""})).
		AssertInvalidMessage("values.title", "Ce champ est obligatoire.")

	owner.From(page).Delete(page).
		AssertRedirect(list).
		AssertFlash("toast", "The item was deleted.")
	assertItems(t, vinyl, kept.Values.V)
	owner.Get(page).AssertNotFound()
}

func TestAnItemChangedElsewhereIsNotOverwritten(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, _ := bookShelf(t, vinyl, owner)
	dune := createItem(t, vinyl, shelf, book, named("Dune"))
	page := itemPage(dune)
	owner.From(page).PutJSON(page, withVersion(1, map[string]string{"title": "Dune Messiah"})).AssertValid()

	// Even when something else is wrong too: correcting it would be for nothing.
	for _, title := range []string{"Children of Dune", ""} {
		owner.From(page).PutJSON(page, withVersion(1, map[string]string{"title": title})).AssertInvalidMessage("version",
			"Cet élément a été modifié ailleurs depuis que vous l’avez ouvert. "+
				"Copiez votre saisie, puis fermez cette fenêtre et recommencez.")
	}

	assertItems(t, vinyl, models.ItemValues{"title": "Dune Messiah"})
}

func TestAnItemIsOnlyFoundAtItsAddress(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, _ := bookShelf(t, vinyl, owner)
	attic := createCollection(t, vinyl, "Attic", book)
	dune := createItem(t, vinyl, shelf, book, named("Dune"))
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "paul@example.com"))
	stamp := createType(t, stamps)
	penny := createItem(t, stamps, createCollection(t, stamps, "Album", stamp), stamp)
	elsewhere, foreign := dune, dune
	elsewhere.CollectionID, foreign.ID = attic.ID, penny.ID

	for name, item := range map[string]models.Item{
		"another collection": elsewhere, "another space": penny, "the item of another space": foreign,
	} {
		t.Log(name)
		page := itemPage(item)
		owner.Get(page).AssertNotFound()
		owner.PutJSON(page, withVersion(1, map[string]string{"title": "Mine"})).AssertNotFound()
		owner.Delete(page).AssertNotFound()
	}
	for name, browser := range map[string]*laraveltest.Client{
		"a guest":       client.NewBrowser(),
		"another owner": actingAs(t, client, "paul@example.com"),
	} {
		t.Log(name)
		page := itemPage(dune)
		browser.Get(page).AssertRedirect("/spaces/vinyl/sign-in").AssertPropMissing("item")
		browser.Put(page, nil).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Delete(page).AssertRedirect("/spaces/vinyl/sign-in")
	}

	assertItems(t, vinyl, models.ItemValues{"title": "Dune"})
	client.AssertDatabaseCount("items", 2)
}
