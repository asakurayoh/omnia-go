package mails

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
)

// SpaceCreated tells the owner of a new space where it is, without its name, which
// only the admin shows. Its link signs nobody in.
type SpaceCreated struct {
	Address string
	Owner   string
}

func (m SpaceCreated) Build(ctx context.Context) mail.Message {
	return newMessage(lang.Get(ctx, "Your space is ready"), "mails.space-created", m)
}
