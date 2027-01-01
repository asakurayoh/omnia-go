package mails

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
)

// SpaceCreated tells the owner of a new space where it is. Its link signs nobody in.
type SpaceCreated struct {
	Space   string
	Address string
	Owner   string
}

// Build leaves the name of the space out of the subject: a person types it, and
// it can be too long or hold characters that a header refuses.
func (m SpaceCreated) Build(ctx context.Context) mail.Message {
	return newMessage(lang.Get(ctx, "Your space is ready"), "mails.space-created", m)
}
