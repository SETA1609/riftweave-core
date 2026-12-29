package registry_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// The web app registers its page tools from a checked-in copy of the listed tools, since the
// WebAssembly core has no route that serves them (FE_S01_24).
func TestThePagesToolDefinitionsAreTheListedOnes(t *testing.T) {
	shared, err := os.ReadFile("../../../ruleset/schemas/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	listed, err := registry.Listed(shared)
	if err != nil {
		t.Fatal(err)
	}
	built, err := json.Marshal(map[string]any{"tools": listed})
	if err != nil {
		t.Fatal(err)
	}
	copied, err := os.ReadFile("../../../frontend/src/api/page-tools.json")
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal(built, &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(copied, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("frontend/src/api/page-tools.json differs from the listed tools; it should be:\n%s", built)
	}
}
