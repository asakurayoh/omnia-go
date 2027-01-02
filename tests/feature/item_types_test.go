package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

const vinylTypes = "/spaces/vinyl/item-types"

// bookDefinition is the definition that the editor sends for a type of books.
func bookDefinition() map[string]any {
	return map[string]any{
		"image_label": "Cover",
		"fields": []any{
			map[string]any{"id": "title", "name": "Title", "kind": "text", "required": true},
			map[string]any{"id": "volume", "name": "Volume", "kind": "number", "required": false},
			map[string]any{"id": "read", "name": "Read", "kind": "boolean", "required": false},
		},
		"headings": []any{map[string]any{
			"title": []any{
				map[string]any{"field_id": "title", "before": "", "after": "", "muted": false},
				map[string]any{"field_id": "volume", "before": ", volume ", "after": " ", "muted": true},
			},
			"subtitle": []any{},
			"needs":    []any{"volume"},
		}},
		"page": map[string]any{
			"wide":   []any{map[string]any{"field_id": "read", "show_label": true}},
			"narrow": []any{},
			"full":   []any{},
		},
	}
}

// typeBody is what the editor of a type sends.
func typeBody(name string, collections ...models.Collection) map[string]any {
	ids := []int64{}
	for _, collection := range collections {
		ids = append(ids, collection.ID)
	}

	return map[string]any{
		"name":              name,
		"plural":            name + "s",
		"icon":              "book",
		"definition":        bookDefinition(),
		"collections":       ids,
		"create_collection": false,
		"collection_name":   "",
	}
}

func withFirstCollection(body map[string]any, name string) map[string]any {
	body["create_collection"], body["collection_name"] = true, name

	return body
}

func onlyType(t *testing.T, ctx context.Context) models.ItemType {
	t.Helper()
	types, err := tenancy.Query[models.ItemType](ctx).Get(ctx)
	if err != nil || len(types) != 1 {
		t.Fatalf("the types are %v, %v", types, err)
	}

	return types[0]
}

func assertTypes(t *testing.T, ctx context.Context, want ...string) {
	t.Helper()
	names, err := tenancy.Query[models.ItemType](ctx).Scope(models.InOrder).Pluck[string](ctx, "name")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(names, want) {
		t.Errorf("the types are %v, want %v", names, want)
	}
}

func TestOwnersSeeTheirTypesInOrderWithTheirCollections(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	createCollection(t, stamps, "Album", createType(t, stamps))
	createItem(t, vinyl, shelf, record)
	listed := func(itemType models.ItemType, counts map[string]any, collections ...any) map[string]any {
		return map[string]any{
			"id": itemType.ID, "name": itemType.Name, "plural": itemType.Plural, "icon": "shapes",
			"collectionIds": append([]any{}, collections...),
			"itemCounts":    counts,
			"definition": map[string]any{
				"image_label": "Image",
				"fields":      []any{map[string]any{"id": "title", "name": "Title", "kind": "text", "required": true}},
				"headings": []any{map[string]any{
					"title":    []any{map[string]any{"field_id": "title", "before": "", "after": "", "muted": false}},
					"subtitle": []any{},
					"needs":    []any{},
				}},
				"page": map[string]any{"wide": []any{}, "narrow": []any{}, "full": []any{}},
			},
		}
	}

	owner.Get(vinylTypes).
		AssertOK().
		AssertInertia("ItemTypes/Index").
		AssertTitle("Types d’élément · Omnia").
		AssertProp("types", []any{
			listed(record, map[string]any{fmt.Sprint(shelf.ID): 1}, shelf.ID), listed(poster, map[string]any{}),
		}).
		AssertProp("collections", []any{map[string]any{"id": shelf.ID, "name": "Shelf"}})
}

func TestOwnersCreateATypeWithTheFirstCollectionOfTheirSpace(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)

	response := owner.From(vinylTypes).PostJSON(vinylTypes, withFirstCollection(typeBody("Book"), "  My collection "))

	book := onlyType(t, vinyl)
	collection, err := tenancy.Query[models.Collection](vinyl).First(vinyl)
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(typePage("/spaces/vinyl", collection, book)).AssertValid()
	client.AssertDatabaseHas("item_types", db.Values{
		"tenant_id": "vinyl", "name": "Book", "plural": "Books", "icon": "book", "position": 1,
	})
	client.AssertDatabaseHas("collections", db.Values{"tenant_id": "vinyl", "name": "My collection"})
	client.AssertDatabaseHas("collection_item_type", db.Values{"tenant_id": "vinyl", "item_type_id": book.ID})
	definition := book.Definition.V
	if volume := definition.Headings[0].Title[1]; volume.Before != ", volume " || volume.After != " " || !volume.Muted {
		t.Errorf("the texts around the field are %q and %q", volume.Before, volume.After)
	}
	if definition.ImageLabel != "Cover" || len(definition.Fields) != 3 || !slices.Equal(definition.Headings[0].Needs, []string{"volume"}) ||
		!definition.Page.Wide[0].ShowLabel {
		t.Errorf("the definition is %+v", definition)
	}
}

func TestOwnersCreateATypeInTheirCollectionsOrInNone(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)

	owner.From(vinylTypes).PostJSON(vinylTypes, typeBody("Film")).AssertRedirect(vinylTypes).AssertValid()
	client.AssertDatabaseCount("collections", 0)

	shelf := createCollection(t, vinyl, "Shelf")
	createCollection(t, vinyl, "Attic")
	// The space has a collection: the request for a first one is ignored.
	response := owner.From(vinylTypes).
		PostJSON(vinylTypes, withFirstCollection(typeBody("Book", shelf), "My collection"))

	book, err := tenancy.Query[models.ItemType](vinyl).WhereEq("name", "Book").First(vinyl)
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(typePage("/spaces/vinyl", shelf, book)).AssertValid()
	assertTypes(t, vinyl, "Film", "Book")
	client.AssertDatabaseCount("collections", 2)
	client.AssertDatabaseCount("collection_item_type", 1)
	client.AssertDatabaseHas("collection_item_type", db.Values{"collection_id": shelf.ID})
}

func TestOwnersChangeAndDeleteTheirTypes(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf := createCollection(t, vinyl, "Shelf")
	owner.From(vinylTypes).PostJSON(vinylTypes, typeBody("Book", shelf)).AssertValid()
	book := onlyType(t, vinyl)
	address := fmt.Sprintf("%s/%d", vinylTypes, book.ID)

	changed := typeBody("book")
	changed["definition"].(map[string]any)["fields"].([]any)[0].(map[string]any)["name"] = "Heading"
	owner.From(vinylTypes).PutJSON(address, changed).AssertRedirect(vinylTypes).AssertValid()

	saved := onlyType(t, vinyl)
	if field := saved.Definition.V.Fields[0]; saved.Name != "book" || field.ID != "title" || field.Name != "Heading" {
		t.Errorf("the type is %q with the field %+v", saved.Name, field)
	}
	client.AssertDatabaseCount("collection_item_type", 0)

	owner.From(vinylTypes).PutJSON(address, typeBody("book", shelf)).AssertValid()
	owner.From(vinylTypes).Delete(address).
		AssertRedirect("/spaces/vinyl").
		AssertFlash("toast", "The type was deleted.")
	client.AssertDatabaseCount("item_types", 0)
	client.AssertDatabaseCount("collection_item_type", 0)
	client.AssertDatabaseCount("collections", 1)
}

// at returns the map at the path of keys and indexes under value.
func at(value any, path ...any) map[string]any {
	for _, step := range path {
		switch step := step.(type) {
		case string:
			value = value.(map[string]any)[step]
		case int:
			value = value.([]any)[step]
		}
	}

	return value.(map[string]any)
}

func TestATypeIsRefusedWhenItDoesNotHoldTogether(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	createType(t, vinyl, func(i *models.ItemType) { i.Name = "Film" })
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	album := createCollection(t, stamps, "Album")
	long := strings.Repeat("a", 256)
	field := func(id, name string) map[string]any {
		return map[string]any{"id": id, "name": name, "kind": "text", "required": false}
	}
	heading := func(b map[string]any) map[string]any { return at(b, "definition", "headings", 0) }
	set := func(key string, value any) func(map[string]any) { return func(b map[string]any) { b[key] = value } }
	define := func(key string, value any) func(map[string]any) {
		return func(b map[string]any) { at(b, "definition")[key] = value }
	}
	change := func(key string, value any, path ...any) func(map[string]any) {
		return func(b map[string]any) { at(b, path...)[key] = value }
	}
	manyFields := make([]any, 101)
	for i := range manyFields {
		manyFields[i] = field(fmt.Sprint("f", i), fmt.Sprint("Field ", i))
	}
	oneHeading := map[string]any{
		"title":    []any{map[string]any{"field_id": "title"}},
		"subtitle": []any{},
		"needs":    []any{},
	}

	for name, invalid := range map[string]struct {
		change func(map[string]any)
		field  string
	}{
		"no name":               {set("name", "  "), "name"},
		"a long name":           {set("name", long), "name"},
		"the name of a type":    {set("name", "FILM"), "name"},
		"no plural":             {set("plural", ""), "plural"},
		"a long plural":         {set("plural", long), "plural"},
		"no icon":               {set("icon", ""), "icon"},
		"an unknown icon":       {set("icon", "rocket"), "icon"},
		"no image label":        {define("image_label", " "), "definition.image_label"},
		"no field":              {define("fields", []any{}), "definition.fields"},
		"too many fields":       {define("fields", manyFields), "definition.fields"},
		"an ID with a capital":  {change("id", "Title", "definition", "fields", 0), "definition.fields.0.id"},
		"a long ID":             {change("id", strings.Repeat("a", 37), "definition", "fields", 0), "definition.fields.0.id"},
		"the same ID twice":     {change("id", "title", "definition", "fields", 1), "definition.fields"},
		"a field with no name":  {change("name", "", "definition", "fields", 0), "definition.fields.0.name"},
		"a long field name":     {change("name", long, "definition", "fields", 0), "definition.fields.0.name"},
		"the same name twice":   {change("name", "TITLE", "definition", "fields", 1), "definition.fields"},
		"an unknown kind":       {change("kind", "date", "definition", "fields", 0), "definition.fields.0.kind"},
		"a required yes or no":  {change("required", true, "definition", "fields", 2), "definition.fields.2.required"},
		"no heading":            {define("headings", []any{}), "definition.headings"},
		"too many headings":     {define("headings", slices.Repeat([]any{oneHeading}, 21)), "definition.headings"},
		"a heading, no title":   {func(b map[string]any) { heading(b)["title"] = []any{} }, "definition.headings"},
		"an unknown title":      {change("field_id", "nope", "definition", "headings", 0, "title", 0), "definition.headings"},
		"twice in a heading":    {func(b map[string]any) { heading(b)["subtitle"] = heading(b)["title"] }, "definition.headings"},
		"a need from elsewhere": {func(b map[string]any) { heading(b)["needs"] = []any{"read"} }, "definition.headings"},
		"a need named twice": {
			func(b map[string]any) { heading(b)["needs"] = []any{"volume", "volume"} }, "definition.headings",
		},
		"a long text before": {
			change("before", strings.Repeat(" ", 51), "definition", "headings", 0, "title", 0),
			"definition.headings",
		},
		"a long text after": {
			change("after", long, "definition", "headings", 0, "title", 0),
			"definition.headings",
		},
		"an unknown field on the page": {
			change("field_id", "nope", "definition", "page", "wide", 0), "definition.page",
		},
		"twice on the page": {
			func(b map[string]any) { at(b, "definition", "page")["full"] = at(b, "definition", "page")["wide"] },
			"definition.page",
		},
		"a collection of another space": {set("collections", []int64{album.ID}), "collections"},
		"a first collection, no name": {
			func(b map[string]any) { withFirstCollection(b, " ") }, "collection_name",
		},
	} {
		t.Log(name)
		body := typeBody("Book")
		invalid.change(body)
		owner.From(vinylTypes).PostJSON(vinylTypes, body).AssertInvalid(invalid.field)
	}

	assertTypes(t, vinyl, "Film")
	client.AssertDatabaseCount("collections", 1)
	client.AssertDatabaseCount("collection_item_type", 0)
}

// The editor reads every list, so a missing one must not come back as null.
func TestTheListsThatARequestLeavesOutAreEmpty(t *testing.T) {
	client := tests.New(t)
	owner, _ := ownerOfVinyl(t, client)
	body := typeBody("Book")
	delete(at(body, "definition"), "page")
	heading := at(body, "definition", "headings", 0)
	heading["subtitle"] = nil
	delete(heading, "needs")

	owner.From(vinylTypes).PostJSON(vinylTypes, body).AssertValid()

	owner.Get(vinylTypes).
		AssertProp("types.0.definition.page", map[string]any{"wide": []any{}, "narrow": []any{}, "full": []any{}}).
		AssertProp("types.0.definition.headings.0.subtitle", []any{}).
		AssertProp("types.0.definition.headings.0.needs", []any{}).
		AssertDontSee(`"subtitle":null`).
		AssertDontSee(`"needs":null`)
}

func TestASecondTypeCannotTakeTheNameOfAnother(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	createType(t, vinyl, func(i *models.ItemType) { i.Name = "Book" })
	film := createType(t, vinyl, func(i *models.ItemType) { i.Name = "Film" })

	owner.From(vinylTypes).PutJSON(fmt.Sprintf("%s/%d", vinylTypes, film.ID), typeBody("book")).
		AssertInvalidMessage("name", "Ce type existe déjà.")

	assertTypes(t, vinyl, "Book", "Film")
}

func TestTheTypeOfAnotherSpaceIsNotFound(t *testing.T) {
	client := tests.New(t)
	owner, _ := ownerOfVinyl(t, client)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	stamp := createType(t, stamps)
	address := fmt.Sprintf("%s/%d", vinylTypes, stamp.ID)

	owner.From(vinylTypes).PutJSON(address, typeBody("Mine")).AssertNotFound()
	owner.From(vinylTypes).Delete(address).AssertNotFound()

	assertTypes(t, stamps, stamp.Name)
}

func TestOwnersChangeTheOrderOfTheirTypes(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	first, second := createType(t, vinyl), createType(t, vinyl)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	stamp := createType(t, stamps)

	owner.From(vinylTypes).
		PutJSON("/spaces/vinyl/item-type-order", map[string]any{"ids": []int64{second.ID, stamp.ID, first.ID}}).
		AssertRedirect(vinylTypes).
		AssertValid()

	assertTypes(t, vinyl, second.Name, first.Name)
	client.AssertDatabaseHas("item_types", db.Values{"id": stamp.ID, "position": 1})
}

func TestTypesNeedAccessToTheSpace(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	ownedSpace(t, client, "stamps", "paul@example.com")
	record := createType(t, vinyl)
	address := fmt.Sprintf("%s/%d", vinylTypes, record.ID)

	for name, browser := range map[string]*laraveltest.Client{
		"a guest":       client.NewBrowser(),
		"another owner": actingAs(t, client, "paul@example.com"),
	} {
		t.Log(name)
		browser.Get(vinylTypes).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Post(vinylTypes, url.Values{"name": {"Book"}}).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Put(address, url.Values{"name": {"Book"}}).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Delete(address).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Put("/spaces/vinyl/item-type-order", url.Values{"ids[]": {"1"}}).
			AssertRedirect("/spaces/vinyl/sign-in")
	}

	assertTypes(t, vinyl, record.Name)
}

func TestTypesWorkWhereverTheSpaceAnswers(t *testing.T) {
	for access, place := range map[models.SpaceAccess]struct{ root, path string }{
		models.InternalSpace:  {"", "/spaces/acme"},
		models.SubdomainSpace: {subdomainAddress, ""},
		models.DomainSpace:    {domainAddress, ""},
	} {
		t.Run(string(access), func(t *testing.T) {
			client := tests.New(t)
			details := newSpace("acme", "marie@example.com")
			details.Access = access
			if access == models.DomainSpace {
				details.Domain = "collection-acme.test"
			}
			acme := inSpace(t, client, spaceWith(t, client, details))
			owner := actingAs(t, client, "marie@example.com")
			list := place.path + "/item-types"
			page := place.root + list

			owner.Get(page).AssertInertia("ItemTypes/Index")
			owner.From(page).PostJSON(page, typeBody("Book")).AssertRedirect(list).AssertValid()
			owner.From(page).PostJSON(page, typeBody("Film")).AssertRedirect(list).AssertValid()
			types, err := tenancy.Query[models.ItemType](acme).Scope(models.InOrder).Get(acme)
			if err != nil || len(types) != 2 {
				t.Fatalf("the types are %v, %v", types, err)
			}
			first := fmt.Sprintf("%s/%d", page, types[0].ID)
			owner.From(page).PutJSON(first, typeBody("Novel")).AssertRedirect(list).AssertValid()
			owner.From(page).
				PutJSON(place.root+place.path+"/item-type-order", map[string]any{"ids": []int64{types[1].ID, types[0].ID}}).
				AssertRedirect(list).
				AssertValid()
			assertTypes(t, acme, "Film", "Novel")
			owner.From(page).Delete(first).AssertRedirect(list)
			assertTypes(t, acme, "Film")
		})
	}
}

func TestTheIconsOfTheTypesAreThoseThatThePagesKnow(t *testing.T) {
	source, err := os.ReadFile("../../resources/js/lib/type-icons.ts")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, match := range regexp.MustCompile(`(?m)^    (\w+): \{ icon:`).FindAllStringSubmatch(string(source), -1) {
		keys = append(keys, match[1])
	}

	if !slices.Equal(keys, models.TypeIcons) {
		t.Errorf("type-icons.ts has the icons %v, and models.TypeIcons %v", keys, models.TypeIcons)
	}
}

func TestATypeWithItemsIsNotDeletedNorTakenOutOfTheirCollection(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record := createType(t, vinyl)
	createItem(t, vinyl, createCollection(t, vinyl, "Shelf", record), record)
	address := fmt.Sprintf("%s/%d", vinylTypes, record.ID)

	owner.From(vinylTypes).Delete(address).
		AssertRedirect(vinylTypes).
		AssertInvalidMessage("item_type", "Ce type a encore des éléments. Supprimez-les avant de supprimer le type.")
	owner.From(vinylTypes).PutJSON(address, typeBody("Book")).
		AssertInvalidMessage("collections", "Une collection qui a encore des éléments de ce type ne peut pas être retirée.")

	assertTypes(t, vinyl, record.Name)
	client.AssertDatabaseCount("collection_item_type", 1)
}

// typeOfBooks creates a type of books with three items in a collection: one with every
// field, one with a title only, and one with a volume only.
func typeOfBooks(t *testing.T, ctx context.Context, owner *laraveltest.Client) (models.Collection, models.ItemType, string) {
	t.Helper()
	shelf := createCollection(t, ctx, "Shelf")
	owner.From(vinylTypes).PostJSON(vinylTypes, typeBody("Book", shelf)).AssertValid()
	book := onlyType(t, ctx)
	for _, values := range []models.ItemValues{
		{"title": "Dune", "volume": "1.5", "read": models.Checked},
		{"title": "Emma"},
		{"volume": "3"},
	} {
		createItem(t, ctx, shelf, book, func(i *models.Item) { i.Values = db.NewJSON(values) })
	}

	return shelf, book, fmt.Sprintf("%s/%d", vinylTypes, book.ID)
}

func assertItems(t *testing.T, ctx context.Context, want ...models.ItemValues) {
	t.Helper()
	items, err := tenancy.Query[models.Item](ctx).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]models.ItemValues, len(items))
	for i, item := range items {
		got[i] = item.Values.V
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the items are %v, want %v", got, want)
	}
}

func TestOwnersConfirmWhatAChangeOfTypeErases(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, book, address := typeOfBooks(t, vinyl, owner)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	stamp := createType(t, stamps)
	penny := createItem(t, stamps, createCollection(t, stamps, "Album", stamp), stamp)
	all := []models.ItemValues{
		{"title": "Dune", "volume": "1.5", "read": models.Checked}, {"title": "Emma"}, {"volume": "3"},
	}
	// Without its title, and with the volume as a "yes or no" that the heading doesn't need.
	changed := typeBody("Book", shelf)
	definition := at(changed, "definition")
	definition["fields"] = definition["fields"].([]any)[1:]
	at(definition, "fields", 0)["kind"] = "boolean"
	heading := at(definition, "headings", 0)
	heading["title"], heading["needs"] = heading["title"].([]any)[1:], []any{}
	effects := "2 éléments : la valeur du champ « Title » sera effacée.\n" +
		"2 éléments : la valeur du champ « Volume » sera effacée.\n" +
		"2 éléments : aucun modèle d’entête ne leur convient. Omnia les appellera « Book sans titre »."

	for _, confirmed := range []string{"", "1 élément : la valeur du champ « Title » sera effacée."} {
		changed["confirmed_effects"] = confirmed
		owner.From(vinylTypes).PutJSON(address, changed).AssertInvalidMessage("effects", effects)
	}
	assertItems(t, vinyl, all...)
	if saved := onlyType(t, vinyl); len(saved.Definition.V.Fields) != 3 {
		t.Errorf("a refused change was saved: %+v", saved.Definition.V)
	}

	changed["confirmed_effects"] = effects
	owner.From(vinylTypes).PutJSON(address, changed).AssertRedirect(vinylTypes).AssertValid()
	assertItems(t, vinyl, models.ItemValues{"read": models.Checked}, models.ItemValues{}, models.ItemValues{})
	assertItems(t, stamps, penny.Values.V)
	client.AssertDatabaseMissing("items", db.Values{"item_type_id": book.ID, "version": 1})
}

func TestTheEffectsOfAChangeOfTypeWriteLargeNumbersInTheLanguageOfTheSpace(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, _, address := typeOfBooks(t, vinyl, owner)
	// Two items have a volume.
	if _, err := db.Exec(vinyl, `insert into items (tenant_id, collection_id, item_type_id, "values", version, created_at, updated_at)
		select tenant_id, collection_id, item_type_id, '{"title": "Dune", "volume": "1"}', 1, now(), now()
		from (select * from items limit 1) as item, generate_series(1, 1198)`); err != nil {
		t.Fatal(err)
	}
	changed := typeBody("Book", shelf)
	at(changed, "definition", "fields", 1)["kind"] = "boolean"

	for language, effect := range map[models.Language]string{
		models.French:  "1200 éléments : la valeur du champ « Volume » sera effacée.",
		models.English: "1,200 items: the value of the field “Volume” will be erased.",
	} {
		if _, err := db.Table("spaces").Update(vinyl, db.Values{"language": language}); err != nil {
			t.Fatal(err)
		}
		changed["confirmed_effects"] = ""
		owner.From(vinylTypes).PutJSON(address, changed).AssertInvalidMessage("effects", effect)
	}
}

func TestAChangeThatCostsTheItemsNothingNeedsNoConfirmation(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf, _, address := typeOfBooks(t, vinyl, owner)
	changed := typeBody("Novel", shelf)
	at(changed, "definition", "fields", 0)["name"] = "Name"
	at(changed, "definition", "fields", 0)["kind"] = "long_text"
	at(changed, "definition", "fields", 1)["kind"] = "text"

	owner.From(vinylTypes).PutJSON(address, changed).AssertValid()

	assertItems(t, vinyl,
		models.ItemValues{"title": "Dune", "volume": "1.5", "read": models.Checked},
		models.ItemValues{"title": "Emma"},
		models.ItemValues{"volume": "3"},
	)
	client.AssertDatabaseCount("items", 3)
}
