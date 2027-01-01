package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/places"
)

// SetupAnswers are what a person answers at their first sign-in, already validated.
type SetupAnswers struct {
	Name     string
	Language models.Language
}

// CompleteSetup saves the answers that the setup asks for, and ignores the others.
// It saves all of them or none.
func CompleteSetup(
	ctx context.Context, place places.Place, user *models.User, setup places.Setup, answers SetupAnswers,
) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if setup.Name {
			if err := model.Update(ctx, user, db.Values{"name": answers.Name}); err != nil {
				return err
			}
		}
		if setup.Language {
			return confirmLanguage(ctx, place, answers.Language)
		}

		return nil
	})
}
