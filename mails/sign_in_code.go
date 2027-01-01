package mails

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"

	"app/models"
)

type SignInCode struct {
	Code string
	// Link leads to the page where the code is typed.
	Link string
}

func (m SignInCode) Build(ctx context.Context) mail.Message {
	return newMessage(lang.Get(ctx, "Your sign-in code"), "mails.sign-in-code", m)
}

func (SignInCode) Minutes() int {
	return models.SignInCodeMinutes()
}
