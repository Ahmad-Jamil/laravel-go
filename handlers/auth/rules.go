package auth

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// PasswordWithoutIdentity rejects a password that contains a word from the name, or a run of letters or of
// digits from the email's local part ("jsmith" and "2020" in jsmith2020). Parts shorter than 3 characters
// are ignored so short names like "Jo" don't reject every password.
func PasswordWithoutIdentity(name, email *string) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		password := strings.ToLower(field.String())
		local, _, _ := strings.Cut(*email, "@")

		parts := strings.FieldsFunc(*name, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) })
		parts = append(parts, strings.FieldsFunc(local, func(r rune) bool { return !unicode.IsLetter(r) })...)
		parts = append(parts, strings.FieldsFunc(local, func(r rune) bool { return !unicode.IsDigit(r) })...)

		for _, part := range parts {
			part = strings.ToLower(part)
			if len([]rune(part)) >= 3 && strings.Contains(password, part) {
				return field.Fail("Your password must not contain your name or email address.")
			}
		}

		return nil
	})
}

// HumanName accepts any name with a letter in it and no digits. It stays loose on purpose, so hyphens,
// apostrophes, single names and every script still pass.
var HumanName = rule.Func(func(ctx context.Context, field validation.Field) error {
	name := field.String()
	if !strings.ContainsFunc(name, unicode.IsLetter) || strings.ContainsFunc(name, unicode.IsDigit) {
		return field.Fail("Please enter your full name.")
	}

	return nil
})
