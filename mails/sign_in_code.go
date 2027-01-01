package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

// SignInCodeSubject is how the devtools find these emails in Mailpit.
const SignInCodeSubject = "Your sign-in code"

type SignInCode struct {
	Code  string
	Place string
}

func (m SignInCode) Build(context.Context) mail.Message {
	return newMessage(SignInCodeSubject, "mails.sign-in-code", m)
}

func (SignInCode) Minutes() int {
	return models.SignInCodeMinutes()
}
