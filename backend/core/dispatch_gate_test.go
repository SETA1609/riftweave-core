package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// BE_S24_06: a function that picks a handler by a name does it from a map, not a switch or an else-if chain.
var dispatchFunctions = []struct{ file, function string }{
	{"../cmd/riftweave/main.go", "run"},
	{"../cmd/riftweave/main.go", "command"},
	{"../cmd/riftweave/characters.go", "charactersCommand"},
	{"../cmd/riftweave-server/main.go", "ServeHTTP"},
	{"../internal/progression/progression.go", "Run"},
	{"../internal/rest/rest.go", "Run"},
	{"dev.go", "applyDev"},
}

func TestTheNamedFunctionsPickNoHandlerWithASwitchOrAnElseIfChain(t *testing.T) {
	for _, entry := range dispatchFunctions {
		var files *token.FileSet = token.NewFileSet()
		parsed, err := parser.ParseFile(files, entry.file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		var found bool
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Name.Name != entry.function {
				continue
			}
			found = true
			ast.Inspect(function.Body, func(node ast.Node) bool {
				switch statement := node.(type) {
				case *ast.SwitchStmt, *ast.TypeSwitchStmt:
					t.Errorf("%s %s: a switch at %s", entry.file, entry.function, files.Position(statement.Pos()))
				case *ast.IfStmt:
					if _, chained := statement.Else.(*ast.IfStmt); chained {
						t.Errorf("%s %s: an else-if at %s", entry.file, entry.function, files.Position(statement.Pos()))
					}
				}
				return true
			})
		}
		if !found {
			t.Errorf("%s has no function %s", entry.file, entry.function)
		}
	}
}

func TestProgressionRunAndCharactersCommandLeaveTheAllowList(t *testing.T) {
	content, err := os.ReadFile("../tools/literals/allow.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(content), "\n") {
		if strings.HasPrefix(line, "internal/progression/progression.go Run ") || strings.Contains(line, " charactersCommand ") {
			t.Errorf("still on the allow list: %s", line)
		}
	}
}
