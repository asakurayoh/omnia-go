// Package itemimages serves the images of the items of a space.
package itemimages

import (
	"net/http"
	"slices"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/web"

	"app/handlers/items"
	"app/models"
)

// Show serves the image of an item, or its small copy, to the people who have access
// to the space.
func Show(r *web.Request) *web.Response {
	item, _, _, err := items.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	name := r.PathValue("image")
	if !slices.Contains(item.ImageNames(), name) {
		return web.Abort(http.StatusNotFound)
	}
	disk, err := tenancy.Storage(r)
	if err != nil {
		return web.Fail(err)
	}

	// The browser keeps its copy, but asks each time whether the person still has access.
	return web.DiskFile(disk, models.ImagePath(name)).
		WithHeader("Content-Type", models.ImageContentType(name)).
		WithHeader("Cache-Control", "private, no-cache")
}
