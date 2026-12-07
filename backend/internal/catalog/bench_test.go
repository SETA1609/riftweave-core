package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// The catalog's lists as the pages call them (BE_S27_05, docs/backend/api.md#catalog): the
// compendium lists a whole collection, and the bestiary and the filtered tables send filters and a
// sort. go-benchmarks.yml runs them in Go and through the WebAssembly build.

func bound(value float64) *float64 { return &value }

// pageLists are the filtered lists a page sends, by name.
var pageLists = []struct {
	name  string
	input Input
}{
	{"bestiary_undead_level_1_to_5", Input{Operation: OperationList, Collection: "monsters", Sort: &Sort{Field: "level"},
		Filters: []Filter{{Field: "tags", Equals: "undead"}, {Field: "level", Min: bound(1), Max: bound(5)}}}},
	{"bestiary_words_by_level", Input{Operation: OperationList, Collection: "monsters", Sort: &Sort{Field: "level", Descending: true},
		Filters: []Filter{{Text: "bite"}}}},
	{"features_perks_with_words", Input{Operation: OperationList, Collection: "features", Sort: &Sort{Field: "label"},
		Filters: []Filter{{Field: "type", Equals: "perk"}, {Text: "attack"}}}},
	{"spells_red_level_1_to_3", Input{Operation: OperationList, Collection: "spells", Sort: &Sort{Field: "level"},
		Filters: []Filter{{Field: "color", Equals: "red"}, {Field: "level", Min: bound(1), Max: bound(3)}}}},
}

func loadForBenchmark(b *testing.B) *data.Ruleset {
	b.Helper()
	ruleset, err := data.Load(os.DirFS(filepath.Join(repo, "ruleset", "data")))
	if err != nil {
		b.Fatal(err)
	}
	if _, err := Run(ruleset, Input{Operation: OperationCollections}); err != nil { // builds the tables once
		b.Fatal(err)
	}
	return ruleset
}

func BenchmarkCatalogList(b *testing.B) {
	var ruleset *data.Ruleset = loadForBenchmark(b)
	for _, entry := range collections {
		var input Input = Input{Operation: OperationList, Collection: entry.name}
		b.Run("whole_"+entry.name, func(b *testing.B) {
			for b.Loop() {
				_, _ = Run(ruleset, input)
			}
		})
	}
	for _, list := range pageLists {
		b.Run(list.name, func(b *testing.B) {
			for b.Loop() {
				_, _ = Run(ruleset, list.input)
			}
		})
	}
}

// TestEveryBenchmarkedListFindsRows keeps the benchmark honest: a filtered list that finds
// nothing would measure an empty scan.
func TestEveryBenchmarkedListFindsRows(t *testing.T) {
	var ruleset *data.Ruleset = load(t)
	for _, list := range pageLists {
		output := run(t, ruleset, list.input)
		if len(output.Rows) == 0 {
			t.Errorf("%s: no rows", list.name)
		}
	}
}
