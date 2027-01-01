package places

import (
	"context"
	"net/http"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type hostSpaceKey struct{}

// KnownHost answers 404 on every host other than the main domain's and those of
// the spaces that have their own. It replaces the framework's TrustHosts, whose
// list is fixed: a forged host reaches no page, and no address is built from it.
type KnownHost struct{}

func (KnownHost) Handle(r *web.Request, next web.Next) *web.Response {
	hosts, host := services.From(r).Hosts, services.NormalizeHost(r.Hostname())
	if hosts.IsMain(host) {
		return next(r)
	}

	query := model.Query[models.Space]()
	if shortName, ok := hosts.Subdomain(host); ok {
		query = query.WhereEq("access", models.SubdomainSpace).WhereEq("tenant_id", shortName)
	} else {
		query = query.WhereEq("access", models.DomainSpace).WhereEq("domain", host)
	}
	space, err := query.First(r)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(context.WithValue(r.Context(), hostSpaceKey{}, &space)))
}

// SpaceOfHost returns the space that has the host of the request to itself, or
// nil on the main domain.
func SpaceOfHost(ctx context.Context) *models.Space {
	space, _ := ctx.Value(hostSpaceKey{}).(*models.Space)

	return space
}

// MainDomain answers 404 on the hosts of the spaces.
type MainDomain struct{}

func (MainDomain) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Hosts.IsMain(services.NormalizeHost(r.Hostname())) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// EnterSpaceOfHost enters the space that has the host to itself, or answers 404
// on the main domain.
type EnterSpaceOfHost struct{}

func (EnterSpaceOfHost) Handle(r *web.Request, next web.Next) *web.Response {
	space := SpaceOfHost(r)
	if space == nil {
		return web.Abort(http.StatusNotFound)
	}

	tenant, err := tenancy.Find(r, space.TenantID)
	if err != nil {
		return web.Fail(err)
	}
	ctx, err := tenancy.Initialize(r, tenant)
	if err != nil {
		return web.Fail(err)
	}

	return OfSpace(space).Enter().Handle(r.WithContext(ctx), next)
}

// ByHost answers with the first handler on the main domain, and with the second
// on the host of a space.
func ByHost(main, space web.Handler) web.Handler {
	return func(r *web.Request) *web.Response {
		if SpaceOfHost(r) != nil {
			return space(r)
		}

		return main(r)
	}
}

const sessionSpace = "space"

// SeparateSessions ends a session that reaches another host than its own: the
// main domain, or one space. Browsers never send one, but whoever takes over the
// domain of a space receives the cookies of its visitors, and could replay them
// on the main domain. Put it after StartSession and before auth.Session.
type SeparateSessions struct{}

func (SeparateSessions) Handle(r *web.Request, next web.Next) *web.Response {
	var own string
	if space := SpaceOfHost(r); space != nil {
		own = OfSpace(space).ID
	}

	session := r.Session()
	if session.ValueOr(sessionSpace, "") != own {
		session.Invalidate()
	}

	res := next(r)
	// Signing out empties the session, which goes on for the next visitor.
	if own != "" {
		session.Put(sessionSpace, own)
	}

	return res
}
