package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestSeedersLoadTheReferenceData(t *testing.T) {
	client := tests.New(t)

	client.Seed("countries", "languages", "categories")

	client.AssertDatabaseCount("countries", 249)
	client.AssertDatabaseCount("languages", 3)
	client.AssertDatabaseCount("categories", 3)

	client.AssertDatabaseHas("countries", db.Values{"country_code": "GR", "country_name": "Greece", "phone_extension": "+30"})
	client.AssertDatabaseHas("countries", db.Values{"country_code": "CY", "phone_extension": "+357"})
	client.AssertDatabaseHas("countries", db.Values{"country_code": "NA", "country_name": "Namibia"})
	client.AssertDatabaseHas("languages", db.Values{"code": "ar"})
	client.AssertDatabaseHas("categories", db.Values{"name": "Electrician"})
}

func TestSeedersCanRunAgain(t *testing.T) {
	client := tests.New(t)

	client.Seed("countries", "languages", "categories")
	client.Seed("countries", "languages", "categories")

	client.AssertDatabaseCount("countries", 249)
	client.AssertDatabaseCount("languages", 3)
	client.AssertDatabaseCount("categories", 3)
}

func TestSeedersKeepExistingRows(t *testing.T) {
	client := tests.New(t)
	client.Seed("categories")

	_, err := db.Exec(client.Context(), "update categories set name = 'Roofing' where name = 'Barber'")
	if err != nil {
		t.Fatal(err)
	}
	client.Seed("categories")

	client.AssertDatabaseHas("categories", db.Values{"name": "Roofing"})
	client.AssertDatabaseCount("categories", 4)
}
