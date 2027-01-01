package spaces

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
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
	wrongShortName = "Type the text exactly as shown."
)

type newSpace struct {
	Name      string             `json:"name"`
	ShortName string             `json:"short_name" transform:"lowercase"`
	Access    models.SpaceAccess `json:"access"`
	// Domain is ignored unless Access is models.DomainSpace.
	Domain   string          `json:"domain" transform:"lowercase"`
	Email    string          `json:"owner_email"`
	Language models.Language `json:"language"`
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
		rule.Field(&f.Language, models.LanguageRules()...),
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
	// ShortName confirms the deletion.
	ShortName string `json:"short_name"`
}

func (f *spaceDeletion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShortName, rule.Required.Message(wrongShortName)),
	)
}

type listedSpace struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	ShortName string             `json:"shortName"`
	Access    models.SpaceAccess `json:"access"`
	Address   string             `json:"address"`
	Owner     string             `json:"owner"`
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "Spaces")})

	spaces, err := model.Query[models.Space]().With("owner").OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]listedSpace, len(spaces))
	for i, space := range spaces {
		listed[i] = listedSpace{
			ID:        space.ID,
			Name:      space.Name,
			ShortName: space.TenantID,
			Access:    space.Access,
			Address:   space.Address(r),
			Owner:     space.Owner.Email,
		}
	}

	return inertia.Render("Spaces/Index", inertia.Props{
		"place":     places.Current(r),
		"spaces":    listed,
		"csrfToken": r.Session().Token(),
	})
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "New space")})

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
		Language:   form.Language,
	})
	// Another request may have taken them since the validation.
	if errors.Is(err, actions.ErrShortNameTaken) {
		return web.Invalid("short_name", lang.Get(r, shortNameTaken))
	}
	if errors.Is(err, actions.ErrDomainTaken) {
		return web.Invalid("domain", lang.Get(r, domainTaken))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(places.AdminSpacesPath)
}

// Destroy deletes the current space, for its owner only, or the one of the route in
// the admin.
func Destroy(r *web.Request) *web.Response {
	place, next := places.Current(r), "/"
	space := place.Space
	if space != nil && !place.OwnedBy(models.CurrentUser(r)) {
		return web.Abort(http.StatusForbidden)
	}
	if space == nil {
		next = places.AdminSpacesPath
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
	if form.ShortName != space.TenantID {
		return web.Invalid("short_name", lang.Get(r, wrongShortName))
	}

	if err := actions.DeleteSpace(r, *space); err != nil {
		return web.Fail(err)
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
	// Untranslated: the page that shows it can be in another language than this
	// request, so it translates it.
	inertia.Flash(r, "toast", "The space was deleted.")

	return web.Redirect(next)
}
