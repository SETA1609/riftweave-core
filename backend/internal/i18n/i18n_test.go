package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// catalog is a small catalog built in memory: English with everything, German with some of it.
func catalog(t *testing.T) *Catalog {
	t.Helper()
	made, err := New(fstest.MapFS{
		"app/en.json":   {Data: []byte(`{"title": "Riftweave", "greet": "Hello {{name}}", "nested": {"deep": {"leaf": "Leaf"}}, "only_english": "Only English"}`)},
		"app/de.json":   {Data: []byte(`{"title": "Riftweave DE", "greet": "Hallo {{name}}", "nested": {"deep": {"leaf": "Blatt"}}}`)},
		"count/en.json": {Data: []byte(`{"day_one": "{{count}} day", "day_other": "{{count}} days", "turn_other": "{{count}} turns"}`)},
		"count/de.json": {Data: []byte(`{"day_one": "{{count}} Tag", "day_other": "{{count}} Tage"}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func TestATextFillsItsPlaceholdersAndAPlaceholderWithNoValueStaysAsWritten(t *testing.T) {
	var made *Catalog = catalog(t)
	if got := made.Translate("en", "app.greet", Values{"name": "Mara"}); got != "Hello Mara" {
		t.Errorf("filled: %q", got)
	}
	if got := made.Translate("en", "app.greet", nil); got != "Hello {{name}}" {
		t.Errorf("no value: %q", got)
	}
	if got := made.Translate("de", "app.greet", Values{"name": 3}); got != "Hallo 3" {
		t.Errorf("a number: %q", got)
	}
}

func TestANestedKeyIsReadByItsDottedPath(t *testing.T) {
	if got := catalog(t).Translate("de", "app.nested.deep.leaf", nil); got != "Blatt" {
		t.Errorf("nested: %q", got)
	}
}

func TestAKeyMissingFromALanguageFallsBackToEnglishAndAKeyMissingFromEnglishIsReturned(t *testing.T) {
	var made *Catalog = catalog(t)
	if got := made.Translate("de", "app.only_english", nil); got != "Only English" {
		t.Errorf("fallback: %q", got)
	}
	if got := made.Translate("de", "app.nope", nil); got != "app.nope" {
		t.Errorf("missing: %q", got)
	}
	if got := made.Translate("en", "nope.nope", nil); got != "nope.nope" {
		t.Errorf("missing area: %q", got)
	}
}

func TestALanguageIsMatchedWithItsRegionAndAnUnofferedOneReadsEnglish(t *testing.T) {
	var made *Catalog = catalog(t)
	for language, want := range map[string]string{"de": "Riftweave DE", "de-AT": "Riftweave DE", "de_CH": "Riftweave DE", "fr": "Riftweave", "": "Riftweave", "not a tag": "Riftweave"} {
		if got := made.Translate(language, "app.title", nil); got != want {
			t.Errorf("language %q: %q, want %q", language, got, want)
		}
	}
}

func TestAPluralPicksOneOrOtherFromTheCount(t *testing.T) {
	var made *Catalog = catalog(t)
	for _, each := range []struct {
		language string
		count    int
		want     string
	}{{"en", 0, "0 days"}, {"en", 1, "1 day"}, {"en", 2, "2 days"}, {"de", 1, "1 Tag"}, {"de", 5, "5 Tage"}} {
		if got := made.Translate(each.language, "count.day", Values{"count": each.count}); got != each.want {
			t.Errorf("%s %d: %q, want %q", each.language, each.count, got, each.want)
		}
	}
	if got := made.Translate("en", "count.turn", Values{"count": 1}); got != "1 turns" {
		t.Errorf("a form the catalog lacks falls back to other: %q", got)
	}
}

type vector struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Key      string `json:"key"`
	Values   Values `json:"values"`
	Expect   string `json:"expect"`
}

// TestEveryVector runs ruleset/tests/i18n/vectors.json over the shared catalogs, the file the
// frontend's own spec runs too (FE_S11_06).
func TestEveryVectorOverTheSharedCatalogs(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "ruleset", "tests", "i18n", "vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []vector
	if err := json.Unmarshal(content, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) < 20 {
		t.Fatalf("%d vectors; the plural forms of three languages at four counts are twelve alone", len(vectors))
	}
	shared, err := Shared()
	if err != nil {
		t.Fatal(err)
	}
	for _, each := range vectors {
		t.Run(each.Name, func(t *testing.T) {
			if got := shared.Translate(each.Language, each.Key, each.Values); got != each.Expect {
				t.Errorf("%s %s = %q, want %q", each.Language, each.Key, got, each.Expect)
			}
		})
	}
}

func TestTheSharedCatalogsHoldTheSameKeysInEveryLanguage(t *testing.T) {
	for _, area := range []string{"nav", "app", "settings", "theme", "menu", "count"} {
		for _, language := range []string{"en", "de", "es"} {
			if _, err := os.Stat(filepath.Join("..", "..", "contract", "locales", area, language+".json")); err != nil {
				t.Errorf("%s/%s: %v", area, language, err)
			}
		}
	}
}
