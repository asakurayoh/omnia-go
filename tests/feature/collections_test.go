package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

const vinylCollections = "/spaces/vinyl/collections"

// collectionFields is what the dialog of a collection sends.
func collectionFields(name string, types ...models.ItemType) url.Values {
	fields := url.Values{"name": {name}}
	for _, itemType := range types {
		fields.Add("types[]", fmt.Sprint(itemType.ID))
	}

	return fields
}

func orderFields(collections ...models.Collection) url.Values {
	fields := url.Values{}
	for _, collection := range collections {
		fields.Add("ids[]", fmt.Sprint(collection.ID))
	}

	return fields
}

func assertCollections(t *testing.T, ctx context.Context, want ...string) {
	t.Helper()
	names, err := tenancy.Query[models.Collection](ctx).Scope(models.InOrder).Pluck[string](ctx, "name")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(names) != fmt.Sprint(want) {
		t.Errorf("the collections are %v, want %v", names, want)
	}
}

// ownerOfVinyl returns the browser of the owner of the internal space vinyl, and its context.
func ownerOfVinyl(t *testing.T, client *laraveltest.Client) (*laraveltest.Client, context.Context) {
	t.Helper()
	space := ownedSpace(t, client, "vinyl", "marie@example.com")

	return actingAs(t, client, "marie@example.com"), inSpace(t, client, space)
}

func submit(browser *laraveltest.Client, fields url.Values, address string) *webtest.Response {
	return browser.From(vinylCollections).Post(address, fields)
}

func TestOwnersSeeTheirCollectionsInOrderWithTheirTypes(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", poster, record)
	attic := createCollection(t, vinyl, "Attic")
	createItem(t, vinyl, shelf, poster)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	createCollection(t, stamps, "Album", createType(t, stamps))

	owner.Get(vinylCollections).
		AssertOK().
		AssertInertia("Collections/Index").
		AssertTitle("Collections · Omnia").
		AssertProp("types", []any{
			map[string]any{"id": record.ID, "plural": record.Plural, "icon": "shapes"},
			map[string]any{"id": poster.ID, "plural": poster.Plural, "icon": "shapes"},
		}).
		AssertProp("collections", []any{
			map[string]any{"id": shelf.ID, "name": "Shelf", "typeIds": []any{record.ID, poster.ID}, "itemCounts": map[string]any{fmt.Sprint(poster.ID): 1}},
			map[string]any{"id": attic.ID, "name": "Attic", "typeIds": []any{}, "itemCounts": map[string]any{}},
		})
}

func TestOwnersCreateChangeAndDeleteCollections(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)

	created := submit(owner, collectionFields("Shelf", record, poster), vinylCollections)
	client.AssertDatabaseHas("collections", db.Values{"tenant_id": "vinyl", "name": "Shelf", "position": 1})
	client.AssertDatabaseCount("collection_item_type", 2)
	shelf, err := tenancy.Query[models.Collection](vinyl).First(vinyl)
	if err != nil {
		t.Fatal(err)
	}
	address := fmt.Sprintf("%s/%d", vinylCollections, shelf.ID)
	created.AssertRedirect(address).AssertValid().AssertFlash("toast", "The collection was created.")

	owner.From(vinylCollections).Put(address, collectionFields("Attic", poster)).
		AssertRedirect(vinylCollections).
		AssertValid().
		AssertFlash("toast", "The collection was saved.")
	client.AssertDatabaseHas("collections", db.Values{"id": shelf.ID, "name": "Attic"})
	client.AssertDatabaseCount("collection_item_type", 1)
	client.AssertDatabaseHas("collection_item_type", db.Values{"collection_id": shelf.ID, "item_type_id": poster.ID})

	owner.From(vinylCollections).Delete(address).
		AssertRedirect(vinylCollections).
		AssertFlash("toast", "The collection was deleted.")
	client.AssertDatabaseCount("collections", 0)
	client.AssertDatabaseCount("collection_item_type", 0)
	client.AssertDatabaseCount("item_types", 2)
}

func TestACollectionNeedsANameAndAcceptsTheTypesOfItsSpaceOnly(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record := createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	stamp := createType(t, stamps)
	address := fmt.Sprintf("%s/%d", vinylCollections, shelf.ID)

	for name, invalid := range map[string]struct {
		fields       url.Values
		field, error string
	}{
		"no name":        {collectionFields("  ", record), "name", "Entrez un nom."},
		"a long name":    {collectionFields(strings.Repeat("a", 256), record), "name", "Utilisez au plus 255 caractères."},
		"a foreign type": {collectionFields("Attic", record, stamp), "types", "L’un de ces types n’existe plus. Rechargez la page."},
	} {
		t.Log(name)
		submit(owner, invalid.fields, vinylCollections).
			AssertRedirect(vinylCollections).
			AssertInvalidMessage(invalid.field, invalid.error)
		owner.From(vinylCollections).Put(address, invalid.fields).
			AssertInvalidMessage(invalid.field, invalid.error)
	}

	client.AssertDatabaseCount("collections", 1)
	client.AssertDatabaseHas("collections", db.Values{"id": shelf.ID, "name": "Shelf"})
	client.AssertDatabaseCount("collection_item_type", 1)
}

func TestACollectionCanHaveNoType(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	shelf := createCollection(t, vinyl, "Shelf", createType(t, vinyl))

	submit(owner, collectionFields("Attic"), vinylCollections).AssertRedirect(vinylCollections).AssertValid()
	owner.From(vinylCollections).Put(fmt.Sprintf("%s/%d", vinylCollections, shelf.ID), collectionFields("Shelf")).
		AssertRedirect(vinylCollections).
		AssertValid()

	assertCollections(t, vinyl, "Shelf", "Attic")
	client.AssertDatabaseCount("collection_item_type", 0)
}

func TestTheCollectionOfAnotherSpaceIsNotFound(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record := createType(t, vinyl)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	album := createCollection(t, stamps, "Album", createType(t, stamps))
	address := fmt.Sprintf("%s/%d", vinylCollections, album.ID)

	owner.Get(address).AssertNotFound()
	owner.From(vinylCollections).Put(address, collectionFields("Mine", record)).AssertNotFound()
	owner.From(vinylCollections).Delete(address).AssertNotFound()

	client.AssertDatabaseHas("collections", db.Values{"id": album.ID, "name": "Album"})
	client.AssertDatabaseCount("collection_item_type", 1)
}

func TestOwnersChangeTheOrderOfTheirCollections(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	first, second := createCollection(t, vinyl, "First"), createCollection(t, vinyl, "Second")
	third, fourth := createCollection(t, vinyl, "Third"), createCollection(t, vinyl, "Fourth")
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	album, extra := createCollection(t, stamps, "Album"), createCollection(t, stamps, "Extra")

	owner.From(vinylCollections).Put("/spaces/vinyl/collection-order", orderFields(third, extra, first, third, album)).
		AssertRedirect(vinylCollections).
		AssertValid()

	assertCollections(t, vinyl, "Third", "First", "Second", "Fourth")
	assertCollections(t, stamps, "Album", "Extra")
	client.AssertDatabaseHas("collections", db.Values{"id": album.ID, "position": 1})
	client.AssertDatabaseHas("collections", db.Values{"id": extra.ID, "position": 2})
	client.AssertDatabaseHas("collections", db.Values{"id": second.ID, "position": 3})
	client.AssertDatabaseHas("collections", db.Values{"id": fourth.ID, "position": 4})
}

func TestCollectionsNeedAccessToTheSpace(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	ownedSpace(t, client, "stamps", "paul@example.com")
	record := createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record)
	address := fmt.Sprintf("%s/%d", vinylCollections, shelf.ID)

	for name, browser := range map[string]*laraveltest.Client{
		"a guest":       client.NewBrowser(),
		"another owner": actingAs(t, client, "paul@example.com"),
	} {
		t.Log(name)
		browser.Get(vinylCollections).AssertRedirect("/spaces/vinyl/sign-in")
		submit(browser, collectionFields("Attic", record), vinylCollections).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Get(address).AssertRedirect("/spaces/vinyl/sign-in").AssertPropMissing("types")
		browser.Put(address, collectionFields("Attic", record)).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Delete(address).AssertRedirect("/spaces/vinyl/sign-in")
		browser.Put("/spaces/vinyl/collection-order", orderFields(shelf)).AssertRedirect("/spaces/vinyl/sign-in")
	}

	assertCollections(t, vinyl, "Shelf")
}

func TestCollectionsWorkWhereverTheSpaceAnswers(t *testing.T) {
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
			record := createType(t, acme)
			owner := actingAs(t, client, "marie@example.com")
			list := place.path + "/collections"
			page := place.root + list

			owner.Get(page).AssertInertia("Collections/Index")
			created := owner.From(page).Post(page, collectionFields("Shelf", record)).AssertValid()
			owner.From(page).Post(page, collectionFields("Attic")).AssertRedirect(list).AssertValid()
			collections, err := tenancy.Query[models.Collection](acme).Scope(models.InOrder).Get(acme)
			if err != nil || len(collections) != 2 {
				t.Fatalf("the collections are %v, %v", collections, err)
			}
			first := fmt.Sprintf("%s/%d", page, collections[0].ID)
			created.AssertRedirect(fmt.Sprintf("%s/%d", list, collections[0].ID))
			owner.Get(first).AssertInertia("Collections/Show")
			owner.From(page).Put(first, collectionFields("Office", record)).AssertRedirect(list).AssertValid()
			owner.From(page).Put(place.root+place.path+"/collection-order", orderFields(collections[1], collections[0])).
				AssertRedirect(list).
				AssertValid()
			assertCollections(t, acme, "Attic", "Office")
			owner.From(page).Delete(first).AssertRedirect(list)
			assertCollections(t, acme, "Attic")
		})
	}
}

func TestACollectionKeepsTheTypesOfItsItems(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record, poster)
	createItem(t, vinyl, shelf, record)
	address := fmt.Sprintf("%s/%d", vinylCollections, shelf.ID)

	for _, kept := range [][]models.ItemType{{poster}, {}} {
		owner.From(vinylCollections).Put(address, collectionFields("Attic", kept...)).
			AssertInvalidMessage("types", "Un type qui a encore des éléments dans la collection ne peut pas être retiré.")
	}

	// Nothing was saved, not even the name.
	assertCollections(t, vinyl, "Shelf")
	client.AssertDatabaseCount("collection_item_type", 2)
}

func TestThePageOfACollectionShowsTheLastItemsOfEachType(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster, stamp := createType(t, vinyl), createType(t, vinyl), createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record, poster)
	attic := createCollection(t, vinyl, "Attic", record, stamp)
	// Another order than the one of the creation.
	setOrder[models.ItemType](t, vinyl, poster.ID, record.ID, stamp.ID)
	for i := range 7 {
		createItem(t, vinyl, shelf, record, named(fmt.Sprint("Record ", i+1)))
	}
	// Neither the items of another collection nor those of another type take their place.
	only := createItem(t, vinyl, shelf, poster, named("Poster"))
	createItem(t, vinyl, attic, record)

	page := owner.Get(fmt.Sprintf("%s/%d", vinylCollections, shelf.ID)).
		AssertOK().
		AssertInertia("Collections/Show").
		AssertTitle("Shelf · Omnia").
		AssertProp("collection", map[string]any{"id": shelf.ID, "name": "Shelf"}).
		AssertPropCount("types", 2).
		AssertProp("types.0.id", poster.ID).
		AssertProp("types.0.count", 1).
		AssertPropCount("types.0.newest", 1).
		AssertProp("types.0.newest.0.id", only.ID).
		AssertProp("types.1.id", record.ID).
		AssertProp("types.1.count", 7).
		AssertPropCount("types.1.newest", 5)
	for i := range 5 {
		page.AssertProp(fmt.Sprintf("types.1.newest.%d.title.0.text", i), fmt.Sprint("Record ", 7-i))
	}
}

func TestThePageOfACollectionWithoutATypeIsEmpty(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	// The type of another space can't be chosen.
	createType(t, inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com")))
	attic := createCollection(t, vinyl, "Attic")
	page := fmt.Sprintf("%s/%d", vinylCollections, attic.ID)

	owner.Get(page).AssertOK().AssertProp("types", []any{}).AssertProp("spaceHasTypes", false)

	createType(t, vinyl)
	owner.Get(page).AssertProp("types", []any{}).AssertProp("spaceHasTypes", true)
}
