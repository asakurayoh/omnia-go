package places

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// adminSignIn is the key of the ID of a models.AdminSignIn: in the session of the
// admin, its own; in that of a space, the one that the space was opened from.
const adminSignIn = "admin-sign-in"

// BindSession attaches the session to the account that just signed in to the current
// place, and no longer to what an earlier account left there.
func BindSession(r *web.Request, user *models.User) error {
	if Current(r).ID != Admin.ID {
		r.Session().Forget(adminSignIn)

		return nil
	}
	if err := EndAdminSignIn(r); err != nil {
		return err
	}

	return beginAdminSignIn(r, user)
}

// AdminSignInID returns the ID of the sign-in of the super admin to the admin, whose
// session it is.
func AdminSignInID(r *web.Request, admin *models.User) (int64, error) {
	// A session from before these rows has none yet.
	if !r.Session().Has(adminSignIn) {
		if err := beginAdminSignIn(r, admin); err != nil {
			return 0, err
		}
	}

	return r.Session().ValueOr[int64](adminSignIn, 0), nil
}

func beginAdminSignIn(r *web.Request, admin *models.User) error {
	signIn := models.AdminSignIn{UserID: admin.ID}
	if err := model.Create(r, &signIn); err != nil {
		return err
	}
	r.Session().Put(adminSignIn, signIn.ID)

	return nil
}

// EndAdminSignIn closes every space opened from the session of the admin.
func EndAdminSignIn(r *web.Request) error {
	id, ok := r.Session().Pull[int64](adminSignIn)
	if !ok {
		return nil
	}
	_, err := model.Query[models.AdminSignIn]().WhereEq("id", id).Delete(r)

	return err
}

// Open gives the super admin access to the current space until the session ends, or
// their sign-in to the admin with this ID. Their role isn't enough: a space opens
// from the admin, one at a time.
func Open(r *web.Request, signInID int64) {
	r.Session().Put(adminSignIn, signInID)
	r.Session().Put(Current(r).SessionKey(openedFrom), signInID)
}

// OpenedFromAdmin reports whether the signed-in account entered the current space
// through Open, rather than with a code.
func OpenedFromAdmin(r *web.Request) bool {
	signInID, ok := r.Session().Value[int64](adminSignIn)

	return ok && r.Session().ValueOr[int64](Current(r).SessionKey(openedFrom), 0) == signInID
}

// closeWithAdmin signs out of the current space when the super admin signed out of
// the admin that they opened it from, and reports whether it did.
func closeWithAdmin(r *web.Request) (bool, error) {
	signInID, ok := r.Session().Value[int64](adminSignIn)
	if !ok || Current(r).Space == nil {
		return false, nil
	}
	signedIn, err := model.Query[models.AdminSignIn]().WhereEq("id", signInID).Exists(r)
	if err != nil || signedIn {
		return false, err
	}

	return true, auth.Logout(r)
}

// RedirectToAdmin leads from a space to the admin. It loads the whole page, as the
// admin has another session and can have another host.
func RedirectToAdmin(r *web.Request) *web.Response {
	if SpaceOfHost(r) != nil {
		return inertia.Location(Admin.Address(r))
	}

	// An internal space stays on the current host, which isn't always the one of APP_URL.
	return inertia.Location(Admin.HomePath())
}
