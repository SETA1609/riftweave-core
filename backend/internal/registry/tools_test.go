package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sharedSchema(t *testing.T) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "ruleset", "schemas", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestListedAreSearchThenExecute(t *testing.T) {
	listed, err := Listed(sharedSchema(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 || listed[0].Name != "search" || listed[1].Name != "execute" {
		t.Fatalf("listed %+v", listed)
	}
	for _, each := range listed {
		if each.Description == "" || each.InputSchema == nil {
			t.Errorf("%s: description %q, schema %v", each.Name, each.Description, each.InputSchema)
		}
	}
}

func TestEachListedToolStaysUnderAKilobyteWithItsSchema(t *testing.T) {
	listed, err := Listed(sharedSchema(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, each := range listed {
		encoded, _ := json.Marshal(each)
		if len(encoded) >= 1024 {
			t.Errorf("%s is %d bytes", each.Name, len(encoded))
		}
	}
}

func TestSearchIsReadOnlyAndExecuteIsConsequential(t *testing.T) {
	listed, err := Listed(sharedSchema(t))
	if err != nil || len(listed) != 2 {
		t.Fatalf("%v %v", listed, err)
	}
	if !listed[0].Annotations.ReadOnlyHint || listed[0].Annotations.ConsequentialHint {
		t.Errorf("search: %+v", listed[0].Annotations)
	}
	if listed[1].Annotations.ReadOnlyHint || !listed[1].Annotations.ConsequentialHint {
		t.Errorf("execute can run a plan that changes a saved game: %+v", listed[1].Annotations)
	}
}

func TestTheListedSchemasStandAloneAndTheDescriptionsTeachTheLoop(t *testing.T) {
	listed, err := Listed(sharedSchema(t))
	if err != nil || len(listed) != 2 {
		t.Fatalf("%v %v", listed, err)
	}
	for _, each := range listed {
		encoded, _ := json.Marshal(each.InputSchema)
		if strings.Contains(string(encoded), `"$ref":"common.json`) || strings.Contains(string(encoded), `"$ref":"../`) {
			t.Errorf("%s points outside itself: %s", each.Name, encoded)
		}
	}
	if !strings.Contains(listed[0].Description, "regular expression") || !strings.Contains(listed[1].Description, "plan") {
		t.Errorf("descriptions: %q / %q", listed[0].Description, listed[1].Description)
	}
}
