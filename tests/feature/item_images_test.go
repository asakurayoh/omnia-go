package feature_test

import (
	"context"
	"fmt"
	"image"
	"net/url"
	"strings"
	"testing"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

// assertFiles checks how many files the disk of the space has.
func assertFiles(t *testing.T, ctx context.Context, want int) {
	t.Helper()
	disk, err := tenancy.Storage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for file, err := range disk.AllFiles(ctx, "") {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	if len(files) != want {
		t.Errorf("the disk has the files %v, want %d", files, want)
	}
}

func picture(width, height int) webtest.File {
	return webtest.FakeImage("image", "../cover.PNG", width, height)
}

// change is what the dialog sends to change an item, with a file or not.
func change(version int, title string, more ...string) url.Values {
	fields := url.Values{"_method": {"PUT"}, "version": {fmt.Sprint(version)}, "values[title]": {title}}
	for _, name := range more {
		fields.Set(name, "1")
	}

	return fields
}

func onlyItem(t *testing.T, ctx context.Context) models.Item {
	t.Helper()
	items, err := tenancy.Query[models.Item](ctx).Get(ctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("the items are %v, %v", items, err)
	}

	return items[0]
}

func TestAnItemHasAnImageAndItsSmallCopy(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	_, _, list := bookShelf(t, vinyl, owner)

	owner.From(list).Upload(list+"/items", url.Values{
		"values[title]": {"Dune"}, "values[volume]": {"1,5"}, "values[read]": {""},
	}, picture(1000, 500)).AssertRedirect(list).AssertValid()

	item := onlyItem(t, vinyl)
	assertItems(t, vinyl, models.ItemValues{"title": "Dune", "volume": "1.5"})
	assertFiles(t, vinyl, 2)
	original, small := itemPage(item)+"/images/"+*item.Image, itemPage(item)+"/images/"+*item.Thumbnail
	owner.Get(list).AssertProp("items.data.0.thumbnail", small)
	owner.Get(itemPage(item)).AssertProp("item.image", original).AssertProp("item.thumbnail", small)
	for address, want := range map[string]image.Point{original: image.Pt(1000, 500), small: image.Pt(800, 400)} {
		response := owner.Get(address).
			AssertOK().
			AssertHeader("Cache-Control", "private, no-cache").
			AssertHeader("X-Content-Type-Options", "nosniff")
		size, _, err := image.DecodeConfig(strings.NewReader(response.Body))
		if err != nil || image.Pt(size.Width, size.Height) != want {
			t.Errorf("%s is %v, %v, want %v", address, size, err, want)
		}
	}
}

func TestImagesAreOnlyServedToThePeopleWithAccess(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	_, _, list := bookShelf(t, vinyl, owner)
	stamps := inSpace(t, client, ownedSpace(t, client, "stamps", "paul@example.com"))
	paul := actingAs(t, client, "paul@example.com")
	stamp := createType(t, stamps)
	penny := createItem(t, stamps, createCollection(t, stamps, "Album", stamp), stamp)
	owner.From(list).Upload(list+"/items", url.Values{"values[title]": {"Dune"}}, picture(10, 10)).AssertValid()
	item := onlyItem(t, vinyl)
	address := itemPage(item) + "/images/" + *item.Image

	for name, browser := range map[string]*laraveltest.Client{"a guest": client.NewBrowser(), "another owner": paul} {
		t.Log(name)
		browser.Get(address).AssertRedirect("/spaces/vinyl/sign-in")
	}
	// Nor through an item of their own space.
	paul.Get(fmt.Sprintf("/spaces/stamps/collections/%d/item-types/%d/items/%d/images/%s",
		penny.CollectionID, penny.ItemTypeID, penny.ID, *item.Image)).AssertNotFound()
	for _, name := range []string{"cover.png", "..%2F..%2F.env", "%2E%2E"} {
		owner.Get(itemPage(item) + "/images/" + name).AssertNotFound()
	}
}

func TestReplacingAndRemovingAnImageDeletesItsFiles(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	_, _, list := bookShelf(t, vinyl, owner)
	owner.From(list).Upload(list+"/items", url.Values{"values[title]": {"Dune"}}, picture(10, 10)).AssertValid()
	first := onlyItem(t, vinyl)
	page := itemPage(first)

	owner.From(page).Upload(page, change(1, "Dune")).AssertValid()
	if kept := onlyItem(t, vinyl); *kept.Image != *first.Image {
		t.Error("a change without an image replaced it")
	}

	// A new image wins over the request to remove the old one.
	owner.From(page).Upload(page, change(2, "Dune", "remove_image"), picture(20, 20)).AssertValid()
	second := onlyItem(t, vinyl)
	if *second.Image == *first.Image {
		t.Error("the image wasn't replaced")
	}
	assertFiles(t, vinyl, 2)
	owner.Get(page + "/images/" + *first.Image).AssertNotFound()
	owner.Get(page + "/images/" + *second.Image).AssertOK()

	owner.From(page).Upload(page, change(3, "Dune", "remove_image")).AssertValid()
	owner.Get(page).AssertProp("item.image", "").AssertProp("item.thumbnail", "")
	assertFiles(t, vinyl, 0)
}

func TestARefusedItemLeavesNoFileAndKeepsItsImage(t *testing.T) {
	client := tests.New(t)
	owner, vinyl := ownerOfVinyl(t, client)
	_, _, list := bookShelf(t, vinyl, owner)
	owner.From(list).Upload(list+"/items", url.Values{"values[title]": {"Dune"}}, picture(10, 10)).AssertValid()
	item := onlyItem(t, vinyl)
	page := itemPage(item)
	damaged := picture(10, 10)
	damaged.Content = damaged.Content[:len(damaged.Content)/2]

	for name, refused := range map[string]struct {
		fields       url.Values
		file         webtest.File
		field, error string
	}{
		"no title":    {change(1, ""), picture(10, 10), "values.title", "Ce champ est obligatoire."},
		"old version": {change(7, "Dune"), picture(10, 10), "version", "Cet élément a été modifié ailleurs"},
		"not an image": {
			change(1, "Dune"), webtest.FakeFile("image", "cover.png", 5), "image",
			"Choisissez une image JPEG, PNG, GIF, BMP ou WebP.",
		},
		"too large": {
			change(1, "Dune"), webtest.FakeFile("image", "cover.png", 10<<10+1), "image",
			"Choisissez une image",
		},
		"damaged": {
			change(1, "Dune"), damaged, "image", "Cette image est endommagée, trop grande, ou en WebP animé. Choisissez-en une autre.",
		},
	} {
		t.Log(name)
		owner.From(page).Upload(page, refused.fields, refused.file).AssertInvalidMessage(refused.field, refused.error)
	}

	if kept := onlyItem(t, vinyl); *kept.Image != *item.Image || kept.Version != 1 {
		t.Errorf("the item is now %+v", kept)
	}
	assertFiles(t, vinyl, 2)
}

func TestTheImagesGoWithTheirItem(t *testing.T) {
	for name, remove := range map[string]func(owner *laraveltest.Client, space models.Space, item models.Item){
		"the item": func(owner *laraveltest.Client, _ models.Space, item models.Item) {
			owner.Delete(itemPage(item))
		},
		"the collection": func(owner *laraveltest.Client, _ models.Space, item models.Item) {
			owner.From(vinylCollections).Delete(fmt.Sprintf("%s/%d", vinylCollections, item.CollectionID))
		},
		"the space": func(owner *laraveltest.Client, space models.Space, _ models.Item) {
			deleteFromSettings(owner, space, "vinyl").AssertValid()
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			space := ownedSpace(t, client, "vinyl", "marie@example.com")
			owner, vinyl := actingAs(t, client, "marie@example.com"), inSpace(t, client, space)
			_, _, list := bookShelf(t, vinyl, owner)
			owner.From(list).Upload(list+"/items", url.Values{"values[title]": {"Dune"}}, picture(10, 10)).AssertValid()
			assertFiles(t, vinyl, 2)

			remove(owner, space, onlyItem(t, vinyl))

			client.AssertDatabaseCount("items", 0)
			assertFiles(t, vinyl, 0)
		})
	}
}

// Browsers send the line breaks of a form with a file as "\r\n".
func TestTheLineBreaksOfAFormWithAFileStayTheSame(t *testing.T) {
	client := tests.New(t)
	_, vinyl := ownerOfVinyl(t, client)
	note := createType(t, vinyl, func(i *models.ItemType) { i.Definition.V.Fields[0].Kind = models.LongTextField })
	shelf := createCollection(t, vinyl, "Shelf", note)

	err := actions.CreateItem(vinyl, shelf.ID, note.ID, actions.ItemDetails{Typed: map[string]string{"title": "One\r\n\r\nTwo"}})
	if err != nil {
		t.Fatal(err)
	}

	assertItems(t, vinyl, models.ItemValues{"title": "One\n\nTwo"})
}
