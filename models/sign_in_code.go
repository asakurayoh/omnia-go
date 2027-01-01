package models

import "time"

const (
	// The characters that look like another one, such as 0 and O, are left out.
	SignInCodeLetters = "ACDEFHJKMNPQRTVWXY"
	SignInCodeDigits  = "34679"

	SignInCodeLength   = 6
	SignInCodeLifetime = 10 * time.Minute
	SignInCodeTries    = 5
)

// SignInCodeMinutes is the lifetime of a code, as people read it.
func SignInCodeMinutes() int {
	return int(SignInCodeLifetime.Minutes())
}

// SignInCode is the latest code requested for an email in a place. A row exists
// for every email requested, with or without an account: checking a code then
// takes the same time for all of them, and doesn't reveal who has access.
type SignInCode struct {
	ID    int64
	Email string
	Place string
	// Fingerprint is a keyed hash: the code itself is never stored.
	Fingerprint string
	FailedTries int
	ExpiresAt   time.Time
}
