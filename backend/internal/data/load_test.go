package data

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"testing/fstest"
)

// The table-driven loader (BE_S24_07, docs/decisions/BE_S24_07_table-driven-data-loader.md).

type thing struct {
	Key   string
	Count int64
}

func TestATableIsItsCollectionDecodedOnceAndChecked(t *testing.T) {
	var files fstest.MapFS = fstest.MapFS{"things.json": {Data: []byte(`{"$schema": "x", "things": [{"key": "a", "count": 1}, {"key": "b", "count": 2}], "others": [1]}`)}}
	var loader *rulesetLoader = &rulesetLoader{fileSystem: files}
	var checked int
	var table Table[thing] = loadTable(loader, "things.json", "things", func(row *thing) string { return row.Key }, func(_ *rulesetLoader, row *thing) {
		checked++
		row.Count *= 10
	})
	if len(loader.errs) != 0 {
		t.Fatal(loader.errs)
	}
	if row, ok := table.Get("b"); !ok || row.Count != 20 || checked != 2 || len(table.Rows()) != 2 {
		t.Errorf("table %v, checked %d", table.Rows(), checked)
	}
}

func TestABrokenTableFileIsOneErrorAndAnEmptyTable(t *testing.T) {
	var files fstest.MapFS = fstest.MapFS{"things.json": {Data: []byte(`{"things": [{"key": 3}]}`)}}
	var loader *rulesetLoader = &rulesetLoader{fileSystem: files}
	var table Table[thing] = loadTable[thing](loader, "things.json", "things", func(row *thing) string { return row.Key }, nil)
	if len(loader.errs) != 1 || !strings.Contains(loader.errs[0].Error(), "things.json") || len(table.Rows()) != 0 {
		t.Errorf("errors %v, rows %v", loader.errs, table.Rows())
	}
}

// Each file of the list is read by Load: without it, Load names it.
func TestEveryTableFileIsReadByLoad(t *testing.T) {
	if len(tableFiles) == 0 {
		t.Fatal("no table files")
	}
	for _, entry := range tableFiles {
		if entry.file == "" { // a step that reads several files
			continue
		}
		var files fstest.MapFS = copyOfTheRuleset(t)
		delete(files, entry.file)
		if _, err := Load(files); err == nil || !strings.Contains(err.Error(), entry.file) {
			t.Errorf("without %s: %v", entry.file, err)
		}
	}
}

// Load and loadItems stay short enough to read (the issue's bound).
func TestLoadAndLoadItemsAreUnder80Lines(t *testing.T) {
	var files *token.FileSet = token.NewFileSet()
	parsed, err := parser.ParseFile(files, "data.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || (function.Name.Name != "Load" && function.Name.Name != "loadItems") {
			continue
		}
		var lines int = files.Position(function.End()).Line - files.Position(function.Pos()).Line + 1
		if lines >= 80 {
			t.Errorf("%s is %d lines", function.Name.Name, lines)
		}
	}
}

// splitSkills copies the ruleset and moves its skills into two files, the first half and the rest.
func splitSkills(t *testing.T, first, second string) fstest.MapFS {
	t.Helper()
	var files fstest.MapFS = copyOfTheRuleset(t)
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(files["skills/core.json"].Data, &wrapper); err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(wrapper["skills"], &rows); err != nil {
		t.Fatal(err)
	}
	var half int = len(rows) / 2
	delete(files, "skills/core.json")
	for name, part := range map[string][]json.RawMessage{first: rows[:half], second: rows[half:]} {
		content, err := json.Marshal(map[string]any{"$schema": "../../schemas/skill.schema.json", "skills": part})
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: content}
	}
	return files
}

func skillKeys(ruleset *Ruleset) []string {
	var keys []string
	for _, skill := range ruleset.Skills.Rows() {
		keys = append(keys, skill.Key)
	}
	return keys
}

// BE_S02_09: a collection of two files loads as one table, in file-name order.
func TestACollectionOfTwoFilesLoadsAsOneTableInFileOrder(t *testing.T) {
	whole, err := Load(copyOfTheRuleset(t))
	if err != nil {
		t.Fatal(err)
	}
	split, err := Load(splitSkills(t, "skills/a.json", "skills/b.json"))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(skillKeys(split)) != fmt.Sprint(skillKeys(whole)) || len(skillKeys(whole)) < 4 {
		t.Errorf("split %v, whole %v", skillKeys(split), skillKeys(whole))
	}
	for index, key := range skillKeys(whole) {
		if row, ok := split.Skills.Get(key); !ok || split.Skills.At(int32(index)) != row {
			t.Errorf("skill %s is not at index %d", key, index)
		}
	}
}

func TestTheFileNamesSetTheOrderNotTheirContents(t *testing.T) {
	whole, _ := Load(copyOfTheRuleset(t))
	reversed, err := Load(splitSkills(t, "skills/z.json", "skills/a.json"))
	if err != nil {
		t.Fatal(err)
	}
	var keys []string = skillKeys(whole)
	var half int = len(keys) / 2
	var want []string = append(append([]string{}, keys[half:]...), keys[:half]...)
	if fmt.Sprint(skillKeys(reversed)) != fmt.Sprint(want) {
		t.Errorf("order %v, want %v", skillKeys(reversed), want)
	}
}

func TestAKeyInTwoFilesIsOneErrorNamingBoth(t *testing.T) {
	var files fstest.MapFS = splitSkills(t, "skills/a.json", "skills/b.json")
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(files["skills/a.json"].Data, &wrapper); err != nil {
		t.Fatal(err)
	}
	var first []json.RawMessage
	if err := json.Unmarshal(wrapper["skills"], &first); err != nil {
		t.Fatal(err)
	}
	var duplicate json.RawMessage = first[0]
	var other map[string]json.RawMessage
	if err := json.Unmarshal(files["skills/b.json"].Data, &other); err != nil {
		t.Fatal(err)
	}
	var second []json.RawMessage
	if err := json.Unmarshal(other["skills"], &second); err != nil {
		t.Fatal(err)
	}
	other["skills"], _ = json.Marshal(append(second, duplicate))
	content, _ := json.Marshal(other)
	files["skills/b.json"] = &fstest.MapFile{Data: content}
	_, err := Load(files)
	if err == nil || !strings.Contains(err.Error(), "skills/a.json") || !strings.Contains(err.Error(), "skills/b.json") || !strings.Contains(err.Error(), "is in both") {
		t.Errorf("error %v", err)
	}
}

func TestAFileOfAnotherArrayInTheDirectoryIsLeftAlone(t *testing.T) {
	var files fstest.MapFS = copyOfTheRuleset(t)
	files["skills/notes.json"] = &fstest.MapFile{Data: []byte(`{"notes": [{"text": "not a skill"}]}`)}
	files["skills/.draft.json"] = &fstest.MapFile{Data: []byte(`{"skills": [{"key": "ghost"}]}`)}
	whole, err := Load(files)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := whole.Skills.Get("ghost"); ok {
		t.Error("a dot file was read")
	}
}

func TestAMissingCollectionIsStillAnErrorNamingItsFile(t *testing.T) {
	var files fstest.MapFS = copyOfTheRuleset(t)
	delete(files, "maneuvers/core.json")
	if _, err := Load(files); err == nil || !strings.Contains(err.Error(), "maneuvers/core.json") {
		t.Errorf("error %v", err)
	}
}

// A collection whose array is not named like its directory keeps reading its one file.
func TestACollectionNamedUnlikeItsDirectoryReadsItsOneFile(t *testing.T) {
	var files fstest.MapFS = copyOfTheRuleset(t)
	files["combat/other.json"] = &fstest.MapFile{Data: []byte(`{"damage_types": [{"key": "ghost"}]}`)}
	ruleset, err := Load(files)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ruleset.DamageTypes.Get("ghost"); ok {
		t.Error("combat/other.json was read")
	}
}
