package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

type SignInCode struct {
	Code  string
	Place string
}

func (m SignInCode) Build(context.Context) mail.Message {
	return mail.Message{
		Subject: "Your sign-in code",
		View:    "mails.sign-in-code",
		Data:    m,
	}
}

func (SignInCode) Minutes() int {
	return models.SignInCodeMinutes()
}
