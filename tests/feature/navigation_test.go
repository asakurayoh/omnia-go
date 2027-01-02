package feature_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// menuLink is a type, as the menu and the dialog of a collection have it.
func menuLink(itemType models.ItemType) map[string]any {
	return map[string]any{"id": itemType.ID, "plural": itemType.Plural, "icon": itemType.Icon}
}

func menuGroup(collection models.Collection, types ...models.ItemType) map[string]any {
	links := []any{}
	for _, itemType := range types {
		link := menuLink(itemType)
		link["count"] = 0
		links = append(links, link)
	}

	return map[string]any{"id": collection.ID, "name": collection.Name, "types": links}
}

func menuProp(canOrganize bool, groups ...any) map[string]any {
	return map[string]any{"collections": append([]any{}, groups...), "canOrganize": canOrganize}
}

func typePage(root string, collection models.Collection, itemType models.ItemType) string {
	return fmt.Sprintf("%s/collections/%d/item-types/%d", root, collection.ID, itemType.ID)
}

func setOrder[T any](t *testing.T, ctx context.Context, ids ...int64) {
	t.Helper()
	if err := actions.SetOrder[T](ctx, ids); err != nil {
		t.Fatal(err)
	}
}

func TestEveryPageBehindSignInOfASpaceHasItsMenu(t *testing.T) {
	for _, host := range []string{"", subdomainAddress} {
		t.Run("at "+host, func(t *testing.T) {
			client := tests.New(t)
			var space models.Space
			root := "/spaces/vinyl"
			if host == "" {
				space = ownedSpace(t, client, "vinyl", "marie@example.com")
			} else {
				space = subdomainSpace(t, client, "acme", "marie@example.com")
				root = host
			}
			owner := actingAs(t, client, "marie@example.com")
			ctx := inSpace(t, client, space)
			record, poster := createType(t, ctx), createType(t, ctx)
			shelf := createCollection(t, ctx, "Shelf", poster, record)
			attic := createCollection(t, ctx, "Attic")
			wall := createCollection(t, ctx, "Wall", poster)
			// Another order than the one of the creation.
			setOrder[models.ItemType](t, ctx, poster.ID, record.ID)
			setOrder[models.Collection](t, ctx, wall.ID, shelf.ID, attic.ID)
			stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
			createCollection(t, stamps, "Album", createType(t, stamps))

			want := menuProp(true, menuGroup(wall, poster), menuGroup(shelf, poster, record))
			home := root
			if host != "" {
				home = root + "/"
			}
			for _, page := range []string{
				home, root + "/collections", root + "/item-types", root + "/profile", root + "/settings",
				typePage(root, shelf, record),
			} {
				owner.Get(page).AssertOK().AssertProp("menu", want)
			}
		})
	}
}

func TestTheMenuTellsThatATypeInNoCollectionExists(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	owner.Get("/spaces/vinyl").AssertProp("menu", menuProp(false))

	createType(t, vinyl)

	owner.Get("/spaces/vinyl").AssertProp("menu", menuProp(true))
}

func TestACollectionWithoutATypeIsNotInTheMenuButCanBeManaged(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	attic := createCollection(t, vinyl, "Attic")
	address := fmt.Sprintf("%s/%d", vinylCollections, attic.ID)

	owner.Get("/spaces/vinyl").AssertProp("menu", menuProp(true))

	owner.From(vinylCollections).Put(address, collectionFields("Cellar")).AssertRedirect(vinylCollections).AssertValid()
	assertCollections(t, vinyl, "Cellar")
	submit(owner, collectionFields("Shelf"), vinylCollections).AssertInvalid("types")

	// As soon as there is a type to choose, the collection needs one.
	createType(t, vinyl)
	owner.From(vinylCollections).Put(address, collectionFields("Attic")).AssertInvalid("types")

	owner.From(vinylCollections).Delete(address).AssertRedirect(vinylCollections)
	assertCollections(t, vinyl)
}

func TestDeletingTheLastTypeLeadsToTheHomePage(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)
	// The types of another space don't count.
	createType(t, inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com")))

	owner.From(vinylTypes).Delete(fmt.Sprintf("%s/%d", vinylTypes, record.ID)).AssertRedirect(vinylTypes)
	owner.From(vinylTypes).Delete(fmt.Sprintf("%s/%d", vinylTypes, poster.ID)).
		AssertRedirect("/spaces/vinyl").
		AssertInertia("Homes/Show").
		AssertFlash("toast", "The type was deleted.")
}

func TestOnlyThePagesBehindSignInOfASpaceHaveAMenu(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
	createType(t, inSpace(t, client, vinyl))
	ownedSpace(t, client, "cameras", "sam@example.com")
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	for name, visitor := range map[string]*laraveltest.Client{
		"guest":    client.NewBrowser(),
		"stranger": actingAs(t, client, "sam@example.com"),
	} {
		t.Run(name, func(t *testing.T) {
			visitor.Get("/spaces/vinyl").
				AssertRedirect("/spaces/vinyl/sign-in").
				AssertInertia("SignInCodes/Create").
				AssertPropMissing("menu")
		})
	}
	askForCodeAt(client, "/spaces/vinyl", "marie@example.com").AssertPropMissing("menu")
	enterCodeAt(client, "/spaces/vinyl", "ACDEF").AssertInertia("Sessions/Create").AssertPropMissing("menu")
	emails.AssertSentTimes[mails.SignInCode](1)
	signedIn := client.NewBrowser().ActingAs(&admin)
	signedIn.Get("/admin").AssertOK().AssertPropMissing("menu").AssertPropMissing("types")
	signedIn.Get("/admin/spaces").AssertOK().AssertPropMissing("menu")
}

func TestTheHomePageOfASpaceHasWhatItsWelcomeAndItsDialogNeed(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	home := func() {
		owner.Get("/spaces/vinyl").
			AssertOK().
			AssertInertia("Homes/Show").
			AssertPropMissing("address").
			AssertPropMissing("email").
			AssertPropMissing("role").
			AssertPropMissing("setup")
	}

	home()
	owner.Get("/spaces/vinyl").AssertProp("types", []any{}).AssertProp("collections", []any{})

	record := createType(t, vinyl)
	home()
	owner.Get("/spaces/vinyl").AssertProp("types", []any{menuLink(record)}).AssertProp("collections", []any{})

	shelf := createCollection(t, vinyl, "Shelf", record)
	home()
	owner.Get("/spaces/vinyl").
		AssertProp("collections", []any{map[string]any{"id": shelf.ID, "name": "Shelf", "typeIds": []any{record.ID}, "itemCounts": map[string]any{}}})
}

func TestThePageOfATypeNamesItAndItsCollection(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record := createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record)

	owner.Get(typePage("/spaces/vinyl", shelf, record)).
		AssertOK().
		AssertInertia("CollectionTypes/Show").
		AssertTitle(record.Plural+" · Omnia").
		AssertProp("collection", map[string]any{"id": shelf.ID, "name": "Shelf"}).
		AssertProp("type.plural", record.Plural).
		AssertProp("type.icon", "shapes")
}

func TestThePageOfATypeIsNotFoundOutsideItsCollectionAndItsSpace(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf := createCollection(t, vinyl, "Shelf", record)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	stamp := createType(t, stamps)
	album := createCollection(t, stamps, "Album", stamp)

	for _, page := range []string{
		typePage("/spaces/vinyl", shelf, poster),
		typePage("/spaces/vinyl", shelf, stamp),
		typePage("/spaces/vinyl", album, record),
		typePage("/spaces/vinyl", album, stamp),
		"/spaces/vinyl/collections/shelf/item-types/" + fmt.Sprint(record.ID),
		"/spaces/vinyl/collections/" + fmt.Sprint(shelf.ID) + "/item-types/record",
	} {
		owner.Get(page).AssertNotFound()
	}
}

func TestThePageOfATypeNeedsAccessToTheSpace(t *testing.T) {
	client := tests.New(t)
	_, vinyl := ownerOfVinyl(t, client)
	record := createType(t, vinyl)
	page := typePage("/spaces/vinyl", createCollection(t, vinyl, "Shelf", record), record)
	ownedSpace(t, client, "cameras", "sam@example.com")

	for name, visitor := range map[string]*laraveltest.Client{
		"guest":    client.NewBrowser(),
		"stranger": actingAs(t, client, "sam@example.com"),
	} {
		t.Run(name, func(t *testing.T) {
			visitor.Get(page).AssertRedirect("/spaces/vinyl/sign-in").AssertPropMissing("type")
		})
	}
}

func TestOwnersGoToThePageOfANewTypeInItsFirstCollection(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	second := createCollection(t, vinyl, "Attic")
	first := createCollection(t, vinyl, "Shelf")
	setOrder[models.Collection](t, vinyl, first.ID, second.ID)

	response := owner.From("/spaces/vinyl").PostJSON(vinylTypes, typeBody("Book", second, first))

	response.AssertRedirect(typePage("/spaces/vinyl", first, onlyType(t, vinyl))).
		AssertInertia("CollectionTypes/Show")
}

func TestTheMenuCountsTheItemsOfEachTypeInEachCollection(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	record, poster := createType(t, vinyl), createType(t, vinyl)
	shelf, attic := createCollection(t, vinyl, "Shelf", record, poster), createCollection(t, vinyl, "Attic", record)
	createItem(t, vinyl, shelf, record)
	createItem(t, vinyl, shelf, record)
	createItem(t, vinyl, attic, record)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "marie@example.com"))
	stamp := createType(t, stamps)
	createItem(t, stamps, createCollection(t, stamps, "Album", stamp), stamp)

	owner.Get("/spaces/vinyl").
		AssertProp("menu.collections.0.types.0.count", 2).
		AssertProp("menu.collections.0.types.1.count", 0).
		AssertProp("menu.collections.1.types.0.count", 1)
}
