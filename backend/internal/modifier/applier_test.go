package modifier

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var policies OriginPolicies = OriginPolicies{"core:origin/perk": false, "core:origin/gear": true}

func mod(target string, operation Operation, value float64, source string) Modifier {
	return Modifier{Target: target, Operation: operation, Value: value, Source: source, Origin: "core:origin/perk"}
}

func TestToEqualsValueOverTheTargetsModifiers(t *testing.T) {
	var mods []Modifier = []Modifier{
		mod("evasion", Add, 5, "a"), mod("evasion", Add, 3, "b"), mod("evasion", Multiply, 2, "c"),
		mod("other", Add, 100, "d"), mod("cone", Set, 4, "e"),
	}
	for _, target := range []string{"evasion", "other", "cone", "absent"} {
		for _, base := range []int64{0, 7, 50} {
			want, err := Value(base, Target(mods, target), policies, 0, nil)
			if err != nil {
				t.Fatal(err)
			}
			var apply *Applier = On(mods, policies)
			if got := apply.To(target, base); got != want || apply.Err() != nil {
				t.Errorf("%s from %d: %d, want %d (%v)", target, base, got, want, apply.Err())
			}
		}
	}
}

func TestToWithNoModifiersGivesTheBase(t *testing.T) {
	if got := On(nil, nil).To("anything", 9); got != 9 {
		t.Errorf("got %d", got)
	}
}

func TestOneApplierAnswersManyTargets(t *testing.T) {
	var apply *Applier = On([]Modifier{mod("a", Add, 1, "x"), mod("b", Add, 10, "x")}, policies)
	if a, b := apply.To("a", 0), apply.To("b", 0); a != 1 || b != 10 || apply.Err() != nil {
		t.Errorf("a %d, b %d, %v", a, b, apply.Err())
	}
}

func TestTheFirstErrorIsKeptAndLaterCallsReturnTheirBase(t *testing.T) {
	var broken Modifier = Modifier{Target: "a", Operation: Add, Value: 1, Source: "x", Origin: "core:origin/unknown"}
	var apply *Applier = On([]Modifier{broken, mod("b", Add, 10, "x")}, policies)
	if got := apply.To("a", 5); got != 5 {
		t.Errorf("after an error, got %d", got)
	}
	first := apply.Err()
	if first == nil || !strings.Contains(first.Error(), "core:origin/unknown") {
		t.Fatalf("error %v", first)
	}
	if got := apply.To("b", 2); got != 2 {
		t.Errorf("later call returned %d, want its base 2", got)
	}
	if apply.Err() != first {
		t.Errorf("the error changed: %v", apply.Err())
	}
}

func TestHasIsTrueForALiveGrantOnly(t *testing.T) {
	var mods []Modifier = []Modifier{
		{Target: "scissor_cut", Operation: Grant, Source: "perk"},
		{Target: "pending", Operation: Grant, Source: "x", Duration: "turns", Turns: 0},
		{Target: "summoned", Operation: Grant, Source: "y", Duration: "while_summoning"},
		mod("evasion", Add, 1, "z"),
	}
	var apply *Applier = On(mods, policies)
	if !apply.Has("scissor_cut") {
		t.Error("a live grant is not seen")
	}
	for _, flag := range []string{"pending", "summoned", "evasion", "nothing"} {
		if apply.Has(flag) {
			t.Errorf("%s is not a live grant", flag)
		}
	}
	if apply.Has("scissor_cut") != true || apply.Err() != nil {
		t.Error("asking twice changed the answer")
	}
}

func TestHasAgreesWithFlags(t *testing.T) {
	var mods []Modifier = []Modifier{{Target: "b", Operation: Grant, Source: "1"}, {Target: "a", Operation: Grant, Source: "2"}, {Target: "c", Operation: Add, Value: 1, Source: "3"}}
	var apply *Applier = On(mods, policies)
	for _, flag := range Flags(mods, 0, nil) {
		if !apply.Has(flag) {
			t.Errorf("Flags names %s, Has does not", flag)
		}
	}
}

// The issue's last line: no modifier.Value(..., modifier.Target(...)) pair is left outside this package.
func TestNoValueTargetPairIsLeftOutsideThePackage(t *testing.T) {
	var found []string
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "modifier" || entry.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var files *token.FileSet = token.NewFileSet()
		parsed, err := parser.ParseFile(files, path, source, 0)
		if err != nil {
			return err
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || !isSelector(call.Fun, "modifier", "Value") || len(call.Args) < 2 {
				return true
			}
			if inner, ok := call.Args[1].(*ast.CallExpr); ok && isSelector(inner.Fun, "modifier", "Target") {
				found = append(found, files.Position(call.Pos()).String())
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Errorf("%d pairs left:\n%s", len(found), strings.Join(found, "\n"))
	}
}

func isSelector(expression ast.Expr, pkg, name string) bool {
	selector, ok := expression.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != name {
		return false
	}
	identifier, ok := selector.X.(*ast.Ident)
	return ok && identifier.Name == pkg
}
