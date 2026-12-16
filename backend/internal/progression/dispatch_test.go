package progression

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// BE_S24_06: an unknown operation is answered from the table's keys, so the error lists what exists.
func TestAnUnknownOperationNamesTheOnesThatExist(t *testing.T) {
	ruleset, err := data.Load(os.DirFS("../../../ruleset/data"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = Run(ruleset, Input{Operation: "nope"})
	var notDefined *data.NotDefinedError
	if !errors.As(err, &notDefined) || notDefined.Key != "nope" {
		t.Fatalf("error %v", err)
	}
	for _, name := range []string{"xp", "level", "level_up", "spend", "point_buy", "read_skill", "take_perk"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("the error does not list %s: %v", name, err)
		}
	}
}
