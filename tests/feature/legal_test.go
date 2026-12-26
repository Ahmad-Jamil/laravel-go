package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestLegalPagesArePublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/terms").AssertOK().AssertInertia("legal/Terms")
	client.Get("/privacy").AssertOK().AssertInertia("legal/Privacy")
}

func TestLegalPagesOpenForUnverifiedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/terms").AssertOK()
	client.ActingAs(&user).Get("/privacy").AssertOK()
}

func TestLegalPagesAreTranslated(t *testing.T) {
	client := tests.New(t)
	user := userSpeaking(t, client, "el")

	client.ActingAs(&user).Get("/terms").
		AssertProp("translations.Terms of Service", "Όροι Χρήσης")
}
