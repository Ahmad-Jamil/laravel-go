package factories

import (
	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

// AdminTOTPSecret is the two-factor secret every factory admin has, so tests can compute valid codes. Used by tests and the demo seeder only.
const AdminTOTPSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

// Admin is a ready admin: password "password", confirmed two-factor authentication. Callers set CountryID.
var Admin = factory.New(func(fake *factory.Faker) models.Admin {
	password := fake.Password()
	secret := crypt.NewEncrypted(AdminTOTPSecret)

	return models.Admin{
		Name:                 fake.Name(),
		Email:                fake.Unique().Email(),
		Password:             &password,
		TwoFactorSecret:      &secret,
		TwoFactorConfirmedAt: new(fake.Now()),
	}
})
