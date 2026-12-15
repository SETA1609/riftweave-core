package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// BE_S24_09: a helper the binaries share has one definition, wherever it lives. A function counts under its
// name read without case, so `rulesetDirectory` moved to an exported `RulesetDirectory` is still one.
var sharedHelpers = []string{"rulesetDirectory", "retarget", "moduleRows"}

func TestEachSharedHelperHasOneDefinition(t *testing.T) {
	var found = map[string][]string{}
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "node_modules" || entry.Name() == ".git") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		var files *token.FileSet = token.NewFileSet()
		parsed, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil {
				continue
			}
			for _, helper := range sharedHelpers {
				if strings.EqualFold(function.Name.Name, helper) {
					found[helper] = append(found[helper], files.Position(function.Pos()).String())
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, helper := range sharedHelpers {
		if len(found[helper]) != 1 {
			t.Errorf("%s is defined %d times: %v", helper, len(found[helper]), found[helper])
		}
	}
}
