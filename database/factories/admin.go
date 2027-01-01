package factories

import (
	"fmt"
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var adminPhones atomic.Int64

// Admin is a ready admin: password "password" and a phone that no other factory admin shares, because the column is
// unique. Callers set CountryID.
var Admin = factory.New(func(fake *factory.Faker) models.Admin {
	password := fake.Password()
	phone := fmt.Sprintf("+2010%07d", adminPhones.Add(1))

	return models.Admin{
		Name:     fake.Name(),
		Email:    fake.Unique().Email(),
		Phone:    &phone,
		Password: &password,
	}
})
