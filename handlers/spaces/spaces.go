package spaces

import (
	"errors"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
)

const shortNameTaken = "This short name is already taken. Choose another one."

type newSpace struct {
	Name      string `json:"name"`
	ShortName string `json:"short_name" transform:"lowercase"`
	Email     string `json:"owner_email"`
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
		rule.Field(&f.Email, models.EmailRules()...).Label("email"),
	)
}

type listedSpace struct {
	Name    string             `json:"name"`
	Access  models.SpaceAccess `json:"access"`
	Address string             `json:"address"`
	// Path leads to the space on the current host, which isn't always the one of Address.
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
			Name:    space.Name,
			Access:  space.Access,
			Address: space.Address(r),
			Path:    space.Path(),
			Owner:   space.Owner.Email,
		}
	}

	return inertia.Render("Spaces/Index", inertia.Props{"place": places.Current(r), "spaces": listed})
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

	return inertia.Render("Spaces/Create", inertia.Props{
		"place": places.Current(r),
		// The address of a space, without its short name.
		"addressPrefix": models.Space{}.Address(r),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newSpace]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CreateSpace(r, form.Name, form.ShortName, models.NormalizeEmail(form.Email))
	// Another request may have taken the short name since the validation.
	if errors.Is(err, actions.ErrShortNameTaken) {
		return web.Invalid("short_name", shortNameTaken)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(places.Current(r).Path)
}
