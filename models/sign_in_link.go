package models

import "time"

const SignInLinkLifetime = 10 * time.Second

// SignInLink is a link that signs a super admin in to a space. Its row exists until
// the link is used: a link without a row is refused.
type SignInLink struct {
	ID            int64
	SpaceID       int64
	UserID        int64
	AdminSignInID int64
	ExpiresAt     time.Time
}
