package mails

import (
	_ "embed"

	"go.laravel.com/mail"
)

// The logo of art/omnia-light.svg, three times the size that the emails show, as
// many of their readers don't display SVG. Its white background keeps it legible
// in those that darken the emails.
//
//go:embed logo.png
var logo []byte

// newMessage returns a message whose view renders mails.base, which shows the logo.
func newMessage(subject, view string, data any) mail.Message {
	return mail.Message{
		Subject: subject,
		View:    view,
		Data:    data,
		Inline:  map[string]mail.Attachment{"logo": mail.AttachData(logo, "omnia.png")},
	}
}
