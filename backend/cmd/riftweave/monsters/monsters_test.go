package monsters

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/files"
	"github.com/SETA1609/riftweave-core/backend/core"
)

const repo = "../../../.."

// library is a monster list in a fresh directory over the core ruleset.
func library(t *testing.T) Library {
	t.Helper()
	opened, err := core.Open(filepath.Join(repo, "ruleset", "data"))
	if err != nil {
		t.Fatal(err)
	}
	return Library{Directory: t.TempDir(), Core: opened, RulesVersion: core.RulesVersion,
		Checker: files.Checker{Run: opened.Run, Schemas: os.DirFS(filepath.Join(repo, "ruleset", "schemas"))}}
}

// brute is a monster past every player limit: attributes over 10, a perk at rank 3 with no
// prerequisite met, and no point-buy (docs/core/actor-sheet.md#a-custom-monster).
func brute() json.RawMessage {
	row, _ := json.Marshal(map[string]any{"key": "pit_brute", "base": "core:creature_type/humanoid", "overrides": map[string]any{
		"label": "Pit Brute", "description": "Fights for coin in the pits.", "level": 6, "role": "boss",
		"attributes": map[string]any{"str": 14, "end": 13, "agi": 11},
		"perks":      []any{map[string]any{"perk": "core:feature/hardened_hide", "rank": 3}},
	}})
	return row
}

func TestNewStartsFromACreatureTypeOrACoreMonster(t *testing.T) {
	saved := library(t)
	made, err := saved.New("gate_captain", "core:creature_type/humanoid")
	if err != nil {
		t.Fatal(err)
	}
	if made.Sheet["hp"] == nil {
		t.Fatalf("a new monster shows its stat block: %v", made.Sheet)
	}
	if _, err := saved.New("pack_leader", "core:monster/wolf"); err != nil {
		t.Fatalf("from a core monster: %v", err)
	}
	if _, err := saved.New("nothing", "core:creature_type/no_such_type"); err == nil {
		t.Fatal("a start that names no row is refused")
	}
	listed, err := saved.List()
	if err != nil || len(listed) != 2 || listed[0].Key != "gate_captain" || listed[1].Key != "pack_leader" {
		t.Fatalf("list: %v %v", listed, err)
	}
}

func TestSaveKeepsAMonsterPastEveryPlayerLimitAndShowsMonsterSheet(t *testing.T) {
	saved := library(t)
	checked, err := saved.Save(brute())
	if err != nil {
		t.Fatal(err)
	}
	var composed map[string]any = checked.Composed
	var read []any
	for key := range checked.Sheet["skills"].(map[string]any) {
		read = append(read, key)
	}
	input, _ := json.Marshal(map[string]any{"monster": map[string]any{
		"attributes": composed["attributes"], "skills": composed["skills"], "level": composed["level"],
		"role": composed["role"], "perks": composed["perks"], "maneuvers": composed["maneuvers"],
	}, "read_skills": read})
	output, err := saved.Core.Run("monster_sheet", input)
	if err != nil {
		t.Fatal(err)
	}
	var sheet map[string]any
	_ = json.Unmarshal(output, &sheet)
	if !reflect.DeepEqual(sheet, checked.Sheet) {
		t.Fatalf("the stat block is %v, monster_sheet gives %v", checked.Sheet, sheet)
	}
	if got, _ := saved.Get("pit_brute"); !reflect.DeepEqual(normalize(t, got), normalize(t, brute())) {
		t.Fatalf("saved %s, want %s", got, brute())
	}
}

func TestSaveRefusesAMonsterWithProblems(t *testing.T) {
	saved := library(t)
	var row map[string]any
	_ = json.Unmarshal(brute(), &row)
	row["overrides"].(map[string]any)["perks"] = []any{map[string]any{"perk": "core:feature/no_such_perk"}}
	encoded, _ := json.Marshal(row)
	_, err := saved.Save(encoded)
	var refused *ProblemsError
	if !errors.As(err, &refused) || len(refused.Problems) == 0 {
		t.Fatalf("want the problems, got %v", err)
	}
	if listed, _ := saved.List(); len(listed) != 0 {
		t.Fatalf("a refused monster is not saved: %v", listed)
	}
}

func TestExportAndImportRoundTripAMonsterFile(t *testing.T) {
	saved := library(t)
	if _, err := saved.Save(brute()); err != nil {
		t.Fatal(err)
	}
	exported, err := saved.Export("pit_brute")
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]any
	if json.Unmarshal(exported, &envelope) != nil || envelope["riftweave"] != files.KindMonster {
		t.Fatalf("not a monster file: %s", exported)
	}
	other := library(t)
	if _, err := other.Import(exported); err != nil {
		t.Fatal(err)
	}
	if got, _ := other.Get("pit_brute"); !reflect.DeepEqual(normalize(t, got), normalize(t, brute())) {
		t.Fatalf("imported %s", got)
	}
}

func normalize(t *testing.T, encoded json.RawMessage) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(encoded, &value); err != nil {
		t.Fatalf("%s: %v", encoded, err)
	}
	return value
}
