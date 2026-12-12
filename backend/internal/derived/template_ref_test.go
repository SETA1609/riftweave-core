package derived

import (
	"encoding/json"
	"testing"
)

// A saved character that holds a template by its old ref (core:character_template/<key>) is read
// as the new one and written as the new one (BE_S20_14).
func TestAHeldTemplateByItsOldRefReadsAsTheNewOne(t *testing.T) {
	var held []HeldTemplate
	if err := json.Unmarshal([]byte(`[{"template":"core:character_template/revenant","how":"granted"},{"template":"core:template/ghoul","how":"outside_rules"}]`), &held); err != nil {
		t.Fatal(err)
	}
	if held[0].Template != "core:template/revenant" || held[1].Template != "core:template/ghoul" {
		t.Fatalf("refs read as %q and %q", held[0].Template, held[1].Template)
	}
	written, err := json.Marshal(held[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != `{"template":"core:template/revenant","how":"granted"}` {
		t.Fatalf("written as %s", written)
	}
}
