package places

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/web"

	"app/services"
)

// MainDomain answers 404 on every host other than the application's own.
type MainDomain struct{}

func (MainDomain) Handle(r *web.Request, next web.Next) *web.Response {
	isHost := func(host string) bool { return strings.EqualFold(host, r.Hostname()) }
	if !slices.ContainsFunc(services.From(r).MainHosts, isHost) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
