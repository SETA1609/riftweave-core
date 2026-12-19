// Package i18n reads the locale catalogs the frontend and the Go core share
// (backend/contract/locales/<area>/<language>.json, BE_S11_05) and turns a key into the words of
// a language. It holds no rule. A catalog is nested JSON: an area, then keys, with `{{name}}`
// placeholders and a plural as `<key>_one` and `<key>_other`, as i18next reads them.
package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"path"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/contract"
	"golang.org/x/text/feature/plural"
	xlanguage "golang.org/x/text/language"
)

// Fallback is the language every other falls back to.
const Fallback = "en"

const (
	// areaSeparator joins an area and the dotted path of a key: `app.nested.deep.leaf`.
	areaSeparator = "."
	// catalogExtension is the extension of a catalog file, `<area>/<language>.json`.
	catalogExtension = ".json"
	// countKey is the value that picks a plural form.
	countKey = "count"
	// suffixOne and suffixOther name the plural forms a key may have: `<key>_one`, `<key>_other`.
	suffixOne   = "_one"
	suffixOther = "_other"
	// placeholderOpen and placeholderClose delimit a `{{name}}` placeholder.
	placeholderOpen  = "{{"
	placeholderClose = "}}"
)

// Values fills the `{{name}}` placeholders of a text. A `count` that is a number also picks the
// plural form of a key.
type Values map[string]any

// Catalog is every area's words in every language it has a file for.
type Catalog struct {
	// texts is language -> full key (`area.dotted.path`) -> text; plural forms are keys too.
	texts map[string]map[string]string
	// names and tags list the languages the catalog has, in the same order; matcher picks one.
	names   []string
	tags    map[string]xlanguage.Tag
	matcher xlanguage.Matcher
}

// New reads a catalog from `files`, laid out as `<area>/<language>.json`.
func New(files fs.FS) (*Catalog, error) {
	catalog := &Catalog{texts: map[string]map[string]string{}, tags: map[string]xlanguage.Tag{}}
	err := fs.WalkDir(files, ".", func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Ext(file) != catalogExtension {
			return nil
		}
		return catalog.read(files, file)
	})
	if err != nil {
		return nil, err
	}
	catalog.index()
	return catalog, nil
}

// read adds one `<area>/<language>.json` file to the catalog.
func (catalog *Catalog) read(files fs.FS, file string) error {
	area := path.Dir(file)
	language := strings.TrimSuffix(path.Base(file), catalogExtension)
	content, err := fs.ReadFile(files, file)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	var root any
	if err := json.Unmarshal(content, &root); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	words, ok := root.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: a catalog is a JSON object of keys", file)
	}
	tag, err := xlanguage.Parse(language)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if catalog.texts[language] == nil {
		catalog.texts[language] = map[string]string{}
	}
	catalog.tags[language] = tag
	flatten(area, words, catalog.texts[language])
	return nil
}

// flatten writes every string leaf of `node` into `into` under its dotted path; objects nest,
// and any other value is not a text.
func flatten(prefix string, node any, into map[string]string) {
	switch value := node.(type) {
	case map[string]any:
		for name, child := range value {
			flatten(prefix+areaSeparator+name, child, into)
		}
	case string:
		into[prefix] = value
	}
}

// index sets the language matcher over the languages read, English first so it is the default.
func (catalog *Catalog) index() {
	for language := range catalog.texts {
		catalog.names = append(catalog.names, language)
	}
	sort.Slice(catalog.names, func(i, j int) bool {
		if catalog.names[i] == Fallback {
			return true
		}
		if catalog.names[j] == Fallback {
			return false
		}
		return catalog.names[i] < catalog.names[j]
	})
	supported := make([]xlanguage.Tag, 0, len(catalog.names))
	for _, language := range catalog.names {
		supported = append(supported, catalog.tags[language])
	}
	catalog.matcher = xlanguage.NewMatcher(supported)
}

// Shared reads the catalogs embedded in the contract package.
func Shared() (*Catalog, error) {
	locales, err := fs.Sub(contract.Locales, "locales")
	if err != nil {
		return nil, err
	}
	return New(locales)
}

// Translate is the text of `key` (`area.key.path`) in `language`. A language is matched by
// golang.org/x/text/language, so `de-AT` reads German; a language the catalogs lack, or none,
// reads English. A key missing from the language reads English; a key missing from English is
// returned as it is. A placeholder with no value is left as written.
func (catalog *Catalog) Translate(language, key string, values Values) string {
	resolved := catalog.resolve(language)
	text, ok := catalog.lookup(resolved, key, values)
	if !ok && resolved != Fallback {
		text, ok = catalog.lookup(Fallback, key, values)
	}
	if !ok {
		return key
	}
	return fill(text, values)
}

// resolve is the language the catalogs hold that `language` matches, or Fallback.
func (catalog *Catalog) resolve(language string) string {
	want, err := xlanguage.Parse(language)
	if err != nil || want == xlanguage.Und || len(catalog.names) == 0 {
		return Fallback
	}
	_, index, confidence := catalog.matcher.Match(want)
	if confidence == xlanguage.No {
		return Fallback
	}
	return catalog.names[index]
}

// lookup is the text of `key` in `language`: the plain key when it exists, else its plural form
// for the count, else its `_other` form.
func (catalog *Catalog) lookup(language, key string, values Values) (string, bool) {
	texts := catalog.texts[language]
	if text, ok := texts[key]; ok {
		return text, true
	}
	form := suffixOther
	if count, ok := countOf(values[countKey]); ok {
		form = pluralSuffix(catalog.tags[language], count)
	}
	if text, ok := texts[key+form]; ok {
		return text, true
	}
	text, ok := texts[key+suffixOther]
	return text, ok
}

// pluralSuffix is the CLDR cardinal form of a whole count in `tag`, as `_one` or `_other`; the
// forms a catalog may hold are these two.
func pluralSuffix(tag xlanguage.Tag, count int) string {
	switch plural.Cardinal.MatchPlural(tag, count, 0, 0, 0, 0) {
	case plural.One:
		return suffixOne
	default:
		return suffixOther
	}
}

// countOf is the whole number a value holds, by its kind; a value that is no number is not a count.
func countOf(value any) (int, bool) {
	number := reflect.ValueOf(value)
	var count int
	switch number.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		count = int(number.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		count = int(number.Uint())
	case reflect.Float32, reflect.Float64:
		count = int(math.Trunc(number.Float()))
	default:
		return 0, false
	}
	if count < 0 {
		count = -count
	}
	return count, true
}

// fill writes the text with each `{{name}}` replaced by its value; a placeholder with no value
// stays as written.
func fill(text string, values Values) string {
	var out strings.Builder
	rest := text
	for {
		open := strings.Index(rest, placeholderOpen)
		if open < 0 {
			break
		}
		nameStart := open + len(placeholderOpen)
		closing := strings.Index(rest[nameStart:], placeholderClose)
		if closing < 0 {
			break
		}
		nameEnd := nameStart + closing
		end := nameEnd + len(placeholderClose)
		out.WriteString(rest[:open])
		if value, ok := values[rest[nameStart:nameEnd]]; ok {
			out.WriteString(stringify(value))
		} else {
			out.WriteString(rest[open:end])
		}
		rest = rest[end:]
	}
	out.WriteString(rest)
	return out.String()
}

// stringify is a value as it reads in a text: a whole float has no decimal point.
func stringify(value any) string {
	switch number := value.(type) {
	case float64:
		return strconv.FormatFloat(number, 'f', -1, 64)
	default:
		return fmt.Sprint(number)
	}
}
