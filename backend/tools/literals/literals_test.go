package main

import (
	"slices"
	"strings"
	"testing"
)

const sample = `package sample

import "slices"

type Hand string

const HandMain Hand = "main"

func pick(hand string, kinds []string) int {
	if hand == "main" {
		return 1
	}
	if hand != "off" && hand != "" {
		return 2
	}
	switch hand {
	case "empty", "two_handed":
		return 3
	case string(HandMain):
		return 4
	}
	if slices.Contains(kinds, "bow") || slices.Index(kinds, "gun") > 0 {
		return 5
	}
	return 0
}

func (state *machine) step(err error) string {
	if err != nil {
		return "no step: " + err.Error()
	}
	if strings.HasPrefix(state.name, "core:") {
		return state.name
	}
	return map[string]string{"main": "a"}["main"]
}
`

// Every compare, case, and lookup is found, in its function; the empty string, a message, a map
// key, a prefix, and a constant are not.
func TestFindNamesEveryLiteralUsedAsAMeaning(t *testing.T) {
	uses, err := Find("sample.go", []byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, use := range uses {
		got = append(got, use.Function+" "+string(use.Kind)+" "+use.Value)
	}
	want := []string{
		"pick compare main",
		"pick compare off",
		"pick case empty",
		"pick case two_handed",
		"pick contains bow",
		"pick contains gun",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("uses:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if uses[0].Line != 10 || uses[0].File != "sample.go" {
		t.Errorf("first use at %s:%d, want sample.go:10", uses[0].File, uses[0].Line)
	}
}

// A method is named with its receiver.
func TestAMethodIsNamedWithItsReceiver(t *testing.T) {
	uses, err := Find("m.go", []byte("package m\n\nfunc (m *Model) Update(key string) bool { return key == \"q\" }\n"))
	if err != nil || len(uses) != 1 || uses[0].Function != "Model.Update" {
		t.Fatalf("uses %v, err %v; want one in Model.Update", uses, err)
	}
}

// The allow list: an unlisted function with a literal, a grown count, a stale count, and a line at
// zero are each a problem; a function at its count is not.
func TestCheckKeepsTheListShrinking(t *testing.T) {
	uses, err := Find("sample.go", []byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		allow string
		want  []string
	}{
		{"listed at its count", "sample.go pick 6\n", nil},
		{"not listed", "", []string{`sample.go:10 pick: the string literal "main" (compare) is a meaning: use a named constant`}},
		{"grown", "sample.go pick 5\n", []string{`pick: 6 string literals, the allow list says 5`}},
		{"lower it", "sample.go pick 7\n", []string{`sample.go pick: 6 string literals, the allow list says 7: lower it in allow.txt`}},
		{"remove it", "sample.go pick 6\nsample.go gone 2\n", []string{`sample.go gone: no string literals left: remove it from allow.txt`}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			allowed, err := ParseAllowed("# a comment\n" + test.allow)
			if err != nil {
				t.Fatal(err)
			}
			problems := Check(uses, allowed)
			if test.want == nil {
				if len(problems) > 0 {
					t.Fatalf("problems: %v", problems)
				}
				return
			}
			for _, want := range test.want {
				if !slices.ContainsFunc(problems, func(problem string) bool { return strings.Contains(problem, want) }) {
					t.Errorf("no problem with %q in %v", want, problems)
				}
			}
		})
	}
}

// A malformed line is an error, not a silent pass.
func TestParseAllowedRefusesABadLine(t *testing.T) {
	for _, line := range []string{"sample.go pick", "sample.go pick none", "sample.go pick 0"} {
		if _, err := ParseAllowed(line); err == nil {
			t.Errorf("%q: no error", line)
		}
	}
}

// -list writes one sorted line per function: file, function, count.
func TestLinesAreTheAllowList(t *testing.T) {
	uses, err := Find("sample.go", []byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if got := Lines(uses); !slices.Equal(got, []string{"sample.go pick 6"}) {
		t.Fatalf("lines %v", got)
	}
}
