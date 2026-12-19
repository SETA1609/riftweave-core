package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/arena"
	"github.com/SETA1609/riftweave-core/backend/internal/bestiary"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/encounter"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
	"github.com/SETA1609/riftweave-core/backend/internal/summon"
)

// SessionStep is one command in a session's log, with its input as it was given.
type SessionStep struct {
	Command string          `json:"command"`
	Input   json.RawMessage `json:"input"`
	As      string          `json:"as,omitempty"`
}

// SessionRuleset is what the run started on.
type SessionRuleset struct {
	Modules []string `json:"modules"`
}

// Session is one run (docs/core/state.md): a starting actor, a log, and the current snapshot.
type Session struct {
	// RulesVersion is the rules a session was started on, or last replayed under (RulesVersion).
	RulesVersion string         `json:"rules_version,omitempty"`
	Ruleset      SessionRuleset `json:"ruleset"`
	Start        stored.Actor   `json:"start"`
	Log          []SessionStep  `json:"log"`
	Actor        stored.Actor   `json:"actor"`
	Dev          bool           `json:"dev,omitempty"` // a dev operation ran (docs/backend/dev-mode.md)
	// Party is the characters the GM loaded beside the actor (docs/backend/sessions.md#the-party).
	// The session carries them through every operation and holds no rule for them.
	Party []PartyMember `json:"party,omitempty"`
	// Bestiary is what the players know of each monster (docs/backend/bestiary.md), campaign state
	// beside the actor: `bestiary` reveal steps change it, and a replay rebuilds it from the log.
	Bestiary *SessionBestiary `json:"bestiary,omitempty"`
	// Encounter is the fight the GM runs (docs/backend/sessions.md#encounters): encounter steps
	// change it, and a replay rebuilds it from the log.
	Encounter *encounter.State `json:"encounter,omitempty"`
	// Arena is the playtest fight (docs/backend/sessions.md#the-arena): arena steps change it, and a
	// replay rebuilds it from the log, seed and all.
	Arena *arena.State `json:"arena,omitempty"`
	// Summons are the live summons and minions, oldest first (DE_S06_07). The actor does not change:
	// a session still holds one actor.
	Summons []summon.Instance `json:"summons,omitempty"`
}

// SessionBestiary is the bestiary's marks in a session.
type SessionBestiary struct {
	Knowledge []bestiary.Mark `json:"knowledge"`
}

// PartyCharacter is a character file's sync fields (backend/contract/common.json, "character").
type PartyCharacter struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Revision  int64  `json:"revision"`
	ChangedBy string `json:"changed_by"`
	ChangedAt string `json:"changed_at"`
}

// PartyMember is one character in a session's party: its sync fields and actor as loaded, so a
// replay knows which revision it started from, and the actor now.
type PartyMember struct {
	Character PartyCharacter `json:"character"`
	Start     stored.Actor   `json:"start"`
	Actor     stored.Actor   `json:"actor"`
}

// sessionOperation is what a `session` call does. It decodes from its name, so an unknown
// operation is bad input, caught before anything runs.
type sessionOperation uint8

const (
	operationStart sessionOperation = iota
	operationStep
	operationReplay
	operationLog
)

var sessionOperationNames = [...]string{"start", "step", "replay", "log"}

// UnmarshalText reads an operation name.
func (operation *sessionOperation) UnmarshalText(encoded []byte) error {
	for index, name := range sessionOperationNames {
		if name == string(encoded) {
			*operation = sessionOperation(index)
			return nil
		}
	}
	return fmt.Errorf("session operation %q is not defined", encoded)
}

// MarshalText writes the operation name.
func (operation sessionOperation) MarshalText() ([]byte, error) {
	return []byte(sessionOperationNames[operation]), nil
}

type sessionInput struct {
	Operation sessionOperation `json:"operation"`
	Start     *stored.Actor    `json:"start"`
	Session   *Session         `json:"session"`
	Step      *SessionStep     `json:"step"`
	LogFilter *LogFilter       `json:"log_filter"`
}

type sessionResult struct {
	Session Session         `json:"session"`
	Result  json.RawMessage `json:"result,omitempty"`
	Matches *bool           `json:"matches,omitempty"`
	Entries *[]LogEntry     `json:"entries,omitempty"`
}

func init() { commands["session"] = bind(runSession) }

// runSession is the `session` command (docs/backend/sessions.md). It holds no rule.
func runSession(ruleset *data.Ruleset, input sessionInput) (sessionResult, error) {
	if input.Session != nil {
		if err := checkSummons(ruleset, input.Session); err != nil {
			return sessionResult{}, err
		}
	}
	switch input.Operation {
	case operationStart:
		if input.Start == nil {
			return sessionResult{}, errors.New("session start needs a start actor")
		}
		var modules []string = slices.Clone(ruleset.Modules)
		if modules == nil {
			modules = []string{}
		}
		sort.Strings(modules)
		actor, err := copyActor(*input.Start)
		if err != nil {
			return sessionResult{}, err
		}
		return sessionResult{Session: Session{RulesVersion: RulesVersion, Ruleset: SessionRuleset{Modules: modules}, Start: *input.Start, Log: []SessionStep{}, Actor: actor}}, nil
	case operationStep:
		if input.Session == nil || input.Step == nil {
			return sessionResult{}, errors.New("session step needs a session and a step")
		}
		var session Session = *input.Session
		output, err := applySessionStep(ruleset, &session, *input.Step)
		if err != nil {
			return sessionResult{}, err
		}
		session.Log = append(slices.Clone(session.Log), *input.Step)
		session.Dev = session.Dev || Command(input.Step.Command) == CommandDev
		return sessionResult{Session: session, Result: output}, nil
	case operationReplay:
		if input.Session == nil {
			return sessionResult{}, errors.New("session replay needs a session")
		}
		var session Session = *input.Session
		actor, err := copyActor(session.Start)
		if err != nil {
			return sessionResult{}, err
		}
		var rebuilt Session = Session{Actor: actor}
		for _, step := range session.Log {
			if _, err = applySessionStep(ruleset, &rebuilt, step); err != nil {
				return sessionResult{}, err
			}
		}
		var matches bool = reflect.DeepEqual(encodedValue(session.Actor), encodedValue(rebuilt.Actor))
		session.Actor, session.Bestiary, session.Encounter, session.Arena = rebuilt.Actor, rebuilt.Bestiary, rebuilt.Encounter, rebuilt.Arena
		session.RulesVersion = RulesVersion // rebuilt under these rules, whatever the save said
		return sessionResult{Session: session, Matches: &matches}, nil
	case operationLog:
		if input.Session == nil {
			return sessionResult{}, errors.New("session log needs a session")
		}
		entries, err := sessionLog(ruleset, *input.Session, input.LogFilter)
		if err != nil {
			return sessionResult{}, err
		}
		return sessionResult{Session: *input.Session, Entries: &entries}, nil
	}
	return sessionResult{}, fmt.Errorf("session operation %d is not defined", input.Operation)
}

func encodedValue(value any) any {
	body, _ := json.Marshal(value)
	var decoded any
	_ = json.Unmarshal(body, &decoded)
	return decoded
}

func copyActor(actor stored.Actor) (stored.Actor, error) {
	body, err := json.Marshal(actor)
	if err != nil {
		return stored.Actor{}, err
	}
	var copied stored.Actor
	err = json.Unmarshal(body, &copied)
	return copied, err
}

// section returns the object at key, creating it when missing.
func section(object map[string]any, key string) map[string]any {
	if inner, ok := object[key].(map[string]any); ok {
		return inner
	}
	inner := map[string]any{}
	object[key] = inner
	return inner
}

func setDefault(object map[string]any, key string, value any) {
	if _, present := object[key]; !present {
		object[key] = value
	}
}

func derivedStats(ruleset *data.Ruleset, actor *stored.Actor) (map[string]any, error) {
	body, err := json.Marshal(map[string]any{"actor": characterOf(actor)})
	if err != nil {
		return nil, err
	}
	output, err := commands["derived"](ruleset, body)
	if err != nil {
		return nil, err
	}
	stats, _ := encodedValue(output).(map[string]any)
	return stats, nil
}

// characterOf is the part of a stored actor the `actor` input of a command reads.
func characterOf(actor *stored.Actor) map[string]any {
	return map[string]any{"attributes": actor.Attributes, "level": actor.Level, "growth": actor.Growth, "skills": actor.Skills}
}

// sessionAdapter is how a session reads one command: fill adds what the actor knows to the
// fields a step did not name, and write changes the actor by the command's result. A command
// with no adapter runs and changes nothing.
type sessionAdapter struct {
	fill  func(ruleset *data.Ruleset, actor *stored.Actor, step *SessionStep, input map[string]any) error
	write func(actor *stored.Actor, step *SessionStep, input, result map[string]any)
}

// sessionAdapters is the one table of what each command reads from and writes to the actor
// (docs/backend/sessions.md). Adding a command to sessions is one entry here.
var sessionAdapters = map[string]sessionAdapter{
	"derived":            {fill: fillDerived},
	"combat":             {fill: fillCombat, write: writeCombat},
	"rest":               {fill: fillRest, write: writeRest},
	"casting":            {fill: fillCasting, write: writeCasting},
	"progression":        {fill: fillProgression, write: writeProgression},
	"consume":            {fill: fillConsume, write: writeConsume},
	"conditions":         {fill: fillConditions, write: writeConditions},
	"spellcraft":         {fill: fillSpellcraft, write: writeSpellcraft},
	"character_template": {fill: fillTemplates, write: writeTemplates},
}

func fillDerived(ruleset *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	setDefault(input, "actor", characterOf(actor))
	setDefault(input, "modifiers", actorModifiers(ruleset, actor))
	if len(actor.Templates) > 0 {
		// A held template's sheet (docs/core/templates.md).
		setDefault(input, "templates", encodedValue(actor.Templates))
	}
	return nil
}

// actorModifiers are the actor's perks at their rank, then its held modifiers
// (docs/backend/sessions.md#what-the-actor-brings-to-a-step-app-13). A perk at rank r emits an
// add at value × r and a multiply of m at 1 + (m − 1) × r; a grant or a set once.
func actorModifiers(ruleset *data.Ruleset, actor *stored.Actor) []any {
	var keys []string = make([]string, 0, len(actor.Perks))
	for key := range actor.Perks {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var modifiers []any = []any{}
	for _, key := range keys {
		feature, exists := ruleset.Features.Get(key)
		if !exists {
			continue
		}
		for _, emitted := range feature.EmitAt(actor.Perks[key]) {
			modifiers = append(modifiers, emitted)
		}
	}
	for _, held := range actor.Modifiers {
		modifiers = append(modifiers, encodedValue(held.Modifier))
	}
	return modifiers
}

// readSkillValue reads one of the actor's skills as `progression read_skill` does.
func readSkillValue(ruleset *data.Ruleset, actor *stored.Actor, key string) (any, error) {
	body, err := json.Marshal(map[string]any{"operation": "read_skill", "actor": characterOf(actor), "read": key})
	if err != nil {
		return nil, err
	}
	output, err := commands["progression"](ruleset, body)
	if err != nil {
		return nil, err
	}
	read, _ := encodedValue(output).(map[string]any)
	return read["value"], nil
}

// equippedItems are the actor's equipped inventory items, by slot name.
func equippedItems(actor *stored.Actor) []stored.ItemInstance {
	var slots []string = make([]string, 0, len(actor.Equipped))
	for slot := range actor.Equipped {
		slots = append(slots, slot)
	}
	sort.Strings(slots)
	var items []stored.ItemInstance
	for _, slot := range slots {
		for _, item := range actor.Inventory {
			if item.ID == actor.Equipped[slot] {
				items = append(items, item)
			}
		}
	}
	return items
}

// attackSkill is the skill of the first equipped weapon, by slot name, else unarmed.
func attackSkill(ruleset *data.Ruleset, actor *stored.Actor) string {
	for _, item := range equippedItems(actor) {
		if row, known := ruleset.Items[item.Base]; known && row.IsWeapon && row.WeaponSkill != "" {
			return row.WeaponSkill
		}
	}
	return "unarmed"
}

// armorDR is the sum over equipped armor of dr_base plus the material's armor defense; a piece
// with no material takes the first of its default materials (docs/modules/armor.md).
func armorDR(ruleset *data.Ruleset, actor *stored.Actor) int64 {
	var total int64
	for _, item := range equippedItems(actor) {
		row, known := ruleset.Items[item.Base]
		if !known || row.ArmorDRBase == nil {
			continue
		}
		var material string = item.Material
		if material == "" && len(row.DefaultMaterials) > 0 {
			material = row.DefaultMaterials[0]
		}
		total += *row.ArmorDRBase + ruleset.MaterialDefense[material]
	}
	return total
}

func fillCombat(ruleset *data.Ruleset, actor *stored.Actor, step *SessionStep, input map[string]any) error {
	if step.As == sideDefender {
		defender := section(input, "defender")
		setDefault(defender, "hp", actor.Resources.HitPoints)
		setDefault(defender, "attributes", actor.Attributes)
		setDefault(defender, "armor_dr", armorDR(ruleset, actor))
		setDefault(defender, "modifiers", actorModifiers(ruleset, actor))
		return nil
	}
	attacker := section(input, "attacker")
	setDefault(attacker, "attributes", actor.Attributes)
	var skill string = attackSkill(ruleset, actor)
	if _, named := attacker["skill"]; !named {
		value, err := readSkillValue(ruleset, actor, skill)
		if err != nil {
			return err
		}
		attacker["skill"] = value
	}
	// The attacker's modifiers all count on the attack, so only those on its skill go in.
	if _, named := input["modifiers"]; !named {
		var onSkill []any = []any{}
		for _, raw := range actorModifiers(ruleset, actor) {
			if modifier, _ := raw.(map[string]any); modifier["target"] == skill {
				onSkill = append(onSkill, modifier)
			}
		}
		input["modifiers"] = onSkill
	}
	return nil
}

func writeCombat(actor *stored.Actor, step *SessionStep, _, result map[string]any) {
	if step.As == sideDefender {
		actor.Resources.HitPoints = number(result["hp"])
	}
}

func fillRest(ruleset *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	setDefault(input, "actor", characterOf(actor))
	setDefault(input, "current", map[string]any{
		"hp": actor.Resources.HitPoints, "mp": actor.Resources.ManaPoints,
		"stamina": actor.Resources.Stamina, "ap": actor.Resources.ActionPoints,
	})
	if _, present := section(input, "max")["stamina"]; !present {
		stats, err := derivedStats(ruleset, actor)
		if err != nil {
			return err
		}
		section(input, "max")["stamina"] = stats["sp"]
	}
	return nil
}

func writeRest(actor *stored.Actor, _ *SessionStep, input, result map[string]any) {
	actor.Resources.HitPoints, actor.Resources.ManaPoints = number(result["hp"]), number(result["mp"])
	actor.Resources.Stamina, actor.Resources.ActionPoints = number(result["stamina"]), number(result["ap"])
	kept, _ := result["conditions"].([]any)
	named, _ := input["conditions"].([]any)
	var cleared []string
	for _, entry := range named {
		key, _ := entry.(map[string]any)["key"].(string)
		if !slices.Contains(kept, any(key)) {
			cleared = append(cleared, key)
		}
	}
	actor.Conditions = slices.DeleteFunc(actor.Conditions, func(condition stored.Condition) bool {
		return slices.Contains(cleared, condition.Key)
	})
	for _, key := range cleared {
		actor.Flags = slices.DeleteFunc(actor.Flags, func(flag string) bool { return flag == key })
	}
}

func fillCasting(ruleset *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	setDefault(input, "modifiers", actorModifiers(ruleset, actor))
	caster := section(input, "caster")
	setDefault(caster, "skills", actor.Skills)
	setDefault(caster, "attributes", actor.Attributes)
	setDefault(caster, "mana", actor.Resources.ManaPoints)
	return nil
}

func writeCasting(actor *stored.Actor, _ *SessionStep, _, result map[string]any) {
	actor.Resources.ManaPoints = number(result["mana"])
}

func fillProgression(ruleset *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	switch input["operation"] {
	case operationLevelUp:
		setDefault(input, "actor", map[string]any{"attributes": actor.Attributes})
	case operationSpend:
		key, named := input["key"].(string)
		if !named {
			return nil
		}
		if _, present := input["skill"]; !present {
			value, err := readSkillValue(ruleset, actor, key)
			if err != nil {
				return err
			}
			input["skill"] = value
		}
		setDefault(input, "tagged", slices.Contains(actor.Tags, key))
	case operationTakePerk:
		setDefault(input, "actor", characterOf(actor))
		perks := map[string]any{}
		for key, rank := range actor.Perks {
			perks[key] = rank
		}
		setDefault(input, "perks", perks)
	}
	return nil
}

func writeProgression(actor *stored.Actor, _ *SessionStep, input, result map[string]any) {
	switch input["operation"] {
	case operationLevel:
		actor.XP, actor.Level = number(input["xp"]), number(result["level"])
	case operationLevelUp:
		actor.Growth.HitPoints += number(input["hp_roll"])
		actor.Growth.ManaPoints += number(input["mp_roll"])
		actor.Growth.Stamina += number(input["sp_roll"])
	case operationSpend:
		key, named := input["key"].(string)
		if !named || number(result["ranks"]) == 0 {
			return
		}
		if actor.Skills == nil {
			actor.Skills = map[string]int64{}
		}
		actor.Skills[key] = number(input["skill"]) + number(result["ranks"])
	case operationTakePerk:
		if result["taken"] != true {
			return
		}
		if actor.Perks == nil {
			actor.Perks = map[string]int64{}
		}
		actor.Perks[result["perk"].(string)] = number(result["rank"])
	}
}

// effectRefPrefix is how a stored actor's known effect key reads as a ref.
const effectRefPrefix = "core:effect/"

// Spellcraft operations a session reads from the actor, and the research outcome that teaches.
const (
	operationResearch = "research"
	operationList     = "list"
	outcomeLearned    = "learned"
)

// sessionSpellcraftReads are the spellcraft operations whose caster a session fills from the actor.
var sessionSpellcraftReads = []any{operationLearn, operationResearch, operationList}

func fillSpellcraft(ruleset *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	operation := input["operation"]
	if !slices.Contains(sessionSpellcraftReads, operation) {
		return nil
	}
	known := make([]any, 0, len(actor.KnownEffects))
	for _, key := range actor.KnownEffects {
		known = append(known, effectRefPrefix+key)
	}
	caster := section(input, "caster")
	setDefault(caster, "known", known)
	if operation == operationLearn {
		return nil
	}
	setDefault(caster, "skills", actor.Skills)
	setDefault(caster, "attributes", actor.Attributes)
	setDefault(input, "modifiers", actorModifiers(ruleset, actor))
	if operation == operationList {
		setDefault(caster, "spells", append([]string{}, actor.Spells...))
	}
	return nil
}

func writeSpellcraft(actor *stored.Actor, _ *SessionStep, input, result map[string]any) {
	switch input["operation"] {
	case operationLearn:
		spell, _ := input["spell"].(string)
		spell = spell[strings.LastIndex(spell, "/")+1:]
		if !slices.Contains(actor.Spells, spell) {
			actor.Spells = append(actor.Spells, spell)
		}
		writeKnownEffects(actor, result)
	case operationResearch:
		if result["outcome"] == outcomeLearned {
			writeKnownEffects(actor, result)
		}
	}
}

// writeKnownEffects sets the actor's known effects to the result's known refs, as bare keys.
func writeKnownEffects(actor *stored.Actor, result map[string]any) {
	known, _ := result["known"].([]any)
	actor.KnownEffects = make([]string, 0, len(known))
	for _, ref := range known {
		text, _ := ref.(string)
		actor.KnownEffects = append(actor.KnownEffects, text[strings.LastIndex(text, "/")+1:])
	}
}

func fillConsume(ruleset *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	stats, err := derivedStats(ruleset, actor)
	if err != nil {
		return err
	}
	setDefault(input, "current", map[string]any{"hp": actor.Resources.HitPoints, "mp": actor.Resources.ManaPoints, "stamina": actor.Resources.Stamina})
	setDefault(input, "max", map[string]any{"hp": stats["hp"], "mp": stats["mp"], "stamina": stats["sp"]})
	return nil
}

func writeConsume(actor *stored.Actor, _ *SessionStep, _, result map[string]any) {
	actor.Resources.HitPoints, actor.Resources.ManaPoints = number(result["hp"]), number(result["mp"])
	actor.Resources.Stamina = number(result["stamina"])
}

func fillConditions(_ *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	if _, present := input["conditions"]; !present {
		held := map[string]int64{}
		for _, condition := range actor.Conditions {
			held[condition.Key] = condition.Stacks
		}
		input["conditions"] = held
	}
	return nil
}

func writeConditions(actor *stored.Actor, _ *SessionStep, _, result map[string]any) {
	held, _ := result["conditions"].(map[string]any)
	keys := make([]string, 0, len(held))
	for key := range held {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	actor.Conditions = []stored.Condition{}
	for _, key := range keys {
		actor.Conditions = append(actor.Conditions, stored.Condition{Key: key, Stacks: number(held[key])})
	}
	flags, _ := result["flags"].([]any)
	actor.Flags = []string{}
	for _, flag := range flags {
		actor.Flags = append(actor.Flags, flag.(string))
	}
}

// fillTemplates gives character_template the templates the actor holds (BE_S20_08).
func fillTemplates(_ *data.Ruleset, actor *stored.Actor, _ *SessionStep, input map[string]any) error {
	var held []stored.HeldTemplate = actor.Templates
	if held == nil {
		held = []stored.HeldTemplate{}
	}
	setDefault(input, "templates", encodedValue(held))
	return nil
}

// writeTemplates keeps the templates held after a take or a remove; none leaves the field out.
func writeTemplates(actor *stored.Actor, _ *SessionStep, _, result map[string]any) {
	listed, _ := result["templates"].([]any)
	actor.Templates = nil
	for _, raw := range listed {
		entry, _ := raw.(map[string]any)
		template, _ := entry["template"].(string)
		how, _ := entry["how"].(string)
		actor.Templates = append(actor.Templates, stored.HeldTemplate{Template: template, How: how})
	}
}

func number(value any) int64 {
	amount, _ := value.(float64)
	return int64(amount)
}

// sessionStateAdapter is how a session reads a command that changes campaign state beside the
// actor: fill adds the session's state to the fields a step did not name, and write keeps the
// result. The log keeps the step's input as it was given.
type sessionStateAdapter struct {
	fill  func(session *Session, input map[string]any)
	write func(session *Session, result map[string]any)
}

// sessionStateAdapters is the one table of the commands that read and write a session's own
// state (docs/backend/sessions.md#campaign-state).
var sessionStateAdapters = map[string]sessionStateAdapter{
	"bestiary":  {fill: fillBestiary, write: writeBestiary},
	"encounter": {fill: fillEncounter, write: writeEncounter},
	"arena":     {fill: fillArena, write: writeArena},
}

// fillEncounter gives a turn_end step the session's fight.
func fillEncounter(session *Session, input map[string]any) {
	if session.Encounter != nil {
		setDefault(input, "encounter", encodedValue(session.Encounter))
	}
}

// writeEncounter keeps the fight the step returns.
func writeEncounter(session *Session, result map[string]any) {
	var state encounter.State
	body, _ := json.Marshal(result["encounter"])
	if json.Unmarshal(body, &state) == nil {
		session.Encounter = &state
	}
}

// fillArena gives an act or turn_end step the session's arena.
func fillArena(session *Session, input map[string]any) {
	if session.Arena != nil {
		setDefault(input, "arena", encodedValue(session.Arena))
	}
}

// writeArena keeps the fight the step returns.
func writeArena(session *Session, result map[string]any) {
	var state arena.State
	body, _ := json.Marshal(result["arena"])
	if json.Unmarshal(body, &state) == nil {
		session.Arena = &state
	}
}

func fillBestiary(session *Session, input map[string]any) {
	var knowledge []bestiary.Mark = []bestiary.Mark{}
	if session.Bestiary != nil {
		knowledge = session.Bestiary.Knowledge
	}
	setDefault(input, "knowledge", encodedValue(knowledge))
}

// writeBestiary keeps a reveal's marks; a view returns none and changes nothing.
func writeBestiary(session *Session, result map[string]any) {
	marks, revealed := result["knowledge"]
	if !revealed {
		return
	}
	var knowledge []bestiary.Mark
	body, _ := json.Marshal(marks)
	_ = json.Unmarshal(body, &knowledge)
	session.Bestiary = &SessionBestiary{Knowledge: knowledge}
}

// decodeStepInput decodes a step's input as the JSON object its command reads. A missing or null
// input is {}; any other value that is not an object is bad input, named for the step's command.
func decodeStepInput(step SessionStep) (map[string]any, error) {
	if len(step.Input) == 0 {
		return map[string]any{}, nil
	}
	var input map[string]any
	if err := json.Unmarshal(step.Input, &input); err != nil {
		return nil, fmt.Errorf("%w: session step %s input must be a JSON object: %v", ErrInput, step.Command, err)
	}
	if input == nil {
		return map[string]any{}, nil
	}
	return input, nil
}

// applySessionStep runs one step on the session: its state fills the input, the actor runs the
// step, and the state keeps the result. A step that fails changes nothing.
func applySessionStep(ruleset *data.Ruleset, session *Session, step SessionStep) (json.RawMessage, error) {
	var run SessionStep = step
	adapter, stateful := sessionStateAdapters[step.Command]
	if stateful {
		input, err := decodeStepInput(step)
		if err != nil {
			return nil, err
		}
		adapter.fill(session, input)
		filled, err := json.Marshal(input)
		if err != nil {
			return nil, err
		}
		run.Input = filled
	}
	actor, output, err := applyStep(ruleset, session.Actor, run)
	if err != nil {
		return nil, err
	}
	session.Actor = actor
	if stateful {
		var result map[string]any
		if err := json.Unmarshal(output, &result); err != nil {
			return nil, err
		}
		adapter.write(session, result)
	}
	return output, nil
}

// applyStep runs one step on a copy of the actor, so a step that fails changes nothing.
func applyStep(ruleset *data.Ruleset, current stored.Actor, step SessionStep) (stored.Actor, json.RawMessage, error) {
	if Command(step.Command) == CommandDev {
		actor, err := copyActor(current)
		if err != nil {
			return stored.Actor{}, nil, err
		}
		if err := applyDev(ruleset, &actor, step.Input); err != nil {
			return stored.Actor{}, nil, err
		}
		return actor, json.RawMessage(`{}`), nil
	}
	handler, known := commands[step.Command]
	if !known || Command(step.Command) == CommandSession {
		return stored.Actor{}, nil, fmt.Errorf("session step: unknown command %q", step.Command)
	}
	actor, err := copyActor(current)
	if err != nil {
		return stored.Actor{}, nil, err
	}
	input, err := decodeStepInput(step)
	if err != nil {
		return stored.Actor{}, nil, err
	}
	var adapter sessionAdapter = sessionAdapters[step.Command]
	if adapter.fill != nil {
		if err := adapter.fill(ruleset, &actor, &step, input); err != nil {
			return stored.Actor{}, nil, err
		}
	}
	body, err := json.Marshal(input)
	if err != nil {
		return stored.Actor{}, nil, err
	}
	output, err := handler(ruleset, body)
	if err != nil {
		return stored.Actor{}, nil, err
	}
	encoded, err := json.Marshal(output)
	if err != nil {
		return stored.Actor{}, nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(encoded, &result); err != nil {
		return stored.Actor{}, nil, err
	}
	if adapter.write != nil {
		adapter.write(&actor, &step, input, result)
	}
	return actor, encoded, nil
}
