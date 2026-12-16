package data

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// BE_S24_10: a module's rows reach the ruleset's tables by what its manifest extends, not only the catalog.

func moduleFiles(t *testing.T, names ...string) []fsFile {
	t.Helper()
	var result []fsFile
	for _, name := range names {
		result = append(result, fsFile{name, os.DirFS(filepath.Join("..", "..", "..", "ruleset", "modules", name))})
	}
	return result
}

func TestAFactionsRowIsInTheRulesetsModuleRows(t *testing.T) {
	var modules []fsFile = moduleFiles(t, "factions", "wuxing")
	ruleset, err := Load(copyOfTheRuleset(t), systems(modules)...)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "ruleset", "modules", "factions", "data", "factions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Factions []json.RawMessage `json:"factions"`
	}
	if err := json.Unmarshal(content, &file); err != nil || len(file.Factions) == 0 {
		t.Fatalf("%v %v", err, len(file.Factions))
	}
	if got := ruleset.ModuleRows["factions"]; len(got) != len(file.Factions) {
		t.Errorf("ModuleRows[factions] has %d rows, the file %d", len(got), len(file.Factions))
	}
	if len(ruleset.ModuleRows["modifier_targets"]) == 0 || len(ruleset.ModuleRows["phases"]) == 0 {
		t.Errorf("collections %v", keysOfRows(ruleset.ModuleRows))
	}
	if len(ruleset.Wuxing.Phases) == 0 || len(ruleset.Wuxing.Cycles) == 0 {
		t.Error("the wuxing module's phases and cycles are not loaded")
	}
}

func TestAModuleLeftOutHasNoRows(t *testing.T) {
	ruleset, err := Load(copyOfTheRuleset(t), systems(moduleFiles(t, "wuxing"))...)
	if err != nil {
		t.Fatal(err)
	}
	if len(ruleset.ModuleRows["factions"]) != 0 {
		t.Error("factions rows without the factions module")
	}
	if len(ruleset.Wuxing.Phases) == 0 {
		t.Error("wuxing did not load")
	}
}

func TestACoreWithNoModulesHasNoModuleRows(t *testing.T) {
	ruleset, err := Load(copyOfTheRuleset(t))
	if err != nil || len(ruleset.ModuleRows) != 0 || len(ruleset.Wuxing.Phases) != 0 {
		t.Errorf("%v rows %v phases %v", err, keysOfRows(ruleset.ModuleRows), ruleset.Wuxing.Phases)
	}
}
