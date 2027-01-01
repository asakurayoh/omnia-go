package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
	}
})

func SuperAdmin(_ *factory.Faker, user *models.User) {
	user.SuperAdmin = true
}

// Unnamed is the state of an account before its first sign-in.
func Unnamed(_ *factory.Faker, user *models.User) {
	user.Name = ""
}

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
