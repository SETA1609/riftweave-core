package main

import (
	"os"
	"testing"
)

// The gate on the backend itself (QA_S24_12): no non-test function outside the allow list uses a
// string literal as a meaning, and no listed one has more than its count, or fewer than it says.
func TestTheBackendPassesTheLiteralGate(t *testing.T) {
	content, err := os.ReadFile("allow.txt")
	if err != nil {
		t.Fatal(err)
	}
	allowed, err := ParseAllowed(string(content))
	if err != nil {
		t.Fatal(err)
	}
	uses, err := FindTree("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(uses) == 0 && len(allowed) > 0 {
		t.Fatal("found no literals at all: is the root right?")
	}
	for _, problem := range Check(uses, allowed) {
		t.Error(problem)
	}
}
