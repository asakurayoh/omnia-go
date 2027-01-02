package routes

import (
	"net/http"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/collections"
	"app/handlers/collectiontypes"
	"app/handlers/components"
	"app/handlers/devtoolslanguages"
	"app/handlers/homes"
	"app/handlers/itemimages"
	"app/handlers/items"
	"app/handlers/itemtypes"
	"app/handlers/mailpitcodes"
	"app/handlers/orders"
	"app/handlers/profiles"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/setups"
	"app/handlers/signincodelinks"
	"app/handlers/signincodes"
	"app/handlers/signinlinks"
	"app/handlers/spaces"
	"app/handlers/welcome"
	"app/models"
	"app/places"
)

func Web(route *routing.Router, cfg *config.Config) {
	home := web.Handler(homes.Show).Through(places.EnterSpaceOfHost{}, places.RequireAccess{})
	route.Get("/", places.ByHost(welcome.Show, home))

	route.Middleware(places.MainDomain{}).Group(func(route *routing.Router) {
		if cfg.App.Env == config.Local {
			route.Get("/_components", components.Show)
		}

		route.Prefix(places.Admin.Path).Middleware(places.Admin.Enter()).Group(func(route *routing.Router) { admin(route, cfg) })
		route.Prefix(models.InternalSpacesPath+"{tenant}").
			Where("tenant", routing.Matches(models.ShortNamePattern)).
			Middleware(tenancy.ByPath(), places.EnterInternalSpace{}).
			Group(func(route *routing.Router) {
				route.Get("/", homes.Show).Middleware(places.RequireAccess{})
				space(route, cfg)
			})
	})

	route.Middleware(places.EnterSpaceOfHost{}).Group(func(route *routing.Router) { space(route, cfg) })

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func admin(route *routing.Router, cfg *config.Config) {
	signIn(route, cfg)

	route.Get("/", homes.Show).Middleware(places.RequireAccess{})
	signedIn(route, func(route *routing.Router) {
		route.Get("/spaces", spaces.Index)
		route.Get("/spaces/create", spaces.Create)
		route.Post("/spaces", spaces.Store)
		route.Delete("/spaces/{space}", spaces.Destroy)
		route.Post("/spaces/{space}/sign-in-links", signinlinks.Store).Name(signinlinks.StoreRoute)
	})
}

// space adds the pages of a space other than its home page, whose route at the root
// of a host is shared with the welcome page.
func space(route *routing.Router, cfg *config.Config) {
	signIn(route, cfg)
	route.Get("/sign-in/link", signinlinks.Show)

	signedIn(route, func(route *routing.Router) {
		route.Delete("/", spaces.Destroy)
		route.Get("/collections", collections.Index)
		route.Post("/collections", collections.Store)
		route.Get("/collections/{collection}", collections.Show)
		route.Put("/collections/{collection}", collections.Update)
		route.Delete("/collections/{collection}", collections.Destroy)
		route.Get("/collections/{collection}/item-types/{item_type}", collectiontypes.Show)
		route.Post("/collections/{collection}/item-types/{item_type}/items", items.Store)
		route.Get("/collections/{collection}/item-types/{item_type}/items/{item}", items.Show)
		route.Put("/collections/{collection}/item-types/{item_type}/items/{item}", items.Update)
		route.Delete("/collections/{collection}/item-types/{item_type}/items/{item}", items.Destroy)
		route.Get("/collections/{collection}/item-types/{item_type}/items/{item}/images/{image}", itemimages.Show)
		route.Put("/collection-order", orders.Update[models.Collection](places.Place.CollectionsPath))
		route.Get("/item-types", itemtypes.Index)
		route.Post("/item-types", itemtypes.Store)
		route.Put("/item-types/{item_type}", itemtypes.Update)
		route.Delete("/item-types/{item_type}", itemtypes.Destroy)
		route.Put("/item-type-order", orders.Update[models.ItemType](places.Place.ItemTypesPath))
	})
}

// signedIn adds the pages behind sign-in that every place has, other than its home
// page, and its own ones. All of them wait for the answers of the first sign-in.
func signedIn(route *routing.Router, own func(route *routing.Router)) {
	route.Post("/setup", setups.Store).Middleware(places.RequireAccess{})

	route.Middleware(places.RequireAccess{}, places.RequireSetup{}).Group(func(route *routing.Router) {
		route.Get("/profile", profiles.Show)
		route.Put("/profile", profiles.Update)
		route.Get("/settings", settings.Edit)
		route.Put("/settings", settings.Update)
		own(route)
	})
}

// signIn adds the pages that every place needs to sign people in and out, and what
// the devtools need there.
func signIn(route *routing.Router, cfg *config.Config) {
	route.Middleware(places.RedirectIfAccess{}).Group(func(route *routing.Router) {
		route.Get("/sign-in", signincodes.Create)
		route.Post("/sign-in", signincodes.Store)
		route.Get("/sign-in/code/link", signincodelinks.Show)

		code := route.Middleware(signincodes.Require{})
		code.Get("/sign-in/code", sessions.Create)
		code.Post("/sign-in/code", sessions.Store)
		if cfg.App.Env == config.Local {
			code.Get("/sign-in/code/mailpit", mailpitcodes.Show)
		}
	})
	route.Post("/sign-out", sessions.Destroy)
	if cfg.App.Env == config.Local {
		route.Put("/devtools/language", devtoolslanguages.Update)
	}
}
