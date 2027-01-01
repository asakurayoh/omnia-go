package actions

import (
	"context"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/places"
)

// ErrSignInCodeRefused says nothing of the reason: a wrong, expired or blocked
// code, or an email that can't use one there.
var ErrSignInCodeRefused = errors.New("the sign-in code is refused")

// SendSignInCode replaces the code of this normalized email for the place, and
// sends the new one if the account of the email can use it.
func SendSignInCode(ctx context.Context, place places.Place, email string) error {
	code, err := newSignInCode()
	if err != nil {
		return err
	}
	expiresAt := date.Now(ctx).Add(models.SignInCodeLifetime)
	if err := storeSignInCode(ctx, place, email, code, expiresAt); err != nil {
		return err
	}

	user, err := userWithCode(ctx, place, email)
	if err != nil || user == nil {
		return err
	}

	link, err := createSignInCodeLink(ctx, place, email, expiresAt)
	if err != nil {
		return err
	}

	return mail.To(mail.Addr(user.Email)).Send(ctx, mails.SignInCode{Code: code, Link: link})
}

// RedeemSignInCode uses up the code of this normalized email for the place, and
// returns its account, or ErrSignInCodeRefused.
func RedeemSignInCode(ctx context.Context, place places.Place, email, code string) (*models.User, error) {
	accepted, err := db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		return useSignInCode(ctx, place, email, code)
	})
	if err != nil {
		return nil, err
	}
	if !accepted {
		return nil, ErrSignInCodeRefused
	}

	user, err := userWithCode(ctx, place, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrSignInCodeRefused
	}

	return user, nil
}

// SignInCodeWorks reports whether RedeemSignInCode would accept the code, without
// using it up nor counting a try.
func SignInCodeWorks(ctx context.Context, place places.Place, email, code string) (bool, error) {
	stored, matches, err := findSignInCode(ctx, model.Query[models.SignInCode](), place, email, code)
	if err != nil || stored == nil || !matches || !stillOpen(ctx, stored) {
		return false, err
	}

	user, err := userWithCode(ctx, place, email)

	return user != nil, err
}

func storeSignInCode(ctx context.Context, place places.Place, email, code string, expiresAt time.Time) error {
	fingerprint, err := signInCodeFingerprint(ctx, place, email, code)
	if err != nil {
		return err
	}

	if _, err := model.Query[models.SignInCode]().WhereLe("expires_at", date.Now(ctx)).Delete(ctx); err != nil {
		return err
	}

	_, err = model.Upsert(ctx, []models.SignInCode{{
		Email:       email,
		Place:       place.ID,
		Fingerprint: fingerprint,
		ExpiresAt:   expiresAt,
	}}, []string{"email", "place"}, "fingerprint", "failed_tries", "expires_at")

	return err
}

// useSignInCode must run in a transaction: its lock makes simultaneous tries wait
// for each other, so that a code signs in once and the limit of tries holds.
func useSignInCode(ctx context.Context, place places.Place, email, code string) (bool, error) {
	stored, matches, err := findSignInCode(ctx, model.Query[models.SignInCode]().LockForUpdate(), place, email, code)
	if err != nil || stored == nil || !stillOpen(ctx, stored) {
		return false, err
	}
	if !matches {
		return false, model.Update(ctx, stored, db.Values{"failed_tries": stored.FailedTries + 1})
	}

	return true, model.Delete(ctx, stored)
}

// findSignInCode returns the stored code of the email for the place, or nil, and
// whether this code is the one.
func findSignInCode(
	ctx context.Context, query *model.Builder[models.SignInCode], place places.Place, email, code string,
) (*models.SignInCode, bool, error) {
	fingerprint, err := signInCodeFingerprint(ctx, place, email, code)
	if err != nil {
		return nil, false, err
	}

	stored, err := query.WhereEq("email", email).WhereEq("place", place.ID).First(ctx)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &stored, hmac.Equal([]byte(stored.Fingerprint), []byte(fingerprint)), nil
}

// stillOpen reports whether the code is neither expired nor blocked.
func stillOpen(ctx context.Context, stored *models.SignInCode) bool {
	return stored.FailedTries < models.SignInCodeTries && date.Now(ctx).Before(stored.ExpiresAt)
}

// userWithCode returns nil when the email has no account, or one that can't sign in to
// the place with a code.
func userWithCode(ctx context.Context, place places.Place, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !place.AllowsCode(&user) {
		return nil, nil
	}

	return &user, nil
}

// newSignInCode draws whole codes until one has a letter and a digit, so that
// every valid code is equally likely.
func newSignInCode() (string, error) {
	const characters = models.SignInCodeLetters + models.SignInCodeDigits

	for {
		code := make([]byte, models.SignInCodeLength)
		for i := range code {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(characters))))
			if err != nil {
				return "", err
			}
			code[i] = characters[n.Int64()]
		}

		if strings.ContainsAny(string(code), models.SignInCodeLetters) &&
			strings.ContainsAny(string(code), models.SignInCodeDigits) {
			return string(code), nil
		}
	}
}

func signInCodeFingerprint(ctx context.Context, place places.Place, email, code string) (string, error) {
	encrypter, err := crypt.From(ctx)
	if err != nil {
		return "", err
	}
	key, err := hkdf.Key(sha256.New, encrypter.Keys()[0], nil, "omnia sign-in code", sha256.Size)
	if err != nil {
		return "", err
	}

	hash := hmac.New(sha256.New, key)
	hash.Write([]byte(strings.Join([]string{place.ID, email, code}, "\x00")))

	return hex.EncodeToString(hash.Sum(nil)), nil
}
