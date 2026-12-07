// Command literals is the string literal gate (QA_S24_12, story S24): a string that means
// something to the code is a named constant (AGENTS.md#code-dispatch-and-string-literals), so no
// non-test function compares a value with a string literal, switches on one, or looks one up in a
// slice. A function over it is listed in allow.txt with its count; the count may not grow, and the
// line goes when the function has none (docs/backend/README.md#checks).
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Use is one string literal used as a meaning: where, in which function, how, and the value.
type Use struct {
	File     string
	Function string
	Line     int
	Kind     Kind
	Value    string
}

// Kind is how a literal is used.
type Kind string

// The uses the gate counts.
const (
	KindCompare  Kind = "compare"
	KindCase     Kind = "case"
	KindContains Kind = "contains"
)

// skipped are the directories the gate does not read: the frozen terminal app, which story S23
// deletes, and the tools themselves.
var skipped = []string{"cmd/riftweave/play", "tools"}

// lookups are the slices functions whose second argument is a value looked up in the first.
var lookups = []string{"Contains", "Index"}

// Find lists the uses in one file's source; file is the path written into each use.
func Find(file string, source []byte) ([]Use, error) {
	var fileSet *token.FileSet = token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, file, source, 0)
	if err != nil {
		return nil, err
	}
	var uses []Use
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Body == nil {
			continue
		}
		var name string = functionName(function)
		ast.Inspect(function.Body, func(node ast.Node) bool {
			for _, found := range usesIn(node) {
				uses = append(uses, Use{File: file, Function: name, Line: fileSet.Position(found.lit.Pos()).Line, Kind: found.kind, Value: found.value})
			}
			return true
		})
	}
	return uses, nil
}

type found struct {
	lit   *ast.BasicLit
	kind  Kind
	value string
}

// usesIn is the literals one node uses as a meaning.
func usesIn(node ast.Node) []found {
	switch typed := node.(type) {
	case *ast.BinaryExpr:
		if typed.Op != token.EQL && typed.Op != token.NEQ {
			return nil
		}
		return meaningful(KindCompare, typed.X, typed.Y)
	case *ast.CaseClause:
		return meaningful(KindCase, typed.List...)
	case *ast.CallExpr:
		selector, ok := typed.Fun.(*ast.SelectorExpr)
		if !ok || len(typed.Args) != 2 || !slices.Contains(lookups, selector.Sel.Name) {
			return nil
		}
		if pkg, ok := selector.X.(*ast.Ident); !ok || pkg.Name != "slices" {
			return nil
		}
		return meaningful(KindContains, typed.Args[1])
	}
	return nil
}

// meaningful is the non-empty string literals among the expressions: the empty string tests for
// absence and means nothing more.
func meaningful(kind Kind, expressions ...ast.Expr) []found {
	var out []found
	for _, expression := range expressions {
		lit, ok := expression.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		value, err := strconv.Unquote(lit.Value)
		if err != nil || value == "" {
			continue
		}
		out = append(out, found{lit: lit, kind: kind, value: value})
	}
	return out
}

// functionName is Receiver.Method for a method, the name for a function.
func functionName(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) == 0 {
		return function.Name.Name
	}
	var receiver ast.Expr = function.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}
	if index, ok := receiver.(*ast.IndexExpr); ok {
		receiver = index.X
	}
	if ident, ok := receiver.(*ast.Ident); ok {
		return ident.Name + "." + function.Name.Name
	}
	return function.Name.Name
}

// FindTree lists the uses in every non-test Go file under root, but the skipped directories.
func FindTree(root string) ([]Use, error) {
	var uses []Use
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if slices.Contains(skipped, relative) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(relative, ".go") || strings.HasSuffix(relative, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		found, err := Find(relative, source)
		uses = append(uses, found...)
		return err
	})
	return uses, err
}

// Counts is the number of uses per function, keyed "file function".
type Counts map[string]int

// Count groups uses by function.
func Count(uses []Use) Counts {
	var counts Counts = Counts{}
	for _, use := range uses {
		counts[use.File+" "+use.Function]++
	}
	return counts
}

// Check is every problem: a function with uses that is not allowed, or more than allowed; an
// allowed function with fewer uses than listed (lower the line) or none (remove it).
func Check(uses []Use, allowed Counts) []string {
	var counts Counts = Count(uses)
	var problems []string
	var grown map[string]bool = map[string]bool{}
	for _, use := range uses {
		key := use.File + " " + use.Function
		limit, listed := allowed[key]
		if !listed {
			problems = append(problems, fmt.Sprintf("%s:%d %s: the string literal %q (%s) is a meaning: use a named constant", use.File, use.Line, use.Function, use.Value, use.Kind))
		} else if counts[key] > limit && !grown[key] {
			grown[key] = true
			problems = append(problems, fmt.Sprintf("%s:%d %s: %d string literals, the allow list says %d: use named constants", use.File, use.Line, use.Function, counts[key], limit))
		}
	}
	for key, limit := range allowed {
		switch count := counts[key]; {
		case count == 0:
			problems = append(problems, fmt.Sprintf("%s: no string literals left: remove it from allow.txt", key))
		case count < limit:
			problems = append(problems, fmt.Sprintf("%s: %d string literals, the allow list says %d: lower it in allow.txt", key, count, limit))
		}
	}
	slices.Sort(problems)
	return slices.Compact(problems)
}

// ParseAllowed reads allow.txt: "file function count" per line, # comments.
func ParseAllowed(content string) (Counts, error) {
	var allowed Counts = Counts{}
	for number, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("allow.txt line %d: want file, function, count", number+1)
		}
		count, err := strconv.Atoi(fields[2])
		if err != nil || count < 1 {
			return nil, fmt.Errorf("allow.txt line %d: count %q", number+1, fields[2])
		}
		allowed[fields[0]+" "+fields[1]] = count
	}
	return allowed, nil
}

// Lines is the allow list for uses: one sorted line per function.
func Lines(uses []Use) []string {
	var lines []string
	for key, count := range Count(uses) {
		lines = append(lines, fmt.Sprintf("%s %d", key, count))
	}
	slices.Sort(lines)
	return lines
}

func main() {
	list := flag.Bool("list", false, "print every function with string literals as allow.txt lines")
	root := flag.String("root", ".", "the backend directory")
	allowFile := flag.String("allow", "tools/literals/allow.txt", "the allow list")
	flag.Parse()
	uses, err := FindTree(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *list {
		for _, line := range Lines(uses) {
			fmt.Println(line)
		}
		return
	}
	content, err := os.ReadFile(*allowFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	allowed, err := ParseAllowed(string(content))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	problems := Check(uses, allowed)
	for _, problem := range problems {
		fmt.Println(problem)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}
