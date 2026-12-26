package locales

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	applang "app/lang"
	"app/models"
)

var rightToLeft = map[string]bool{"ar": true}

// Set answers each request in the signed-in user's preferred language.
func Set(r *web.Request, next web.Next) *web.Response {
	var code string

	if user := r.User[models.User](); user != nil {
		var err error

		if code, err = Preferred(r, user.ID); err != nil {
			return web.Fail(err)
		}
	}

	return next(r.WithContext(lang.WithLocale(r, code)))
}

// Preferred is the code of the language the user chose in their profile, or
// empty when they have not chosen one.
func Preferred(ctx context.Context, userID int64) (string, error) {
	chosen := db.Table("profiles").Select("language_id").WhereEq("user_id", userID)

	codes, err := db.Table("languages").WhereIn("id", chosen).Limit(1).Pluck[string](ctx, "code")
	if err != nil || len(codes) == 0 {
		return "", err
	}

	return codes[0], nil
}

// Direction is "rtl" for right-to-left languages and "ltr" otherwise.
func Direction(ctx context.Context) string {
	if rightToLeft[strings.SplitN(lang.Locale(ctx), "_", 2)[0]] {
		return "rtl"
	}

	return "ltr"
}

var files = sync.OnceValue(func() map[string]map[string]string {
	loaded := map[string]map[string]string{}

	entries, err := applang.Files.ReadDir(".")
	if err != nil {
		panic("locales: " + err.Error())
	}

	for _, entry := range entries {
		code, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok {
			continue
		}

		raw, err := applang.Files.ReadFile(entry.Name())
		if err != nil {
			panic("locales: " + err.Error())
		}

		var all map[string]any
		if err := json.Unmarshal(raw, &all); err != nil {
			panic("locales: " + entry.Name() + ": " + err.Error())
		}

		// Plural entries are objects and untranslated ones are empty; the page falls back to English for both...
		texts := map[string]string{}
		for english, translated := range all {
			if text, ok := translated.(string); ok && text != "" {
				texts[english] = text
			}
		}

		loaded[code] = texts
	}

	return loaded
})

// Translations are the current language's texts for the frontend, keyed by the English text.
func Translations(ctx context.Context) map[string]string {
	return files()[lang.Locale(ctx)]
}
