package models

import "time"

// AdminSignIn is a sign-in to the admin. Its row exists until the super admin signs
// out of it: the spaces opened from there close without it.
type AdminSignIn struct {
	ID        int64
	UserID    int64
	CreatedAt time.Time
}
