// Package places describes the parts of the application that people sign in to,
// and guards their routes.
package places

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Place is a part of the application with its own sign-in page.
type Place struct {
	// ID identifies the place in the session, in jobs and in the database. It is
	// never reused: a later place can't inherit the codes or the session of this one.
	ID string `json:"-"`
	// Name appears on the sign-in page and the home page. It is empty for a space,
	// whose name is internal: only the admin shows it.
	Name string `json:"name,omitempty"`
	// Path is the prefix of the addresses of its pages. It is empty for a space that
	// has a host to itself.
	Path string `json:"path"`
	// IsSpace tells the pages to offer what only a space has, such as its settings.
	IsSpace bool `json:"isSpace,omitzero"`

	// RoleOf returns the role that opens the place to the user, or models.NoRole.
	RoleOf func(user *models.User) models.Role `json:"-"`
	// Space is the space that the place is, or nil for the admin.
	Space *models.Space `json:"-"`
}

const spaceIDPrefix = "space:"

var Admin = Place{
	ID: "admin",
	// The same in every language.
	Name:   "Atrium",
	Path:   "/admin",
	RoleOf: (*models.User).AdminRole,
}

// AdminSpacesPath is the address of the list of spaces.
var AdminSpacesPath = Admin.Path + "/spaces"

// OfSpace returns the place that the space is.
func OfSpace(space *models.Space) Place {
	return Place{
		ID:      spaceIDPrefix + strconv.FormatInt(space.ID, 10),
		Path:    space.Path(),
		IsSpace: true,
		RoleOf:  space.RoleOf,
		Space:   space,
	}
}

// Find returns the place with this ID. When its space no longer exists, the
// error is a db.NotFoundError.
func Find(ctx context.Context, id string) (Place, error) {
	if id == Admin.ID {
		return Admin, nil
	}

	number, isSpace := strings.CutPrefix(id, spaceIDPrefix)
	spaceID, err := strconv.ParseInt(number, 10, 64)
	if !isSpace || err != nil {
		return Place{}, fmt.Errorf("places: %q can't be the ID of a place", id)
	}

	space, err := model.Find[models.Space](ctx, spaceID)
	if err != nil {
		return Place{}, err
	}

	return OfSpace(&space), nil
}

// Allows reports whether the user has access to the place.
func (p Place) Allows(user *models.User) bool {
	return p.RoleOf(user) != models.NoRole
}

// OwnedBy reports whether the place is a space of the user.
func (p Place) OwnedBy(user *models.User) bool {
	return p.RoleOf(user) == models.OwnerRole
}

// AllowsCode reports whether the user can sign in to the place with an emailed
// code. In a space, only its owner can: the other super admins open it from the admin.
func (p Place) AllowsCode(user *models.User) bool {
	if p.Space != nil {
		return p.OwnedBy(user)
	}

	return p.Allows(user)
}

// Address is the full address of the home page, with the scheme and the port of APP_URL.
func (p Place) Address(ctx context.Context) string {
	if p.Space != nil {
		return p.Space.Address(ctx)
	}

	return config.From(ctx).App.URL + p.Path
}

// Root is the address of the host of the place, which SignInPath and the other paths follow.
func (p Place) Root(ctx context.Context) string {
	return strings.TrimSuffix(p.Address(ctx), p.Path)
}

// HomePath is the address of the home page.
func (p Place) HomePath() string {
	return cmp.Or(p.Path, "/")
}

func (p Place) SignInPath() string {
	return p.Path + "/sign-in"
}

func (p Place) SignInCodePath() string {
	return p.SignInPath() + "/code"
}

// SignInCodeLinkPath is the address where the link in the email of a code leads.
func (p Place) SignInCodeLinkPath() string {
	return p.SignInCodePath() + "/link"
}

// SignInLinkPath is the address where a sign-in link leads. It exists only for a space.
func (p Place) SignInLinkPath() string {
	return p.SignInPath() + "/link"
}

// CollectionsPath is the address of the list of collections. It exists only for a space.
func (p Place) CollectionsPath() string {
	return p.Path + "/collections"
}

// ItemTypesPath is the address of the list of types of item. It exists only for a space.
func (p Place) ItemTypesPath() string {
	return p.Path + "/item-types"
}

// CollectionPath is the address of the page of a collection. It exists only for a space.
func (p Place) CollectionPath(collectionID int64) string {
	return fmt.Sprintf("%s/%d", p.CollectionsPath(), collectionID)
}

// CollectionTypePath is the address of the page of a type in a collection. It
// exists only for a space.
func (p Place) CollectionTypePath(collectionID, itemTypeID int64) string {
	return fmt.Sprintf("%s/item-types/%d", p.CollectionPath(collectionID), itemTypeID)
}

// ItemPath is the page of an item, under the one of its type in its collection.
func (p Place) ItemPath(item models.Item) string {
	return fmt.Sprintf("%s/items/%d", p.CollectionTypePath(item.CollectionID, item.ItemTypeID), item.ID)
}

// ItemImagePath is the address of an image of the item, whose name is one of its
// files. It is empty without a name.
func (p Place) ItemImagePath(item models.Item, name *string) string {
	if name == nil {
		return ""
	}

	return p.ItemPath(item) + "/images/" + *name
}

// SessionKey returns the key of a value that the session keeps for this place only.
func (p Place) SessionKey(name string) string {
	return "place:" + p.ID + ":" + name
}

type contextKey struct{}

// Enter is a middleware that makes the place available through Current.
func (p Place) Enter() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, p)))
	})
}

// EnterInternalSpace is a middleware that enters the space of the current tenant,
// or answers 404 when the space isn't internal. Put it after tenancy.ByPath,
// which finds a tenant whatever the access of its space.
type EnterInternalSpace struct{}

func (EnterInternalSpace) Handle(r *web.Request, next web.Next) *web.Response {
	space, err := internalSpace(r, tenancy.Current(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return OfSpace(&space).Enter().Handle(r, next)
}

// internalSpace returns the internal space with this short name, or a db.NotFoundError.
func internalSpace(ctx context.Context, shortName string) (models.Space, error) {
	return model.Query[models.Space]().
		WhereEq("tenant_id", shortName).
		WhereEq("access", models.InternalSpace).
		First(ctx)
}

// Current returns the place of the request. It panics on a route outside of any place.
func Current(ctx context.Context) Place {
	return ctx.Value(contextKey{}).(Place)
}
