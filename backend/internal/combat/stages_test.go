package combat

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// BE_S24_05: one strike is a walk along named stages.

func TestTheStrikeStagesAreAtLeastFiveNamedFunctionsEachOnce(t *testing.T) {
	value := reflect.ValueOf(strikeStages)
	if value.Len() < 5 {
		t.Fatalf("%d stages", value.Len())
	}
	var seen = map[string]bool{}
	for index := 0; index < value.Len(); index++ {
		element := reflect.ValueOf(value.Index(index).Interface())
		if element.Kind() != reflect.Func {
			t.Fatalf("element %d is a %s, not a function", index, element.Kind())
		}
		name := runtime.FuncForPC(element.Pointer()).Name()
		if strings.Contains(name, ".func") || strings.Contains(name, "-fm") {
			t.Errorf("%s is a closure or a method value, not a named function", name)
		}
		if seen[name] {
			t.Errorf("%s is twice in the list", name)
		}
		seen[name] = true
	}
}

func TestStrikeIsUnder60Lines(t *testing.T) {
	var files *token.FileSet = token.NewFileSet()
	parsed, err := parser.ParseFile(files, "combat.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Name.Name != "strike" {
			continue
		}
		if lines := files.Position(function.End()).Line - files.Position(function.Pos()).Line + 1; lines >= 60 {
			t.Errorf("strike is %d lines", lines)
		}
		return
	}
	t.Error("strike is not in combat.go")
}
