package core

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// BE_S32_07: `search` finds the contract's commands by a pattern, as every adapter can call it.

type searchMatch struct {
	Name        string         `json:"name"`
	Summary     string         `json:"summary"`
	Mutates     bool           `json:"mutates"`
	InputSchema map[string]any `json:"input_schema"`
}

type searchAnswer struct {
	Count   int           `json:"count"`
	Matches []searchMatch `json:"matches"`
}

func search(t *testing.T, input string) (searchAnswer, error) {
	t.Helper()
	output, err := open(t).Run("search", []byte(input))
	var answer searchAnswer
	if err == nil {
		if decodeError := json.Unmarshal(output, &answer); decodeError != nil {
			t.Fatal(decodeError)
		}
	}
	return answer, err
}

func TestSearchFindsAnExactCommandWithItsSchema(t *testing.T) {
	answer, err := search(t, `{"pattern":"^arena$"}`)
	if err != nil || answer.Count != 1 || len(answer.Matches) != 1 {
		t.Fatalf("answer %+v, %v", answer, err)
	}
	var match searchMatch = answer.Matches[0]
	if match.Name != "arena" || match.Summary == "" || match.Mutates {
		t.Errorf("match %+v", match)
	}
	properties, _ := match.InputSchema["properties"].(map[string]any)
	if _, ok := properties["operation"]; !ok {
		t.Errorf("schema %v", match.InputSchema)
	}
	if _, ok := match.InputSchema["$defs"]; !ok {
		t.Error("the schema does not stand alone: no $defs")
	}
}

func TestSearchListsEveryCommandForAnEmptyPattern(t *testing.T) {
	answer, err := search(t, `{"limit":50}`)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, match := range answer.Matches {
		found = append(found, match.Name)
		if match.InputSchema != nil {
			t.Errorf("%s: an empty pattern carries a schema", match.Name)
		}
	}
	if !slices.Equal(found, Commands()) || answer.Count != len(Commands()) {
		t.Errorf("found %v, commands %v", found, Commands())
	}
}

func TestSearchFindsItself(t *testing.T) {
	answer, err := search(t, `{"pattern":"^search$"}`)
	if err != nil || answer.Count != 1 {
		t.Fatalf("answer %+v, %v", answer, err)
	}
}

func TestSearchMatchesASummaryAndAnInputField(t *testing.T) {
	answer, err := search(t, `{"pattern":"playtest a fight","detail":"names"}`)
	if err != nil || answer.Count == 0 || answer.Matches[0].Name != "arena" || answer.Matches[0].InputSchema != nil {
		t.Errorf("answer %+v, %v", answer, err)
	}
}

func TestSearchRefusesABadPatternAndABadLimit(t *testing.T) {
	_, err := search(t, `{"pattern":"["}`)
	if !errors.Is(err, ErrRule) || !strings.Contains(err.Error(), "error parsing regexp") {
		t.Errorf("pattern: %v", err)
	}
	if _, err := search(t, `{"pattern":"a","limit":51}`); err == nil {
		t.Error("a limit of 51 is accepted")
	}
	if _, err := search(t, `{"pattern":"a","extra":1}`); !errors.Is(err, ErrInput) {
		t.Errorf("an unknown field: %v", err)
	}
}

func TestSearchFindsNothingWithoutAnError(t *testing.T) {
	answer, err := search(t, `{"pattern":"zzz_no_such_function"}`)
	if err != nil || answer.Count != 0 || answer.Matches == nil {
		t.Errorf("answer %+v, %v", answer, err)
	}
}
