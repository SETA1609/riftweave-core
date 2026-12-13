package stored

import (
	"encoding/json"
	"strings"
	"testing"
)

// A stored actor names the race and the background it was made with (BE_S25_14), and a character
// made before has neither, so its JSON leaves them out.
func TestAnActorKeepsItsRaceAndBackgroundThroughJSON(t *testing.T) {
	const written = `{"attributes":{"str":5},"level":1,"xp":0,"skills":{},"tags":[],"growth":{"hp":0,"mp":0,"sp":0},` +
		`"resources":{"hp":1,"mp":1,"sp":1,"ap":3},"conditions":[],"modifiers":[],"flags":[],"inventory":[],"equipped":{},` +
		`"race":"core:race/hill_dwarf","background":"core:background/scout"}`
	var actor Actor
	if err := json.Unmarshal([]byte(written), &actor); err != nil {
		t.Fatalf("an actor with both fields reads: %v", err)
	}
	if actor.Race != "core:race/hill_dwarf" || actor.Background != "core:background/scout" {
		t.Fatalf("race %q background %q", actor.Race, actor.Background)
	}
	again, err := json.Marshal(actor)
	if err != nil || !strings.Contains(string(again), `"race":"core:race/hill_dwarf"`) || !strings.Contains(string(again), `"background":"core:background/scout"`) {
		t.Fatalf("both come back out: %s %v", again, err)
	}
}

func TestAnActorMadeBeforeHasNeitherAndWritesNeither(t *testing.T) {
	var actor Actor
	if err := json.Unmarshal([]byte(`{"attributes":{"str":5},"level":1,"xp":0}`), &actor); err != nil {
		t.Fatal(err)
	}
	if actor.Race != "" || actor.Background != "" {
		t.Fatalf("an old actor has no profile: %q %q", actor.Race, actor.Background)
	}
	written, _ := json.Marshal(actor)
	if strings.Contains(string(written), `"race"`) || strings.Contains(string(written), `"background"`) {
		t.Fatalf("neither is written when empty: %s", written)
	}
}
