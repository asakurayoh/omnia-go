package spaces

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
	"app/services"
)

const (
	shortNameTaken = "This short name is already taken. Choose another one."
	domainTaken    = "Another space already has this domain."
	wrongName      = "Type the exact name of the space."
)

type newSpace struct {
	Name      string             `json:"name"`
	ShortName string             `json:"short_name" transform:"lowercase"`
	Access    models.SpaceAccess `json:"access"`
	// Domain is ignored unless Access is models.DomainSpace.
	Domain string `json:"domain" transform:"lowercase"`
	Email  string `json:"owner_email"`
}

func (f *newSpace) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("Enter a name."),
			rule.Max(255).Message("Use 255 characters or fewer."),
		),
		rule.Field(&f.ShortName,
			append(models.ShortNameRules(), rule.Unique("tenants", "id").Message(shortNameTaken))...,
		),
		rule.Field(&f.Access,
			rule.Required.Message("Choose an access."),
			rule.In(models.SpaceAccesses...).Message("Choose one of these accesses."),
		),
		rule.Field(&f.Domain, rule.When(f.Access == models.DomainSpace,
			append(models.DomainRules(),
				rule.Func(outsideTheMainDomain),
				rule.Unique("spaces", "domain").Message(domainTaken),
			)...,
		)),
		rule.Field(&f.Email, models.EmailRules()...).Label("email"),
	)
}

func outsideTheMainDomain(ctx context.Context, field validation.Field) error {
	hosts, domain := services.From(ctx).Hosts, field.String()
	if _, under := hosts.Subdomain(domain); under || hosts.IsMain(domain) {
		return field.Fail("This domain belongs to this site. Choose another one, or the Subdomain access.")
	}

	return nil
}

type spaceDeletion struct {
	// ID is the space that the page showed: a newer one can have its short name.
	ID int64 `json:"id"`
	// Name confirms the deletion.
	Name string `json:"name"`
}

func (f *spaceDeletion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message(wrongName)),
	)
}

type listedSpace struct {
	ID      int64              `json:"id"`
	Name    string             `json:"name"`
	Access  models.SpaceAccess `json:"access"`
	Address string             `json:"address"`
	// Path opens an internal space, on the current host, which isn't always the one of
	// Address. It is empty for the others, which open through a sign-in link.
	Path  string `json:"path"`
	Owner string `json:"owner"`
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Spaces"})

	spaces, err := model.Query[models.Space]().With("owner").OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]listedSpace, len(spaces))
	for i, space := range spaces {
		listed[i] = listedSpace{
			ID:      space.ID,
			Name:    space.Name,
			Access:  space.Access,
			Address: space.Address(r),
			Path:    space.Path(),
			Owner:   space.Owner.Email,
		}
	}

	return inertia.Render("Spaces/Index", inertia.Props{
		"place":     places.Current(r),
		"spaces":    listed,
		"csrfToken": r.Session().Token(),
	})
}

// Show is the home page of the current space.
func Show(r *web.Request) *web.Response {
	place, user := places.Current(r), models.CurrentUser(r)
	head.Merge(r, head.Head{Title: place.Name})

	return inertia.Render("Spaces/Show", inertia.Props{
		"place":   place,
		"address": place.Space.Address(r),
		"email":   user.Email,
		"role":    place.RoleOf(user),
	})
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "New space"})

	// The page replaces {name} with what is typed: the domain, or else the short name.
	name, addresses := "{name}", map[models.SpaceAccess]string{}
	for _, access := range models.SpaceAccesses {
		addresses[access] = models.Space{TenantID: name, Domain: &name, Access: access}.Address(r)
	}

	return inertia.Render("Spaces/Create", inertia.Props{"place": places.Current(r), "addresses": addresses})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newSpace]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CreateSpace(r, actions.NewSpace{
		Name:       form.Name,
		ShortName:  form.ShortName,
		Access:     form.Access,
		Domain:     form.Domain,
		OwnerEmail: models.NormalizeEmail(form.Email),
	})
	// Another request may have taken them since the validation.
	if errors.Is(err, actions.ErrShortNameTaken) {
		return web.Invalid("short_name", shortNameTaken)
	}
	if errors.Is(err, actions.ErrDomainTaken) {
		return web.Invalid("domain", domainTaken)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(places.Current(r).Path)
}

// Edit is the settings page of the current space.
func Edit(r *web.Request) *web.Response {
	place := places.Current(r)
	head.Merge(r, head.Head{Title: "Settings"})

	return inertia.Render("Spaces/Edit", inertia.Props{"place": place, "id": place.Space.ID})
}

// Destroy deletes the current space or, in the admin, the one of the route.
func Destroy(r *web.Request) *web.Response {
	place, user := places.Current(r), models.CurrentUser(r)
	space := place.Space
	if space == nil {
		found, err := model.FromRoute[models.Space](r)
		if err != nil {
			return web.Fail(err)
		}
		space = &found
	}

	form, err := r.Validate[spaceDeletion]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ID != space.ID {
		return web.Abort(http.StatusNotFound)
	}
	if form.Name != space.Name {
		return web.Invalid("name", wrongName)
	}

	if err := actions.DeleteSpace(r, *space); err != nil {
		return web.Fail(err)
	}

	next := "/"
	if place.Space == nil || user.SuperAdmin {
		next = places.Admin.Path
	}

	// The host of the space went with it, and its session can't reach the main domain.
	if places.SpaceOfHost(r) != nil {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return inertia.Location(config.From(r).App.URL + next)
	}

	// The back button must not show the pages of the space again.
	inertia.ClearHistory(r)
	inertia.Flash(r, "toast", "The space was deleted.")

	return web.Redirect(next)
}
