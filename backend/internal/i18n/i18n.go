// Package i18n reads the locale catalogs the frontend and the Go core share
// (backend/contract/locales/<area>/<language>.json, BE_S11_05) and turns a key into the words of
// a language. It holds no rule. A catalog is nested JSON: an area, then keys, with `{{name}}`
// placeholders and a plural as `<key>_one` and `<key>_other`, as i18next reads them.
package i18n

import (
	"errors"
	"io/fs"
)

// Fallback is the language every other falls back to.
const Fallback = "en"

// Values fills the `{{name}}` placeholders of a text. A `count` that is a number also picks the
// plural form of a key.
type Values map[string]any

// Catalog is every area's words in every language it has a file for.
type Catalog struct{}

// New reads a catalog from `files`, laid out as `<area>/<language>.json`.
func New(files fs.FS) (*Catalog, error) {
	return &Catalog{}, nil
}

// Shared reads the catalogs embedded in the contract package.
func Shared() (*Catalog, error) {
	return nil, errors.New("i18n.Shared is not implemented")
}

// Translate is the text of `key` (`area.key.path`) in `language`. A language is matched by
// golang.org/x/text/language, so `de-AT` reads German; a language the catalogs lack, or none,
// reads English. A key missing from the language reads English; a key missing from English is
// returned as it is. A placeholder with no value is left as written.
func (catalog *Catalog) Translate(language, key string, values Values) string {
	return ""
}
