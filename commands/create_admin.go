package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/models"
)

// CreateAdmin creates a super admin, or gives the role to an existing account.
type CreateAdmin struct{}

type newAdmin struct {
	Email string `json:"email"`
}

func (a *newAdmin) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Email, models.EmailRules()...),
	)
}

func (*CreateAdmin) Name() string { return "admin:create" }
func (*CreateAdmin) Description() string {
	return "Create a super admin, or give the role to an existing account"
}

func (*CreateAdmin) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The email of the account", Required: true},
	}
}

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	admin := newAdmin{Email: models.NormalizeEmail(c.Args[0])}

	// Commands speak English, unlike the default language of the application.
	failed, err := validation.Validate(lang.WithLocale(ctx, string(models.English)), &admin)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		for _, message := range failed.Messages("email") {
			c.Error(message)
		}

		return console.Exit(1)
	}

	grant, err := actions.GrantSuperAdmin(ctx, admin.Email)
	if err != nil {
		return err
	}

	switch grant {
	case actions.CreatedSuperAdmin:
		c.Successf("Created the super admin %s.", admin.Email)
	case actions.PromotedToSuperAdmin:
		c.Successf("The existing account %s is now a super admin.", admin.Email)
	case actions.AlreadySuperAdmin:
		c.Infof("%s is already a super admin.", admin.Email)
	}

	return nil
}
