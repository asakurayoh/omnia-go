package feature_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// inSpace returns the context that the requests of the space have.
func inSpace(t *testing.T, client *laraveltest.Client, space models.Space) context.Context {
	t.Helper()
	ctx, err := tenancy.Initialize(client.Context(), &tenancy.Tenant{ID: space.TenantID})
	if err != nil {
		t.Fatal(err)
	}

	return ctx
}

func createType(t *testing.T, ctx context.Context, states ...func(*models.ItemType)) models.ItemType {
	t.Helper()
	itemType, err := factories.ItemType.Create(ctx, states...)
	if err != nil {
		t.Fatal(err)
	}

	return itemType
}

// createCollection creates a collection that accepts the types.
func createCollection(t *testing.T, ctx context.Context, name string, types ...models.ItemType) models.Collection {
	t.Helper()
	collection, err := factories.Collection.Create(ctx, func(c *models.Collection) { c.Name = name })
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(types))
	for i, itemType := range types {
		ids[i] = itemType.ID
	}
	if err := actions.SetItemTypes(ctx, &collection, ids); err != nil {
		t.Fatal(err)
	}

	return collection
}

func TestTheCatalogueOfASpaceStaysInIt(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	record, stamp := createType(t, vinyl), createType(t, stamps)
	shelf, album := createCollection(t, vinyl, "Shelf", record), createCollection(t, stamps, "Album", stamp)

	if record.TenantID != "vinyl" || album.TenantID != "stamps" {
		t.Errorf("the rows are in the spaces %q and %q", record.TenantID, album.TenantID)
	}
	names, err := tenancy.Query[models.Collection](vinyl).Pluck[string](vinyl, "name")
	if err != nil || len(names) != 1 || names[0] != "Shelf" {
		t.Errorf("the collections of the space are %v, %v", names, err)
	}

	for name, write := range map[string]func() error{
		"update a type":       func() error { return model.Update(vinyl, &stamp, db.Values{"name": "Mine"}) },
		"delete a type":       func() error { return model.Delete(vinyl, &stamp) },
		"update a collection": func() error { return model.Update(vinyl, &album, db.Values{"name": "Mine"}) },
		"delete a collection": func() error { return model.Delete(vinyl, &album) },
		"empty a collection":  func() error { return actions.SetItemTypes(vinyl, &album, nil) },
		"withdraw a type":     func() error { return actions.SetCollections(vinyl, &stamp, nil) },
	} {
		if _, refused := errors.AsType[*tenancy.OtherTenantError](write()); !refused {
			t.Errorf("another space could %s", name)
		}
	}
	if err := actions.SetItemTypes(vinyl, &shelf, []int64{record.ID, stamp.ID}); !errors.Is(err, actions.ErrNotInSpace) {
		t.Errorf("the type of another space gave %v", err)
	}
	if err := actions.SetCollections(vinyl, &record, []int64{album.ID}); !errors.Is(err, actions.ErrNotInSpace) {
		t.Errorf("the collection of another space gave %v", err)
	}
	client.AssertDatabaseCount("collection_item_type", 2)
}

func TestTheDatabaseRefusesACollectionWithTheTypeOfAnotherSpace(t *testing.T) {
	for _, tenant := range []string{"vinyl", "stamps"} {
		t.Run(tenant, func(t *testing.T) {
			client := tests.New(t)
			vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
			stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
			shelf, stamp := createCollection(t, vinyl, "Shelf"), createType(t, stamps)

			_, err := db.Exec(client.Context(),
				"insert into collection_item_type (tenant_id, collection_id, item_type_id) values (?, ?, ?)",
				tenant, shelf.ID, stamp.ID)

			if err == nil || !strings.Contains(err.Error(), "violates foreign key constraint") {
				t.Errorf("the database answered %v", err)
			}
		})
	}
}

func TestTheNameOfATypeIsUniqueInItsSpaceOnly(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	named := func(name string) func(*models.ItemType) { return func(i *models.ItemType) { i.Name = name } }

	createType(t, vinyl, named("Book"))
	createType(t, stamps, named("Book"))

	if _, err := factories.ItemType.Create(vinyl, named("BOOK")); !db.IsUniqueViolation(err) {
		t.Errorf("a second type with the same name gave %v", err)
	}
}

func TestNewTypesAndCollectionsComeLastInTheirSpace(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	createType(t, stamps)
	createCollection(t, stamps, "Album")

	for want := int64(1); want <= 2; want++ {
		itemType, collection := createType(t, vinyl), createCollection(t, vinyl, fmt.Sprint("Shelf ", want))
		if itemType.Position != want || collection.Position != want {
			t.Errorf("the positions are %d and %d, want %d", itemType.Position, collection.Position, want)
		}
	}
}

func TestDeletingASpaceDeletesItsCatalogueOnly(t *testing.T) {
	client := tests.New(t)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	vinyl := inSpace(t, client, space)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	createCollection(t, vinyl, "Shelf", createType(t, vinyl))
	createCollection(t, stamps, "Album", createType(t, stamps))

	deleteFromSettings(actingAs(t, client, "marie@example.com"), space, "vinyl").AssertValid()

	for _, table := range []string{"item_types", "collections", "collection_item_type"} {
		client.AssertDatabaseMissing(table, db.Values{"tenant_id": "vinyl"})
		client.AssertDatabaseCount(table, 1)
	}
}

func TestDeletingACollectionKeepsItsTypes(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	record := createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record)

	if err := model.Delete(vinyl, &shelf); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("collection_item_type", 0)
	client.AssertModelExists(&record)
}

func TestLinkingReplacesTheEarlierLinks(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf, attic := createCollection(t, vinyl, "Shelf", record), createCollection(t, vinyl, "Attic", record)
	assertLinks := func(want ...db.Values) {
		t.Helper()
		client.AssertDatabaseCount("collection_item_type", len(want))
		for _, link := range want {
			client.AssertDatabaseHas("collection_item_type", link)
		}
	}
	link := func(collection models.Collection, itemType models.ItemType) db.Values {
		return db.Values{"tenant_id": "vinyl", "collection_id": collection.ID, "item_type_id": itemType.ID}
	}

	if err := actions.SetItemTypes(vinyl, &shelf, []int64{poster.ID}); err != nil {
		t.Fatal(err)
	}
	assertLinks(link(shelf, poster), link(attic, record))

	if err := actions.SetCollections(vinyl, &poster, []int64{attic.ID}); err != nil {
		t.Fatal(err)
	}
	assertLinks(link(attic, poster), link(attic, record))

	if err := actions.SetCollections(vinyl, &poster, nil); err != nil {
		t.Fatal(err)
	}
	assertLinks(link(attic, record))

	if err := actions.SetItemTypes(vinyl, &attic, nil); err != nil {
		t.Fatal(err)
	}
	assertLinks()
}

// createItem adds an item of the type, which has the fields of the factory, to the collection.
func createItem(t *testing.T, ctx context.Context, collection models.Collection, itemType models.ItemType, states ...func(*models.Item)) models.Item {
	t.Helper()
	item, err := factories.Item.Create(ctx, append([]func(*models.Item){func(i *models.Item) {
		i.CollectionID, i.ItemTypeID = collection.ID, itemType.ID
	}}, states...)...)
	if err != nil {
		t.Fatal(err)
	}

	return item
}

func TestTheItemsOfASpaceStayInIt(t *testing.T) {
	client := tests.New(t)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	vinyl := inSpace(t, client, space)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	record, stamp := createType(t, vinyl), createType(t, stamps)
	shelf, album := createCollection(t, vinyl, "Shelf", record), createCollection(t, stamps, "Album", stamp)
	createItem(t, vinyl, shelf, record)
	penny := createItem(t, stamps, album, stamp)

	for name, write := range map[string]func() error{
		"update an item": func() error { return model.Update(vinyl, &penny, db.Values{"version": 2}) },
		"delete an item": func() error { return model.Delete(vinyl, &penny) },
	} {
		if _, refused := errors.AsType[*tenancy.OtherTenantError](write()); !refused {
			t.Errorf("another space could %s", name)
		}
	}
	counts, err := models.CountItems(vinyl)
	if want := (models.ItemCount{CollectionID: shelf.ID, ItemTypeID: record.ID, Count: 1}); err != nil || len(counts) != 1 || counts[0] != want {
		t.Errorf("the counts are %v, %v", counts, err)
	}

	deleteFromSettings(actingAs(t, client, "marie@example.com"), space, "vinyl").AssertValid()
	client.AssertDatabaseCount("items", 1)
	client.AssertModelExists(&penny)
}

func TestTheDatabaseRefusesAnItemWhoseTypeIsNotInItsCollection(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	shelf, poster := createCollection(t, vinyl, "Shelf"), createType(t, vinyl)

	_, err := factories.Item.Create(vinyl, func(i *models.Item) { i.CollectionID, i.ItemTypeID = shelf.ID, poster.ID })

	if db.FailureOf(err) != db.ForeignKeyViolation {
		t.Errorf("the database answered %v", err)
	}
}

func TestATypeWithItemsStaysInTheirCollection(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf, attic := createCollection(t, vinyl, "Shelf", record, poster), createCollection(t, vinyl, "Attic", record)
	createItem(t, vinyl, shelf, record)

	for name, refused := range map[string]error{
		"deleting the type":               actions.DeleteItemType(vinyl, &record),
		"emptying the collection":         actions.SetItemTypes(vinyl, &shelf, nil),
		"replacing the types":             actions.SetItemTypes(vinyl, &shelf, []int64{poster.ID}),
		"moving the type":                 actions.SetCollections(vinyl, &record, []int64{attic.ID}),
		"taking the type out of them all": actions.SetCollections(vinyl, &record, nil),
	} {
		if !errors.Is(refused, actions.ErrTypeInUse) {
			t.Errorf("%s gave %v", name, refused)
		}
	}
	client.AssertDatabaseCount("collection_item_type", 3)

	// What holds no item can go.
	if err := errors.Join(
		actions.SetItemTypes(vinyl, &shelf, []int64{record.ID}),
		actions.SetCollections(vinyl, &record, []int64{shelf.ID}),
		actions.DeleteItemType(vinyl, &poster),
	); err != nil {
		t.Error(err)
	}
	client.AssertDatabaseCount("collection_item_type", 1)
}

// The checks of the actions can miss an item that another request adds at the same time.
func TestTheDatabaseKeepsATypeThatHasItems(t *testing.T) {
	for name, query := range map[string]string{
		"its deletion":             "delete from item_types",
		"its removal from a shelf": "delete from collection_item_type",
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
			record := createType(t, vinyl)
			createItem(t, vinyl, createCollection(t, vinyl, "Shelf", record), record)

			if _, err := db.Exec(client.Context(), query); db.FailureOf(err) != db.ForeignKeyViolation {
				t.Errorf("the database answered %v", err)
			}
		})
	}
}

func TestDeletingACollectionDeletesItsItems(t *testing.T) {
	client := tests.New(t)
	vinyl := inSpace(t, client, ownedSpace(t, client, "vinyl", "marie@example.com"))
	record := createType(t, vinyl)
	shelf, attic := createCollection(t, vinyl, "Shelf", record), createCollection(t, vinyl, "Attic", record)
	createItem(t, vinyl, shelf, record)
	kept := createItem(t, vinyl, attic, record)

	if err := model.Delete(vinyl, &shelf); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("items", 1)
	client.AssertModelExists(&kept)
	client.AssertModelExists(&record)
}
