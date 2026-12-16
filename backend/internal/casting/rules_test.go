package casting

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// BE_S24_08: a list of plain named functions, and a Run that is a short walk along it.

// functionNames is the name of each function of a slice of functions, without its package.
func functionNames(t *testing.T, list any) []string {
	t.Helper()
	value := reflect.ValueOf(list)
	if value.Kind() != reflect.Slice {
		t.Fatalf("%T is not a slice", list)
	}
	var names []string
	for index := 0; index < value.Len(); index++ {
		element := reflect.ValueOf(value.Index(index).Interface())
		if element.Kind() != reflect.Func {
			t.Fatalf("element %d is a %s, not a function", index, element.Kind())
		}
		full := runtime.FuncForPC(element.Pointer()).Name()
		names = append(names, full[strings.LastIndex(full, "/")+1:])
	}
	return names
}

func TestTheCastRulesAreAtLeastFourNamedFunctionsEachOnce(t *testing.T) {
	names := functionNames(t, castRules)
	if len(names) < 4 {
		t.Fatalf("%d rules: %v", len(names), names)
	}
	var seen = map[string]bool{}
	for _, name := range names {
		if strings.Contains(name, ".func") || strings.Contains(name, "-fm") {
			t.Errorf("%s is a closure or a method value, not a named function", name)
		}
		if seen[name] {
			t.Errorf("%s is twice in the list", name)
		}
		seen[name] = true
	}
}

func TestRunIsAShortWalkAlongTheRules(t *testing.T) {
	var files *token.FileSet = token.NewFileSet()
	parsed, err := parser.ParseFile(files, "casting.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Name.Name != "Run" {
			continue
		}
		if lines := files.Position(function.End()).Line - files.Position(function.Pos()).Line + 1; lines >= 60 {
			t.Errorf("Run is %d lines", lines)
		}
		return
	}
	t.Error("Run is not in casting.go")
}
