package plan

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// BE_S32_09: the executor, run against fake functions. Nothing here knows a rule of the game.

// fake is a table of functions by name, and a record of every call made.
type fake struct {
	mutex sync.Mutex
	calls []string
	runs  map[string]func(ctx context.Context, input json.RawMessage) (json.RawMessage, error)
}

func (f *fake) caller() Caller {
	return func(ctx context.Context, name string, input json.RawMessage) (json.RawMessage, error) {
		f.mutex.Lock()
		f.calls = append(f.calls, name)
		run, ok := f.runs[name]
		f.mutex.Unlock()
		if !ok {
			return nil, fmt.Errorf("no function %q", name)
		}
		return run(ctx, input)
	}
}

func (f *fake) functions() map[string]Function {
	table := map[string]Function{}
	for name := range f.runs {
		table[name] = Function{}
	}
	return table
}

func constant(result string) func(context.Context, json.RawMessage) (json.RawMessage, error) {
	return func(context.Context, json.RawMessage) (json.RawMessage, error) { return json.RawMessage(result), nil }
}

func echo(_ context.Context, input json.RawMessage) (json.RawMessage, error) {
	return json.RawMessage(fmt.Sprintf(`{"echo":%s}`, input)), nil
}

func failing(message string) func(context.Context, json.RawMessage) (json.RawMessage, error) {
	return func(context.Context, json.RawMessage) (json.RawMessage, error) { return nil, fmt.Errorf("%s", message) }
}

func run(t *testing.T, f *fake, plan string, limits Limits) (Outcome, map[string]any) {
	t.Helper()
	outcome, err := Run(context.Background(), []byte(plan), f.functions(), f.caller(), limits)
	if err != nil {
		t.Fatalf("Run refused the plan: %v", err)
	}
	encoded, err := json.Marshal(outcome)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	return outcome, decoded
}

func step(t *testing.T, decoded map[string]any, id string) map[string]any {
	t.Helper()
	steps, _ := decoded["steps"].(map[string]any)
	found, ok := steps[id].(map[string]any)
	if !ok {
		t.Fatalf("no step %q in %v", id, decoded)
	}
	return found
}

func TestARefPassesAResultOnAndTheWavesFollowTheEdge(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"creation": constant(`{"actor":{"level":1,"attributes":{"str":5}}}`),
		"derived":  echo,
	}}
	_, decoded := run(t, f, `{"steps":[
		{"id":"made","call":"creation","input":{"operation":"finish"}},
		{"id":"sheet","call":"derived","input":{"actor":{"$ref":"made.result.actor"},"keep":1}}],
		"return":["sheet"]}`, Limits{})
	want := `{"echo":{"actor":{"level":1,"attributes":{"str":5}},"keep":1}}`
	got, _ := json.Marshal(step(t, decoded, "sheet")["result"])
	if !jsonEqual(string(got), want) {
		t.Errorf("sheet result %s, want %s", got, want)
	}
	if waves, _ := json.Marshal(decoded["waves"]); string(waves) != `[["made"],["sheet"]]` {
		t.Errorf("waves %s", waves)
	}
	returned, _ := decoded["returned"].(map[string]any)
	if len(returned) != 1 || returned["sheet"] == nil {
		t.Errorf("returned %v, want only sheet", decoded["returned"])
	}
	if step(t, decoded, "made")["status"] != "done" {
		t.Errorf("made %v", step(t, decoded, "made"))
	}
}

func jsonEqual(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	ax, _ := json.Marshal(x)
	by, _ := json.Marshal(y)
	return bytes.Equal(ax, by)
}

func TestARefReadsAnArrayByIndex(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"list": constant(`{"items":[{"n":10},{"n":20}]}`), "use": echo,
	}}
	_, decoded := run(t, f, `{"steps":[
		{"id":"a","call":"list"},
		{"id":"b","call":"use","input":{"second":{"$ref":"a.result.items.1.n"},"all":{"$ref":"a.result"}}}]}`, Limits{})
	got, _ := json.Marshal(step(t, decoded, "b")["result"])
	if !jsonEqual(string(got), `{"echo":{"second":20,"all":{"items":[{"n":10},{"n":20}]}}}`) {
		t.Errorf("b result %s", got)
	}
}

func TestAPathThatFindsNothingFailsTheStepWithThePath(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"make": constant(`{"actor":{}}`), "use": echo,
	}}
	_, decoded := run(t, f, `{"steps":[
		{"id":"a","call":"make"},
		{"id":"b","call":"use","input":{"x":{"$ref":"a.result.nope.deeper"}}}]}`, Limits{})
	failed := step(t, decoded, "b")
	if failed["status"] != "failed" || !strings.Contains(fmt.Sprint(failed["error"]), "a.result.nope.deeper") {
		t.Errorf("b %v: want failed, with the path in the error", failed)
	}
	for _, name := range f.calls {
		if name == "use" {
			t.Error("use was called though its input did not resolve")
		}
	}
}

func TestStepsAreListedInPlanOrderWhateverOrderTheyFinish(t *testing.T) {
	slow := func(delay time.Duration) func(context.Context, json.RawMessage) (json.RawMessage, error) {
		return func(context.Context, json.RawMessage) (json.RawMessage, error) {
			time.Sleep(delay)
			return json.RawMessage(`{}`), nil
		}
	}
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"slow": slow(60 * time.Millisecond), "mid": slow(30 * time.Millisecond), "fast": slow(0),
	}}
	outcome, _ := run(t, f, `{"steps":[
		{"id":"first","call":"slow"},{"id":"second","call":"mid"},{"id":"third","call":"fast"}],
		"return":["third","first"]}`, Limits{})
	encoded, _ := json.Marshal(outcome)
	text := string(encoded)
	if !(strings.Index(text, `"first"`) < strings.Index(text, `"second"`) && strings.Index(text, `"second"`) < strings.Index(text, `"third"`)) {
		t.Errorf("steps not in plan order: %s", text)
	}
	if !strings.Contains(text, `"returned":{"third":{},"first":{}}`) {
		t.Errorf("returned follows the plan's return order: %s", text)
	}
}

func TestAWaveRunsTogetherAndNeverMoreThanTheWorkers(t *testing.T) {
	var running, peak atomic.Int64
	gate := func(context.Context, json.RawMessage) (json.RawMessage, error) {
		now := running.Add(1)
		for {
			seen := peak.Load()
			if now <= seen || peak.CompareAndSwap(seen, now) {
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
		running.Add(-1)
		return json.RawMessage(`{}`), nil
	}
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){"work": gate}}
	var steps []string
	for i := 0; i < 10; i++ {
		steps = append(steps, fmt.Sprintf(`{"id":"s%d","call":"work"}`, i))
	}
	run(t, f, `{"steps":[`+strings.Join(steps, ",")+`]}`, Limits{Workers: 3})
	if peak.Load() != 3 {
		t.Errorf("peak concurrency %d, want 3 (10 steps, 3 workers)", peak.Load())
	}
	peak.Store(0)
	run(t, f, `{"steps":[`+strings.Join(steps, ",")+`]}`, Limits{})
	if peak.Load() != 8 {
		t.Errorf("default peak concurrency %d, want 8", peak.Load())
	}
}

func TestAFailedStepSkipsWhatNeedsItAndNothingElse(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"bad": failing("the dice ran out"), "use": echo, "ok": constant(`{"fine":true}`),
	}}
	_, decoded := run(t, f, `{"steps":[
		{"id":"a","call":"bad"},
		{"id":"b","call":"use","input":{"x":{"$ref":"a.result.y"}}},
		{"id":"c","call":"use","needs":["b"]},
		{"id":"d","call":"ok"}]}`, Limits{})
	a, b, c, d := step(t, decoded, "a"), step(t, decoded, "b"), step(t, decoded, "c"), step(t, decoded, "d")
	if a["status"] != "failed" || a["error"] != "the dice ran out" {
		t.Errorf("a %v", a)
	}
	if b["status"] != "skipped" || !strings.Contains(fmt.Sprint(b["error"]), `"a"`) || !strings.Contains(fmt.Sprint(b["error"]), "failed") {
		t.Errorf("b %v: want skipped, naming a and that it failed", b)
	}
	if c["status"] != "skipped" || !strings.Contains(fmt.Sprint(c["error"]), `"b"`) || !strings.Contains(fmt.Sprint(c["error"]), "skipped") {
		t.Errorf("c %v: want skipped, naming b and that it was skipped", c)
	}
	if d["status"] != "done" {
		t.Errorf("d %v: an unrelated step still runs", d)
	}
}

func TestOnErrorStopSkipsEveryStepNotYetStarted(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"bad": failing("no"), "ok": constant(`{}`),
	}}
	_, decoded := run(t, f, `{"on_error":"stop","steps":[{"id":"run","mode":"sequence","steps":[
		{"id":"a","call":"ok"},{"id":"b","call":"bad"},{"id":"c","call":"ok"}]},
		{"id":"d","call":"ok"}]}`, Limits{})
	if step(t, decoded, "a")["status"] != "done" || step(t, decoded, "b")["status"] != "failed" {
		t.Errorf("a %v, b %v", step(t, decoded, "a"), step(t, decoded, "b"))
	}
	for _, id := range []string{"c"} {
		skipped := step(t, decoded, id)
		if skipped["status"] != "skipped" || !strings.Contains(fmt.Sprint(skipped["error"]), "stop") {
			t.Errorf("%s %v: want skipped by stop", id, skipped)
		}
	}
}

func TestADryRunCallsNothingAndAnswersWaves(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){"ok": constant(`{}`)}}
	outcome, decoded := run(t, f, `{"dry_run":true,"steps":[{"id":"a","call":"ok"},{"id":"b","call":"ok","needs":["a"]}]}`, Limits{})
	if len(f.calls) != 0 {
		t.Errorf("a dry run called %v", f.calls)
	}
	if _, has := decoded["steps"]; has {
		t.Errorf("a dry run has no steps: %v", decoded)
	}
	if waves, _ := json.Marshal(outcome.Waves); string(waves) != `[["a"],["b"]]` {
		t.Errorf("waves %s", waves)
	}
}

func TestARefusedPlanIsAnErrorAndCallsNothing(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){"ok": constant(`{}`)}}
	_, err := Run(context.Background(), []byte(`{"steps":[{"id":"a","call":"nope"}]}`), f.functions(), f.caller(), Limits{})
	if err == nil || !strings.Contains(err.Error(), `step "a" calls "nope", which is not a function`) {
		t.Errorf("error %v", err)
	}
	if len(f.calls) != 0 {
		t.Errorf("calls %v", f.calls)
	}
}

func TestTwoRunsOfOnePlanAreByteForByteEqual(t *testing.T) {
	build := func() *fake {
		return &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
			"make": constant(`{"a":1,"b":[1,2,3]}`), "use": echo,
		}}
	}
	plan := `{"steps":[
		{"id":"m","call":"make"},
		{"id":"g","mode":"parallel","steps":[
			{"id":"x","call":"use","input":{"v":{"$ref":"m.result.b"}}},
			{"id":"y","call":"use","input":{"v":{"$ref":"m.result.a"}}},
			{"id":"z","call":"use","input":{"v":3}}]}],
		"return":["z","x"]}`
	var first []byte
	for i := 0; i < 5; i++ {
		f := build()
		outcome, err := Run(context.Background(), []byte(plan), f.functions(), f.caller(), Limits{})
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(outcome)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = encoded
		} else if !bytes.Equal(first, encoded) {
			t.Fatalf("run %d differs:\n%s\n%s", i, first, encoded)
		}
	}
}

func TestThePlanTimeLimitFailsARunningStepAndSkipsWhatNeedsIt(t *testing.T) {
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"hang": func(ctx context.Context, _ json.RawMessage) (json.RawMessage, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
		"ok": constant(`{}`),
	}}
	started := time.Now()
	_, decoded := run(t, f, `{"steps":[{"id":"a","call":"hang"},{"id":"b","call":"ok","needs":["a"]}]}`, Limits{Timeout: 80 * time.Millisecond})
	if time.Since(started) > 2*time.Second {
		t.Errorf("the limit did not stop the plan: %v", time.Since(started))
	}
	a := step(t, decoded, "a")
	if a["status"] != "failed" || !strings.Contains(fmt.Sprint(a["error"]), "time limit") {
		t.Errorf("a %v: want failed with the time limit", a)
	}
	if step(t, decoded, "b")["status"] != "skipped" {
		t.Errorf("b %v", step(t, decoded, "b"))
	}
}

func TestTheResultSizeLimitFailsTheStepThatPassesIt(t *testing.T) {
	big := `{"text":"` + strings.Repeat("x", 300) + `"}`
	f := &fake{runs: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		"small": constant(`{"n":1}`), "big": constant(big),
	}}
	_, decoded := run(t, f, `{"steps":[{"id":"a","call":"small"},{"id":"b","call":"big"}]}`, Limits{MaxBytes: 200})
	if step(t, decoded, "a")["status"] != "done" {
		t.Errorf("a %v", step(t, decoded, "a"))
	}
	b := step(t, decoded, "b")
	if b["status"] != "failed" || !strings.Contains(fmt.Sprint(b["error"]), "size limit") || b["result"] != nil {
		t.Errorf("b %v: want failed with the size limit and no result", b)
	}
}

func TestResolveLeavesOtherJSONAlone(t *testing.T) {
	results := map[string]json.RawMessage{"a": json.RawMessage(`{"k":[1,{"z":2}]}`)}
	got, err := Resolve(json.RawMessage(`{"s":"text","n":[1,2],"r":{"$ref":"a.result.k.1.z"},"o":{"$ref":"a.result.k.0","extra":1}}`), results)
	if err != nil {
		t.Fatal(err)
	}
	// An object with a $ref and another key is not a reference: it is left as it is.
	if !jsonEqual(string(got), `{"s":"text","n":[1,2],"r":2,"o":{"$ref":"a.result.k.0","extra":1}}`) {
		t.Errorf("resolved %s", got)
	}
}
