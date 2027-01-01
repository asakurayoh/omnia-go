package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
	}
})

func SuperAdmin(_ *factory.Faker, user *models.User) {
	user.SuperAdmin = true
}

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
