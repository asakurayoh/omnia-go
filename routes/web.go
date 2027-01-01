package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/components"
	"app/handlers/profiles"
	"app/handlers/sessions"
	"app/handlers/signincodes"
	"app/handlers/spaces"
	"app/handlers/welcome"
	"app/places"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	if cfg.App.Env == config.Local {
		route.Get("/_components", components.Show)
	}

	route.Prefix(places.Admin.Path).Middleware(places.MainDomain{}, places.Admin.Enter()).Group(admin)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func admin(route *routing.Router) {
	signIn(route)

	route.Middleware(places.RequireAccess{}).Group(func(route *routing.Router) {
		route.Get("/", spaces.Index)
		route.Get("/spaces/create", spaces.Create)
		route.Post("/spaces", spaces.Store)
		route.Get("/profile", profiles.Show)
	})
}

// signIn adds the pages that every place needs to sign people in and out.
func signIn(route *routing.Router) {
	route.Middleware(places.RedirectIfAccess{}).Group(func(route *routing.Router) {
		route.Get("/sign-in", signincodes.Create)
		route.Post("/sign-in", signincodes.Store)

		code := route.Middleware(signincodes.Require{})
		code.Get("/sign-in/code", sessions.Create)
		code.Post("/sign-in/code", sessions.Store)
	})
	route.Post("/sign-out", sessions.Destroy)
}
