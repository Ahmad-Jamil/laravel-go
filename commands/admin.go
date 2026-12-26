package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

// Admin grants or revokes platform admin access.
type Admin struct{ revoke bool }

func (*Admin) Name() string        { return "user:admin" }
func (*Admin) Description() string { return "Make a user a platform admin" }

func (a *Admin) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&a.revoke, "revoke", false, "Remove admin access instead")
}

func (*Admin) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "email", Description: "The user's email address", Required: true},
	}
}

func (a *Admin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(c.Args[0])

	changed, err := db.Table("users").WhereEq("email", email).Update(ctx, db.Values{"is_admin": !a.revoke})
	if err != nil {
		return err
	}
	if changed == 0 {
		return fmt.Errorf("no user has the email %s", email)
	}

	if a.revoke {
		c.Successf("%s is no longer an admin.", email)
	} else {
		c.Successf("%s is now an admin.", email)
	}

	return nil
}
