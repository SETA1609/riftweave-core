package mcp

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/SETA1609/riftweave-core/backend/core"
)

// The held arena tools (BE_S08_33, docs/backend/sessions.md#the-arena): each wraps the arena
// command over the held session and keeps the session it returns. They add no rule.

// The arena tools' names.
const (
	toolArenaStart   = "arena_start"
	toolArenaMenu    = "arena_menu"
	toolArenaAct     = "arena_act"
	toolArenaEndTurn = "arena_end_turn"
	toolArenaState   = "arena_state"
	toolArenaAudit   = "arena_audit"
)

// The command and operations the arena tools run, and the session's step operation.
const (
	commandArena      = "arena"
	commandActionMenu = "action_menu"
	commandSession    = "session"
	sessionOpStep     = "step"
	arenaOpStart      = "start"
	arenaOpAct        = "act"
	arenaOpTurnEnd    = "turn_end"
)

// The fields the arena tools read or write by name.
const (
	fieldControl   = "control"
	fieldAP        = "ap"
	fieldTurnStart = "turn_start"
	fieldEntry     = "entry"
	fieldPass      = "pass"
	fieldCommand   = "command"
	fieldInput     = "input"
)

// The verdict and the controls the audit and the start compare.
const (
	verdictUnspent = "unspent"
	controlManual  = "manual"
	controlAuto    = "auto"
)

var (
	errNoArena = errors.New("no arena is held; call arena_start first")
	errNoTurn  = errors.New("no fighter is on turn")
	errNoEntry = errors.New("arena_act needs an entry")
)

// arenaToolList are the held arena tools, listed with the session tools.
func arenaToolList() []Tool {
	entry := map[string]any{"type": "string", "minLength": 1}
	return []Tool{
		{Name: toolArenaStart, Description: "Start a fight in the arena over the held session: a seed and every fighter, both sides; the first fighter on turn. control is the default for each fighter that names none.", InputSchema: object(map[string]any{
			"seed":       map[string]any{"type": "integer", "minimum": 0},
			"combatants": map[string]any{"type": "array", "minItems": 2, "items": reference("arena_combatant")},
			"control":    map[string]any{"enum": []string{controlManual, controlAuto}},
		}, "seed", "combatants")},
		{Name: toolArenaMenu, Description: "The fighter on turn: its id, the AP left, and the action menu with what each entry costs and whether it is available.", InputSchema: object(map[string]any{})},
		{Name: toolArenaAct, Description: "Take one menu entry for the fighter on turn; returns the step's result with the AP left on the turn.", InputSchema: object(map[string]any{"entry": entry}, "entry")},
		{Name: toolArenaEndTurn, Description: "End the fighter's turn; pass: true ends it with an affordable entry left, recorded as passed.", InputSchema: object(map[string]any{"pass": map[string]any{"type": "boolean"}})},
		{Name: toolArenaState, Description: "The fight: the round, the turn open now, the winner once there is one, and each fighter's side, control, and HP.", InputSchema: object(map[string]any{})},
		{Name: toolArenaAudit, Description: "The AP ledger of the fight and whether every turn spent its AP or passed; the first unspent turn is named with the entries its AP could still buy.", InputSchema: object(map[string]any{})},
	}
}

// arenaView is the part of the held session's arena the tools read.
type arenaView struct {
	Turn       *turnView       `json:"turn"`
	Encounter  encounterView   `json:"encounter"`
	Combatants []fighterHeld   `json:"combatants"`
	Ledger     json.RawMessage `json:"ledger"`
	Winner     string          `json:"winner"`
}

type turnView struct {
	ID      string          `json:"id"`
	APStart int64           `json:"ap_start"`
	AP      int64           `json:"ap"`
	Actions json.RawMessage `json:"actions"`
}

type encounterView struct {
	Round int64 `json:"round"`
}

type fighterHeld struct {
	ID      string          `json:"id"`
	Side    string          `json:"side"`
	Control string          `json:"control"`
	HP      int64           `json:"hp"`
	HPMax   int64           `json:"hp_max"`
	Menu    json.RawMessage `json:"menu"`
}

type ledgerTurn struct {
	Round   int64  `json:"round"`
	ID      string `json:"id"`
	APEnd   int64  `json:"ap_end"`
	Verdict string `json:"verdict"`
}

type menuEntry struct {
	Key       string `json:"key"`
	Available bool   `json:"available"`
	AP        int64  `json:"ap"`
}

// arenaInput is the arena command's input, one operation at a time.
type arenaInput struct {
	Operation  string          `json:"operation"`
	Seed       json.RawMessage `json:"seed,omitempty"`
	Combatants json.RawMessage `json:"combatants,omitempty"`
	Entry      string          `json:"entry,omitempty"`
	Pass       json.RawMessage `json:"pass,omitempty"`
}

// sessionStep is the session command's step: one arena command in its log.
type sessionStep struct {
	Command string     `json:"command"`
	Input   arenaInput `json:"input"`
}

// heldArena is the held session's arena, or errNoArena when none is held.
func (server *Server) heldArena() (*arenaView, error) {
	if server.session == nil {
		return nil, errNoSession
	}
	var held struct {
		Arena *arenaView `json:"arena"`
	}
	if err := json.Unmarshal(server.session, &held); err != nil {
		return nil, err
	}
	if held.Arena == nil {
		return nil, errNoArena
	}
	return held.Arena, nil
}

// arenaStep runs one arena operation as a session step, keeps the session it returns, and
// returns the step's result.
func (server *Server) arenaStep(input arenaInput) ([]byte, error) {
	if server.session == nil {
		return nil, errNoSession
	}
	step, err := json.Marshal(sessionStep{Command: commandArena, Input: input})
	if err != nil {
		return nil, err
	}
	output, err := server.run(commandSession, jsonObject("operation", sessionOpStep, "session", server.session, "step", json.RawMessage(step)))
	if err != nil {
		return output, err
	}
	var stepped struct {
		Session json.RawMessage `json:"session"`
		Result  json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(output, &stepped); err != nil {
		return nil, err
	}
	server.session = stepped.Session
	return stepped.Result, nil
}

// callArena runs one held arena tool.
func (server *Server) callArena(name string, arguments map[string]json.RawMessage) ([]byte, error) {
	switch name {
	case toolArenaStart:
		return server.arenaStart(arguments)
	case toolArenaMenu:
		return server.arenaMenu()
	case toolArenaAct:
		return server.arenaAct(arguments)
	case toolArenaEndTurn:
		return server.arenaStep(arenaInput{Operation: arenaOpTurnEnd, Pass: arguments[fieldPass]})
	case toolArenaState:
		return server.arenaState()
	case toolArenaAudit:
		return server.arenaAudit()
	}
	return nil, errNoArena
}

var errNoFighter = errors.New("no fighter has that id")

// arenaStart runs the start operation; control fills every fighter that names none.
func (server *Server) arenaStart(arguments map[string]json.RawMessage) ([]byte, error) {
	combatants, err := withDefaultControl(arguments["combatants"], arguments[fieldControl])
	if err != nil {
		return nil, err
	}
	return server.arenaStep(arenaInput{Operation: arenaOpStart, Seed: arguments["seed"], Combatants: combatants})
}

// withDefaultControl sets control on each combatant that names none; with no control, the
// combatants stay as they are.
func withDefaultControl(combatants, control json.RawMessage) (json.RawMessage, error) {
	if len(control) == 0 {
		return combatants, nil
	}
	var fighters []map[string]json.RawMessage
	if err := json.Unmarshal(combatants, &fighters); err != nil {
		return nil, err
	}
	for index, fighter := range fighters {
		if fighter == nil {
			return nil, fmt.Errorf("%w: combatant %d is null; each combatant must be an object", core.ErrInput, index)
		}
		if _, named := fighter[fieldControl]; !named {
			fighter[fieldControl] = control
		}
	}
	return json.Marshal(fighters)
}

// arenaMenu is the action menu of the fighter on turn, with the AP it has left.
func (server *Server) arenaMenu() ([]byte, error) {
	held, err := server.heldArena()
	if err != nil {
		return nil, err
	}
	if held.Turn == nil {
		return nil, errNoTurn
	}
	menu, found := fighterMenu(held, held.Turn.ID)
	if !found {
		return nil, errNoFighter
	}
	output, err := server.actionMenu(menu, held.Turn.AP)
	if err != nil {
		return output, err
	}
	var listed struct {
		Entries json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal(output, &listed); err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		ID      string          `json:"id"`
		AP      int64           `json:"ap"`
		Entries json.RawMessage `json:"entries"`
	}{held.Turn.ID, held.Turn.AP, listed.Entries})
}

// actionMenu runs action_menu on a fighter's menu with the AP left, not at a turn's start.
func (server *Server) actionMenu(menu json.RawMessage, ap int64) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(menu, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	left, err := json.Marshal(ap)
	if err != nil {
		return nil, err
	}
	fields[fieldAP] = left
	fields[fieldTurnStart] = json.RawMessage("false")
	body, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	return server.run(commandActionMenu, body)
}

// fighterMenu is the menu of the fighter with this id.
func fighterMenu(held *arenaView, id string) (json.RawMessage, bool) {
	for _, fighter := range held.Combatants {
		if fighter.ID == id {
			return fighter.Menu, true
		}
	}
	return nil, false
}

// arenaAct takes one menu entry; the result gains the AP left on the turn.
func (server *Server) arenaAct(arguments map[string]json.RawMessage) ([]byte, error) {
	var entry string
	if len(arguments[fieldEntry]) > 0 {
		if err := json.Unmarshal(arguments[fieldEntry], &entry); err != nil {
			return nil, err
		}
	}
	if entry == "" {
		return nil, errNoEntry
	}
	result, err := server.arenaStep(arenaInput{Operation: arenaOpAct, Entry: entry})
	if err != nil {
		return result, err
	}
	held, err := server.heldArena()
	if err != nil {
		return nil, err
	}
	var left int64
	if held.Turn != nil {
		left = held.Turn.AP
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(result, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	fields[fieldAP], err = json.Marshal(left)
	if err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

type fighterView struct {
	ID      string `json:"id"`
	Side    string `json:"side"`
	Control string `json:"control"`
	HP      int64  `json:"hp"`
	HPMax   int64  `json:"hp_max"`
}

// arenaState is the fight as the held session has it.
func (server *Server) arenaState() ([]byte, error) {
	held, err := server.heldArena()
	if err != nil {
		return nil, err
	}
	fighters := make([]fighterView, 0, len(held.Combatants))
	for _, fighter := range held.Combatants {
		fighters = append(fighters, fighterView{fighter.ID, fighter.Side, fighter.Control, fighter.HP, fighter.HPMax})
	}
	return json.Marshal(struct {
		Round    int64         `json:"round"`
		Turn     *turnView     `json:"turn,omitempty"`
		Winner   string        `json:"winner,omitempty"`
		Fighters []fighterView `json:"fighters"`
	}{held.Encounter.Round, held.Turn, held.Winner, fighters})
}

// arenaAudit reads the ledger and names the first turn that left affordable AP unspent.
func (server *Server) arenaAudit() ([]byte, error) {
	held, err := server.heldArena()
	if err != nil {
		return nil, err
	}
	var ledger []ledgerTurn
	if len(held.Ledger) > 0 {
		if err := json.Unmarshal(held.Ledger, &ledger); err != nil {
			return nil, err
		}
	}
	var listed json.RawMessage = held.Ledger
	if len(listed) == 0 {
		listed = json.RawMessage("[]")
	}
	audit := struct {
		OK      bool            `json:"ok"`
		Ledger  json.RawMessage `json:"ledger"`
		Unspent *unspentView    `json:"unspent,omitempty"`
	}{OK: true, Ledger: listed}
	for _, turn := range ledger {
		if turn.Verdict != verdictUnspent {
			continue
		}
		audit.OK = false
		affordable, err := server.affordable(held, turn)
		if err != nil {
			return nil, err
		}
		audit.Unspent = &unspentView{Round: turn.Round, ID: turn.ID, Affordable: affordable}
		break
	}
	return json.Marshal(audit)
}

type unspentView struct {
	Round      int64    `json:"round"`
	ID         string   `json:"id"`
	Affordable []string `json:"affordable"`
}

// affordable lists the entry keys the menu of a turn's fighter offers with the AP the turn ended with.
func (server *Server) affordable(held *arenaView, turn ledgerTurn) ([]string, error) {
	menu, found := fighterMenu(held, turn.ID)
	if !found {
		return nil, errNoFighter
	}
	output, err := server.actionMenu(menu, turn.APEnd)
	if err != nil {
		return nil, err
	}
	var listed struct {
		Entries []menuEntry `json:"entries"`
	}
	if err := json.Unmarshal(output, &listed); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(listed.Entries))
	for _, entry := range listed.Entries {
		if entry.Available && entry.AP > 0 && entry.AP <= turn.APEnd {
			keys = append(keys, entry.Key)
		}
	}
	return keys, nil
}
