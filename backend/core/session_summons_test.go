package core

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The summon records of a session (DE_S06_07, docs/core/casting.md#the-summon-record): the same
// file as ruleset/scripts/test_summon_session.py, through the `session` command.

type summonFixture struct {
	Session map[string]any `json:"session"`
	Refused []struct {
		Name    string `json:"name"`
		Summons []any  `json:"summons"`
		Error   string `json:"error"`
	} `json:"refused"`
}

func readSummonFixture(t *testing.T) summonFixture {
	t.Helper()
	content := readJSON(t, filepath.Join(repo, "ruleset", "tests", "fixtures", "summon_session.json"))
	encoded, _ := json.Marshal(content)
	var fixture summonFixture
	if err := json.Unmarshal(encoded, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func logCall(opened *Core, session map[string]any) (map[string]any, error) {
	encoded, _ := json.Marshal(map[string]any{"operation": "log", "session": session})
	body, err := opened.Run("session", encoded)
	var answer map[string]any
	if body != nil {
		_ = json.Unmarshal(body, &answer)
	}
	return answer, err
}

func TestASessionWithTwoSummonsAndAMinionRoundTrips(t *testing.T) {
	fixture := readSummonFixture(t)
	answer, err := logCall(open(t), fixture.Session)
	if err != nil {
		t.Fatalf("log: %v: %v", err, answer)
	}
	if !reflect.DeepEqual(answer["session"], fixture.Session) {
		t.Errorf("the session came back changed:\n got %v\nwant %v", answer["session"], fixture.Session)
	}
	if got := len(answer["session"].(map[string]any)["summons"].([]any)); got != 3 {
		t.Errorf("summons = %d, want 3", got)
	}
}

func TestARecordThatIsNotWellFormedIsRefusedWithWords(t *testing.T) {
	fixture := readSummonFixture(t)
	for _, refused := range fixture.Refused {
		t.Run(refused.Name, func(t *testing.T) {
			session := map[string]any{}
			for key, value := range fixture.Session {
				session[key] = value
			}
			session["summons"] = refused.Summons
			answer, err := logCall(open(t), session)
			if err == nil {
				t.Fatalf("the session was accepted: %v", answer)
			}
			if !strings.Contains(err.Error()+" "+asText(answer), refused.Error) {
				t.Errorf("the refusal %q (%v) lacks %q", err, answer, refused.Error)
			}
		})
	}
}

func asText(answer map[string]any) string {
	encoded, _ := json.Marshal(answer)
	return string(encoded)
}

func TestARecordsOwnerMayBeAnArenaFighter(t *testing.T) {
	fixture := readSummonFixture(t)
	started := arenaCall(t, map[string]any{"operation": "start", "seed": 3, "combatants": []any{
		arenaFighter("fencer", "party", 12, "manual"), arenaFighter("bandit", "foes", 9, "manual")}})
	session := map[string]any{}
	for key, value := range fixture.Session {
		session[key] = value
	}
	session["arena"] = started["arena"]
	session["party"] = []any{}
	record := map[string]any{}
	for key, value := range fixture.Session["summons"].([]any)[0].(map[string]any) {
		record[key] = value
	}
	record["owner"], record["id"] = "fencer", "fencer-elemental-1"
	session["summons"] = []any{record}
	if answer, err := logCall(open(t), session); err != nil {
		t.Fatalf("an arena fighter owns a record: %v: %v", err, answer)
	}
	record["owner"], record["id"] = "bandit-2", "bandit-2-elemental-1"
	if _, err := logCall(open(t), session); err == nil || !strings.Contains(err.Error(), `owner "bandit-2" is not a fighter of this session`) {
		t.Errorf("an owner that is nobody: %v", err)
	}
}

func TestAnArenaFighterCarriesItsOwnerAndKind(t *testing.T) {
	wolf := arenaFighter("wolf", "party", 7, "manual")
	wolf["owner"], wolf["kind"] = "fencer", "summon"
	started := arenaCall(t, map[string]any{"operation": "start", "seed": 3, "combatants": []any{
		arenaFighter("fencer", "party", 12, "manual"), arenaFighter("bandit", "foes", 9, "manual"), wolf}})
	var found map[string]any
	for _, each := range started["arena"].(map[string]any)["combatants"].([]any) {
		if each.(map[string]any)["id"] == "wolf" {
			found = each.(map[string]any)
		}
	}
	if found == nil || found["owner"] != "fencer" || found["kind"] != "summon" {
		t.Errorf("the wolf in the state: %v", found)
	}
}
