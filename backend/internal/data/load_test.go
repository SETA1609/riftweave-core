package data

import (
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
