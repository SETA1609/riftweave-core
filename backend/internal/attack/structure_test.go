package attack

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// BE_S24_04: the shape of the package. The behaviour is pinned by the attack_sequence vectors
// (ruleset/tests/vectors/attack_sequence.json, run by backend/core), which must pass unchanged;
// these tests pin the structure the issue asks for, so the single long Run does not come back.

func parsePackage(t *testing.T) map[string]*ast.File {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	parsed := map[string]*ast.File{}
	fileSet := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fileSet, name, source, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed[name] = file
	}
	return parsed
}

// declLines is how many lines a function declaration spans.
func declLines(fileSet *token.FileSet, decl *ast.FuncDecl) int {
	return fileSet.Position(decl.End()).Line - fileSet.Position(decl.Pos()).Line + 1
}

func methodsOf(files map[string]*ast.File, receiver string) map[string]bool {
	found := map[string]bool{}
	for _, file := range files {
		for _, decl := range file.Decls {
			function, ok := decl.(*ast.FuncDecl)
			if !ok || function.Recv == nil || len(function.Recv.List) == 0 {
				continue
			}
			expression := function.Recv.List[0].Type
			if star, isStar := expression.(*ast.StarExpr); isStar {
				expression = star.X
			}
			if name, isName := expression.(*ast.Ident); isName && name.Name == receiver {
				found[function.Name.Name] = true
			}
		}
	}
	return found
}

func TestRunIsASetUpAndAShortLoop(t *testing.T) {
	files := parsePackage(t)
	source, err := os.ReadFile("attack.go")
	if err != nil {
		t.Fatal(err)
	}
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, "attack.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = files
	for _, decl := range parsed.Decls {
		if function, ok := decl.(*ast.FuncDecl); ok && function.Recv == nil && function.Name.Name == "Run" {
			if lines := declLines(fileSet, function); lines > 60 {
				t.Errorf("Run is %d lines; at most 60", lines)
			}
			return
		}
	}
	t.Fatal("attack.go has no Run")
}

func TestTheSequenceHasAStepForEachPartOfAStrike(t *testing.T) {
	methods := methodsOf(parsePackage(t), "sequence")
	for _, name := range []string{"retarget", "load", "roll", "strike", "after"} {
		if !methods[name] {
			t.Errorf("sequence has no method %q", name)
		}
	}
}

func TestAHandAnswersTheHandChecks(t *testing.T) {
	if methods := methodsOf(parsePackage(t), "hand"); len(methods) < 4 {
		t.Errorf("hand has %d methods (%v); at least 4 hand checks became methods", len(methods), methods)
	}
}

func TestTheActionTableHoldsEveryAction(t *testing.T) {
	files := parsePackage(t)
	file, ok := files["actions.go"]
	if !ok {
		t.Fatal("no actions.go")
	}
	entries := 0
	ast.Inspect(file, func(node ast.Node) bool {
		if spec, isSpec := node.(*ast.ValueSpec); isSpec && len(spec.Names) == 1 && spec.Names[0].Name == "actionTable" {
			for _, value := range spec.Values {
				if literal, isLiteral := value.(*ast.CompositeLit); isLiteral {
					entries = len(literal.Elts)
				}
			}
		}
		return true
	})
	if entries < 5 {
		t.Errorf("actionTable has %d entries; the attack, jab, full attack, circle cut, and opportunity make 5", entries)
	}
}

var actionName = regexp.MustCompile(`^(ActionOpportunity|ActionAttack|ActionJab|ActionFullAttack|ActionCircleCut|actionAttack)$`)

// Only Run's one lookup and the opportunity entry name an action outside the table; the 13 checks
// of which action runs are the table.
func TestNoFunctionOutsideTheTableComparesAnAction(t *testing.T) {
	uses := 0
	for name, file := range parsePackage(t) {
		if name == "actions.go" {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch typed := node.(type) {
			case *ast.SelectorExpr:
				if actionName.MatchString(typed.Sel.Name) {
					uses++
				}
			case *ast.Ident:
				if actionName.MatchString(typed.Name) {
					uses++
				}
			}
			return true
		})
	}
	// The declarations of the constants themselves count once each in attack.go.
	if uses > 8 {
		t.Errorf("%d uses of an action constant outside actions.go; at most 8 (the constants' own lines and Run's lookup)", uses)
	}
}
