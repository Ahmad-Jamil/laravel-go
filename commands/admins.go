package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions"
	"app/models"
)

// CreateAdmin creates a super admin and prints the link where they set up their account.
type CreateAdmin struct {
	super    bool
	name     string
	country  string
	phone    string
	timezone string
}

func (*CreateAdmin) Name() string        { return "admin:create" }
func (*CreateAdmin) Description() string { return "Create a super admin and print their setup link" }

func (a *CreateAdmin) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&a.super, "super", false, "Create a super admin")
	flags.StringVar(&a.name, "name", "", "The admin's `name` (default: the part of the email before @)")
	flags.StringVar(&a.phone, "phone", "", "The admin's mobile `number` with its country code, such as +35799123456")
	flags.StringVar(&a.country, "country", "", "The admin's two-letter country `code`")
	flags.StringVar(&a.timezone, "timezone", "", "An IANA `zone` that makes the country supported")
}

func (*CreateAdmin) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "email", Description: "The admin's email address", Required: true},
	}
}

func (a *CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	if !a.super {
		return errors.New("Only --super can be created from the console. Create other admins in /admin.")
	}
	if a.country == "" {
		return errors.New("--country is required.")
	}
	if a.phone == "" {
		return errors.New("--phone is required.")
	}
	if a.timezone != "" {
		if _, err := time.LoadLocation(a.timezone); err != nil {
			return fmt.Errorf("unknown timezone %s", a.timezone)
		}
	}

	email := strings.ToLower(c.Args[0])
	name := a.name
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}

	var token string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		country, err := model.Query[models.Country]().WhereEq("country_code", strings.ToUpper(a.country)).First(ctx)
		if db.IsNotFound(err) {
			return fmt.Errorf("no country has the code %s", a.country)
		}
		if err != nil {
			return err
		}

		supported := false
		if a.timezone != "" && (!country.Supported || country.Timezone == nil || *country.Timezone != a.timezone) {
			if err := model.Update(ctx, &country, db.Values{"supported": true, "timezone": a.timezone}); err != nil {
				return err
			}
			supported = true
		} else if !country.Supported {
			return fmt.Errorf("Country %s is not supported yet: pass --timezone to support it.", country.CountryCode)
		}

		phone, err := actions.NormalizePhone(country, a.phone)
		if err != nil {
			return fmt.Errorf("--phone %q is not a valid phone number", a.phone)
		}

		admin, plain, err := actions.CreateAdmin(ctx, actions.NewAdmin{Name: name, Email: email, Phone: phone, CountryID: country.ID})
		if errors.Is(err, actions.ErrAdminPhoneTaken) {
			return errors.New("This phone already belongs to an admin.")
		}
		if err != nil {
			return err
		}
		token = plain

		role, err := models.SuperAdminRole(ctx)
		if err != nil {
			return err
		}
		if err := models.AssignRole(ctx, admin.ID, role.ID, nil); err != nil {
			return err
		}

		if err := models.Audit(ctx, models.AuditEntry{
			ActorType: models.AuditActorCLI, Action: "admin.created_by_cli",
			SubjectType: "admin", SubjectID: &admin.ID, CountryID: &country.ID,
			Changes: map[string]any{"role": role.Name, "phone": admin.MaskedPhone()},
		}); err != nil {
			return err
		}

		if supported {
			return models.Audit(ctx, models.AuditEntry{
				ActorType: models.AuditActorCLI, Action: "country.supported",
				SubjectType: "country", SubjectID: &country.ID, CountryID: &country.ID,
				Changes: map[string]any{"timezone": a.timezone},
			})
		}

		return nil
	})
	if err != nil {
		return err
	}

	link, err := urls.Route(ctx, "admin.invitation.edit", token)
	if err != nil {
		return err
	}
	c.Linef("Setup link (valid 48 hours): %s", link)

	return nil
}
