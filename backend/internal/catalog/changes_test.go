package catalog

import (
	"slices"
	"testing"
	"testing/fstest"
)

// changesModule has a perk that repeats a target and names a target among its unlocks, one that
// changes nothing, and one that unlocks two things.
var changesModule fstest.MapFS = fstest.MapFS{
	"manifest.json": {Data: []byte(`{"id": "changes_module", "version": "1.0.0", "data": ["data/rows.json"]}`)},
	"data/rows.json": {Data: []byte(`{"features": [
		{"key": "twice", "label": "Twice", "description": "Repeats a target.", "type": "perk", "category": "combat", "ranks": 1,
		 "modifiers": [{"target": "hp", "operation": "add", "value": 1}, {"target": "ap", "operation": "add", "value": 1}, {"target": "hp", "operation": "add", "value": 2}],
		 "unlocks": ["core:maneuver/trip", "core:maneuver/trip", "core:stance/hp"]},
		{"key": "nothing", "label": "Nothing", "description": "Changes nothing.", "type": "perk", "category": "combat", "ranks": 1}
	]}`)},
}

func changesOf(t *testing.T, row *Row) []any {
	t.Helper()
	if row == nil {
		t.Fatal("the perk is missing from the table")
	}
	changes, ok := row.Row["changes"].([]any)
	if !ok {
		t.Fatalf("%s: changes is %T %v, want a list", row.Ref, row.Row["changes"], row.Row["changes"])
	}
	return changes
}

func words(values []any) []string {
	var result []string = []string{}
	for _, value := range values {
		result = append(result, value.(string))
	}
	return result
}

func TestFeatureColumnsNameTheLevelAndWhatItChanges(t *testing.T) {
	var output Output = run(t, load(t), Input{Operation: OperationCollections})
	for _, info := range output.Collections {
		if info.Name != "features" {
			continue
		}
		var fields []string
		for _, column := range info.Columns {
			fields = append(fields, column.Field)
		}
		for _, want := range []string{"prerequisite.level", "changes", "ranks", "type", "category"} {
			if !slices.Contains(fields, want) {
				t.Errorf("features columns %v lack %q", fields, want)
			}
		}
		return
	}
	t.Fatal("no features collection")
}

func TestChangesListModifierTargetsThenUnlocks(t *testing.T) {
	var rows []Row = run(t, load(t), Input{Operation: OperationList, Collection: "features"}).Rows
	for ref, want := range map[string][]string{
		"core:feature/hardened_hide":     {"hp"},
		"core:feature/wind_up":           {"heavy_swing"},
		"core:feature/two_on_the_string": {"split_nock_attack", "split_nock"},
		"core:feature/heads_down":        {"pinning_shot", "pinning_fire"},
		"core:feature/summon_dire":       {"orange_magic", "dire"},
	} {
		if got := words(changesOf(t, find(rows, ref))); !slices.Equal(got, want) {
			t.Errorf("%s changes = %v, want %v", ref, got, want)
		}
	}
}

func TestChangesNameEachWordOnceAndAPerkThatChangesNothingHasNone(t *testing.T) {
	var rows []Row = run(t, load(t, changesModule), Input{Operation: OperationList, Collection: "features"}).Rows
	if got := words(changesOf(t, find(rows, "module:changes_module/feature/twice"))); !slices.Equal(got, []string{"hp", "ap", "trip"}) {
		t.Errorf("twice changes = %v, want [hp ap trip]", got)
	}
	if got := changesOf(t, find(rows, "module:changes_module/feature/nothing")); len(got) != 0 {
		t.Errorf("nothing changes = %v, want none", got)
	}
}

func TestFeaturesFilterByLevelRangeAndSortByLevel(t *testing.T) {
	var low, high float64 = 5, 10
	var rows []Row = run(t, load(t), Input{Operation: OperationList, Collection: "features",
		Filters: []Filter{{Field: "prerequisite.level", Min: &low, Max: &high}},
		Sort:    &Sort{Field: "prerequisite.level"}}).Rows
	if len(rows) == 0 {
		t.Fatal("no perk between levels 5 and 10")
	}
	var last float64
	for _, row := range rows {
		level, _ := field(row.Row, "prerequisite.level").(float64)
		if level < low || level > high {
			t.Errorf("%s is level %v, outside 5 to 10", row.Ref, level)
		}
		if level < last {
			t.Errorf("%s (level %v) comes after level %v", row.Ref, level, last)
		}
		last = level
	}
	if find(rows, "core:feature/two_on_the_string") == nil || find(rows, "core:feature/arrow_storm") != nil {
		t.Error("two_on_the_string (6) belongs in 5 to 10 and arrow_storm (12) does not")
	}
}

func TestFeaturesFilterByOneChange(t *testing.T) {
	var rows []Row = run(t, load(t), Input{Operation: OperationList, Collection: "features",
		Filters: []Filter{{Field: "changes", Equals: "heavy_swing"}}}).Rows
	if got := refs(rows); !slices.Equal(got, []string{"core:feature/wind_up"}) {
		t.Errorf("perks changing heavy_swing = %v, want [core:feature/wind_up]", got)
	}
	rows = run(t, load(t), Input{Operation: OperationList, Collection: "features", Filters: []Filter{{Field: "changes", Equals: "hp"}}}).Rows
	if find(rows, "core:feature/hardened_hide") == nil || find(rows, "core:feature/wind_up") != nil {
		t.Error("the hp filter must keep hardened_hide and drop wind_up")
	}
}
