package actions

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/mails"
	"app/models"
	"app/places"
)

const (
	// DDEV fixes this address, like the one of Mailpit's SMTP server.
	mailpitURL = "http://127.0.0.1:8025/api/v1"
	// More than the codes that an email can ask for while one of them works, with
	// room for the other emails that reach it meanwhile.
	mailpitMessages = 10
	mailpitTimeout  = 2 * time.Second
)

// A code has a line of its own in the text of its email.
var mailedSignInCode = regexp.MustCompile(
	`(?m)^\s*([` + models.SignInCodeLetters + models.SignInCodeDigits + `]{` + strconv.Itoa(models.SignInCodeLength) + `})\s*$`,
)

type mailpitSearch struct {
	Messages []struct {
		ID string           `json:"ID"`
		To []mailpitAddress `json:"To"`
	} `json:"messages"`
}

type mailpitAddress struct {
	Address string `json:"Address"`
}

type mailpitMessage struct {
	Text string `json:"Text"`
}

// SignInCodeFromMailpit returns the code of this normalized email for the place,
// read from the emails that Mailpit received. It returns "" when there is none
// that works, when the emails don't go to Mailpit or when Mailpit fails.
func SignInCodeFromMailpit(ctx context.Context, place places.Place, email string) (string, error) {
	// A quote would end the quoted address of the search.
	if config.From(ctx).Mail.Mailer != mails.Mailpit || strings.Contains(email, `"`) {
		return "", nil
	}

	request, cancel := context.WithTimeout(ctx, mailpitTimeout)
	defer cancel()

	found, err := httpclient.EnsureSuccessful().
		// Not by subject, which depends on the language when the email was sent.
		// SignInCodeWorks rejects whatever else the address received.
		QueryParam("query", `to:"`+email+`"`).
		QueryParam("limit", strconv.Itoa(mailpitMessages)).
		GetJSON[mailpitSearch](request, mailpitURL+"/search")
	if err != nil {
		return "", nil
	}

	// Mailpit lists the newest first.
	for _, summary := range found.Messages[:min(len(found.Messages), mailpitMessages)] {
		// The search also finds the addresses that contain this one.
		if !slices.ContainsFunc(summary.To, func(to mailpitAddress) bool {
			return strings.EqualFold(to.Address, email)
		}) {
			continue
		}

		message, err := httpclient.EnsureSuccessful().
			URLParameters("id", summary.ID).
			GetJSON[mailpitMessage](request, mailpitURL+"/message/{id}")
		if err != nil {
			return "", nil
		}

		match := mailedSignInCode.FindStringSubmatch(message.Text)
		if match == nil {
			continue
		}
		works, err := SignInCodeWorks(ctx, place, email, match[1])
		if err != nil {
			return "", err
		}
		if works {
			return match[1], nil
		}
	}

	return "", nil
}
