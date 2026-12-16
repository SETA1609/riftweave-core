package core

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// BE_S32_09: `execute` runs a plan over the core's own commands.

type executeAnswer struct {
	Steps map[string]struct {
		Status string          `json:"status"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	} `json:"steps"`
	Waves    [][]string                 `json:"waves"`
	Returned map[string]json.RawMessage `json:"returned"`
}

func execute(t *testing.T, plan string) (executeAnswer, []byte, error) {
	t.Helper()
	output, err := open(t).Run("execute", []byte(plan))
	var answer executeAnswer
	if err == nil {
		if decodeError := json.Unmarshal(output, &answer); decodeError != nil {
			t.Fatal(decodeError)
		}
	}
	return answer, output, err
}

func TestExecuteRunsTwoCommandsAndGivesWhatEachGivesAlone(t *testing.T) {
	answer, _, err := execute(t, `{"steps":[{"id":"two","mode":"parallel","steps":[
		{"id":"wolf","call":"monster_sheet","input":{"monster":{"attributes":{"str":6,"agi":5},"level":5}}},
		{"id":"skeleton","call":"monster_sheet","input":{"monster":{"attributes":{"end":5,"agi":4},"level":1}}}]}],
		"return":["wolf"]}`)
	if err != nil {
		t.Fatal(err)
	}
	opened := open(t)
	inputs := map[string]string{"wolf": `{"monster":{"attributes":{"str":6,"agi":5},"level":5}}`, "skeleton": `{"monster":{"attributes":{"end":5,"agi":4},"level":1}}`}
	for _, key := range []string{"wolf", "skeleton"} {
		alone, aloneError := opened.Run("monster_sheet", []byte(inputs[key]))
		if aloneError != nil {
			t.Fatal(aloneError)
		}
		got := answer.Steps[key]
		if got.Status != "done" || !jsonEqualBytes(got.Result, alone) {
			t.Errorf("%s: status %q, result %s; alone %s", key, got.Status, got.Result, alone)
		}
	}
	if len(answer.Waves) != 1 || len(answer.Waves[0]) != 2 {
		t.Errorf("waves %v, want one wave of both", answer.Waves)
	}
	if len(answer.Returned) != 1 || answer.Returned["wolf"] == nil {
		t.Errorf("returned %v", answer.Returned)
	}
}

func jsonEqualBytes(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	ax, _ := json.Marshal(x)
	by, _ := json.Marshal(y)
	return string(ax) == string(by)
}

func TestExecuteFailsAStepWhoseCommandRefusesAndRunsTheRest(t *testing.T) {
	answer, _, err := execute(t, `{"steps":[
		{"id":"bad","call":"monster_sheet","input":{"monster":{"attributes":{"str":6},"level":5},"read_skills":["no_such_skill"]}},
		{"id":"after","call":"monster_sheet","input":{"monster":{"attributes":{"str":6,"agi":5},"level":5}},"needs":["bad"]},
		{"id":"good","call":"monster_sheet","input":{"monster":{"attributes":{"str":6,"agi":5},"level":5}}}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if answer.Steps["bad"].Status != "failed" || answer.Steps["bad"].Error == "" {
		t.Errorf("bad %+v", answer.Steps["bad"])
	}
	if answer.Steps["after"].Status != "skipped" || answer.Steps["good"].Status != "done" {
		t.Errorf("after %+v, good %+v", answer.Steps["after"], answer.Steps["good"])
	}
}

func TestExecuteRefusesAPlanBeforeAnyCallWithThePlansWords(t *testing.T) {
	_, output, err := execute(t, `{"steps":[{"id":"a","call":"nope"}]}`)
	if !errors.Is(err, ErrRule) || !strings.Contains(string(output), `step \"a\" calls \"nope\", which is not a function`) {
		t.Errorf("err %v, output %s", err, output)
	}
}

func TestExecuteCannotCallItself(t *testing.T) {
	_, output, err := execute(t, `{"steps":[{"id":"a","call":"execute","input":{"steps":[]}}]}`)
	var refusal struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(output, &refusal)
	if !errors.Is(err, ErrRule) || !strings.Contains(refusal.Error, `"execute", which is not a function`) {
		t.Errorf("err %v, output %s", err, output)
	}
}

func TestExecuteDryRunAnswersWavesOnly(t *testing.T) {
	answer, output, err := execute(t, `{"dry_run":true,"steps":[
		{"id":"a","call":"monster_sheet","input":{"monster":{"attributes":{"str":6,"agi":5},"level":5}}},
		{"id":"b","call":"monster_sheet","input":{"monster":{"attributes":{"str":6,"agi":5},"level":5}},"needs":["a"]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(answer.Steps) != 0 || len(answer.Waves) != 2 {
		t.Errorf("answer %s", output)
	}
}

func TestExecuteTwiceGivesTheSameBytes(t *testing.T) {
	plan := `{"steps":[
		{"id":"a","call":"monster_sheet","input":{"monster":{"attributes":{"str":6,"agi":5},"level":5}}},
		{"id":"b","call":"monster_sheet","input":{"monster":{"attributes":{"end":5,"agi":4},"level":1}}}],"return":["b","a"]}`
	_, first, err := execute(t, plan)
	if err != nil {
		t.Fatal(err)
	}
	_, second, _ := execute(t, plan)
	if string(first) != string(second) {
		t.Errorf("runs differ:\n%s\n%s", first, second)
	}
}
