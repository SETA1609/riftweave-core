package data

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/SETA1609/riftweave-core/backend/internal/datatest"
)

// BE_S02_11: one reader of a collection's rows, for every Go reader that names a collection's file.

func keysOf(t *testing.T, rows []json.RawMessage) []string {
	t.Helper()
	var keys []string
	for _, raw := range rows {
		key, err := rowKey(raw, "key")
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key)
	}
	return keys
}

func TestACollectionRowsOfADirectoryAreEveryFileInNameOrder(t *testing.T) {
	var files = fstest.MapFS{
		"things/b.json":     {Data: []byte(`{"things":[{"key":"c"},{"key":"d"}]}`)},
		"things/a.json":     {Data: []byte(`{"things":[{"key":"a"},{"key":"b"}]}`)},
		"things/other.json": {Data: []byte(`{"others":[{"key":"z"}]}`)},
	}
	rows, err := CollectionRows(files, "things/core.json", "things")
	if err != nil || fmt.Sprint(keysOf(t, rows)) != "[a b c d]" {
		t.Fatalf("rows %v, %v", rows, err)
	}
}

func TestACollectionRowsOfAnotherNameIsTheOneFile(t *testing.T) {
	var files = fstest.MapFS{
		"crafting/crafted_items.json": {Data: []byte(`{"crafted_items":[{"key":"x"},{"key":"y"}]}`)},
		"crafting/recipes.json":       {Data: []byte(`{"crafted_items":[{"key":"z"}]}`)},
	}
	rows, err := CollectionRows(files, "crafting/crafted_items.json", "crafted_items")
	if err != nil || fmt.Sprint(keysOf(t, rows)) != "[x y]" {
		t.Fatalf("rows %v, %v", rows, err)
	}
}

func TestACollectionRowsErrorsNameTheFile(t *testing.T) {
	var files = fstest.MapFS{"things/a.json": {Data: []byte(`{"others":[]}`)}, "ones/a.json": {Data: []byte(`{"ones":[{"key":"a"}]}`)}, "ones/b.json": {Data: []byte(`{"ones":[{"key":"a"}]}`)}}
	if _, err := CollectionRows(files, "things/core.json", "things"); err == nil || !strings.Contains(err.Error(), "things/core.json") {
		t.Errorf("no file of the array: %v", err)
	}
	if _, err := CollectionRows(files, "ones/core.json", "ones"); err == nil || !strings.Contains(err.Error(), "ones/a.json") || !strings.Contains(err.Error(), "ones/b.json") {
		t.Errorf("a key in two files: %v", err)
	}
	if _, err := CollectionRows(files, "missing/crafted.json", "crafted"); err == nil || !strings.Contains(err.Error(), "missing/crafted.json") {
		t.Errorf("a missing file: %v", err)
	}
}

func TestSplitMonstersLoadWithTheSameLevelsAndLoot(t *testing.T) {
	whole, err := Load(datatest.Ruleset(t))
	if err != nil {
		t.Fatal(err)
	}
	split, err := Load(datatest.SplitMonsters(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(whole.MonsterLevel) < 20 || fmt.Sprint(split.MonsterLevel) != fmt.Sprint(whole.MonsterLevel) {
		t.Errorf("levels: split %v, whole %v", split.MonsterLevel, whole.MonsterLevel)
	}
	if len(whole.MonsterLoot) == 0 || !reflect.DeepEqual(split.MonsterLoot, whole.MonsterLoot) {
		t.Errorf("loot: split %v, whole %v", split.MonsterLoot, whole.MonsterLoot)
	}
}
