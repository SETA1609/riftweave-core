package attack

// BE_S24_04: the sequence of one attack action. A sequence holds the queue of strikes, the foes'
// hit points, the rolls, the rounds, and the AP budget; each strike steps through its methods
// retarget, load, roll, strike, and after (a drop, a carry, a free strike, Long Guard). `Run` is
// the set-up and a short loop. The methods take their rules from the table row (actions.go) and
// read the Input through a pointer; nothing here compares an action.

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/combat"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// The modifier targets and data keys a sequence reads.
const (
	targetBossStrike           = "boss_strike"
	targetMainhandPenalty      = "mainhand_penalty"
	targetOffhandPenalty       = "offhand_penalty"
	targetFullAttackStrikes    = "full_attack_strikes"
	targetFullAttackOffStrikes = "full_attack_off_strikes"
	targetReload               = "reload"
	targetUnarmedDamage        = "unarmed_damage"
	targetAttackRoll           = "attack_roll"
	targetSingleOpponent       = "attack_single_opponent"
	targetAfterParry           = "attack_after_parry"

	actionReload = "reload"
)

// sequence is the state of one attack action.
type sequence struct {
	ruleset *data.Ruleset
	input   Input
	rules   actionRules
	apply   modifier.Applier
	flags   []string
	// row is the attack sequence row the strikes are planned from (the shield bash's row when it
	// is made).
	row *data.AttackSequence
	// tier is the attacker's boss_strike tier, and bashing whether the strikes bash with the shield.
	tier    int64
	bashing bool
	main    hand
	off     hand
	foes    []combat.Defender
	// inReach is whether each foe is in melee reach; hitPoints is each foe's hit points so far.
	inReach      []bool
	hitPoints    []int64
	struckByMain []bool
	// counted is the rounds each counted ranged hand has, copied from the input.
	counted HandRounds
	queue   []planned
	// carries is how many carries are left, budget the AP left for reloads in a full attack.
	carries    int64
	budget     int64
	reloadBase int64
	reloads    int64
	stopped    int64
	// scissorLeft is whether the Scissor Cut has not yet landed on a foe.
	scissorLeft bool
	unarmed     int64
	// stance is the fighting stance's attack terms on every strike; afterParry is the one term for
	// the first main-hand strike after a parry.
	stance     []modifier.Modifier
	afterParry []modifier.Modifier
	rolls      []Roll
	result     Result
}

// swing is one strike as made: its foe, whether it was the Scissor Cut or a shield bash, and the
// outcome combat gave.
type swing struct {
	foe     int64
	scissor bool
	bash    bool
	outcome combat.Result
}

// begin sets the sequence up for the action, whose ruleset, input, and rules are set: the row it
// plans from (a shield bash may change it), the hands, and the strikes of the plan.
func (s *sequence) begin() error {
	input := &s.input
	ruleset := s.ruleset
	row := ruleset.AttackSequences.Covering(input.Loadout.Main, input.Loadout.Off)
	if row == nil {
		return &data.NoSequenceError{Loadout: input.Loadout}
	}
	s.row = row
	s.flags = modifier.Flags(input.Attacker.Modifiers, 0, nil)
	s.apply = *modifier.On(input.Attacker.Modifiers, ruleset.Origins)
	s.main = hand{
		other:      input.Loadout.Off,
		ranged:     slices.Contains(ruleset.AttackSequences.RangedHands, input.Loadout.Main),
		properties: input.Attacker.WeaponProperties, effects: input.Attacker.WeaponEffects,
		skill: input.Attacker.Skill, damage: input.Damage,
	}
	s.off = hand{
		other:      input.Loadout.Main,
		ranged:     slices.Contains(ruleset.AttackSequences.RangedHands, input.Loadout.Off),
		properties: input.Attacker.OffWeaponProperties, effects: input.Attacker.OffWeaponEffects,
		skill: input.Attacker.Skill, damage: input.Damage,
	}
	if input.Attacker.OffSkill != nil {
		s.off.skill = *input.Attacker.OffSkill
	}
	if input.OffDamage != nil {
		s.off.damage = *input.OffDamage
	}
	if err := s.bashSetUp(); err != nil {
		return err
	}
	strikes, actionPoints, err := s.planAll()
	if err != nil {
		return err
	}
	s.queue = strikes
	s.result = Result{Action: input.Action, Sequence: s.row.Key, AP: actionPoints, Strikes: []StrikeResult{}}
	return nil
}

// bashSetUp decides whether the strikes bash with the shield (Boss Strike): from its jab tier a
// jab with a shield is a bash, and from its attack tier the attack strikes with the shield too, as
// the row of a light off-hand weapon.
func (s *sequence) bashSetUp() error {
	tier, err := s.on(targetBossStrike)
	if err != nil {
		return err
	}
	s.tier = tier
	bash := &s.ruleset.AttackSequences.ShieldBash
	var needed int64 = bash.Tiers.Attack
	if s.rules.jab {
		needed = bash.Tiers.Jab
	}
	s.bashing = slices.Contains(bash.Off, s.input.Loadout.Off) && tier >= needed && s.rules.bashes
	if !s.bashing {
		return nil
	}
	if s.input.Attacker.ShieldDR == nil {
		return &data.MissingInputError{Subject: "a shield bash", Needs: "shield_dr"}
	}
	// The bash rolls on the Shields skill, never silently on the main-hand weapon's.
	if s.input.Attacker.OffSkill == nil {
		return &data.MissingInputError{Subject: "a shield bash", Needs: "off_skill"}
	}
	asLight := s.input.Loadout
	asLight.Off = bash.AsOff
	row := s.ruleset.AttackSequences.Covering(asLight.Main, asLight.Off)
	if row == nil {
		return &data.NoSequenceError{Loadout: asLight}
	}
	if s.rules.jab && s.input.AfterBlock && tier >= bash.Tiers.AfterBlock && row.Jab != nil {
		var cheap data.AttackSequence = *row
		var jab data.Jab = *row.Jab
		jab.AP = bash.AfterBlockAP
		cheap.Jab = &jab
		row = &cheap
	}
	s.row = row
	return nil
}

// decodeFoes reads each foe's combat state and whether it is in reach, and its hit points.
func (s *sequence) decodeFoes() error {
	count := len(s.input.Foes)
	s.foes = make([]combat.Defender, count)
	// inReach and struckByMain share one allocation: the first count are the reach, the rest the
	// foes a main-hand strike has hit.
	flags := make([]bool, 2*count)
	s.inReach, s.struckByMain = flags[:count:count], flags[count:]
	for index, encoded := range s.input.Foes {
		var reach struct {
			InReach *bool `json:"in_reach"`
		}
		if err := json.Unmarshal(encoded, &s.foes[index]); err != nil {
			return fmt.Errorf("foe %d: %w", index, err)
		}
		if err := json.Unmarshal(encoded, &reach); err != nil {
			return fmt.Errorf("foe %d: %w", index, err)
		}
		s.inReach[index] = reach.InReach == nil || *reach.InReach
	}
	s.hitPoints = make([]int64, count)
	for index := range s.foes {
		s.hitPoints[index] = s.foes[index].HitPoints
	}
	return nil
}

// aimStrikes names the foe each strike hits (aimTargets, aimFirst, or each foe in reach for the
// circle cut) and checks each aim.
func (s *sequence) aimStrikes() error {
	var aims []int64
	switch s.rules.aim {
	case aimFirst:
		aims = make([]int64, len(s.queue))
	case aimInReach:
		var near []planned
		for index := range s.foes {
			if s.inReach[index] {
				aims, near = append(aims, int64(index)), append(near, s.queue[index])
			}
		}
		s.queue = near
	default:
		aims = s.input.Targets
		if aims == nil {
			aims = make([]int64, len(s.queue))
		}
		if len(aims) != len(s.queue) {
			return fmt.Errorf("targets names %d foes for %d strikes", len(aims), len(s.queue))
		}
	}
	for index, aim := range aims {
		if err := s.checkAim(index, aim); err != nil {
			return err
		}
	}
	for index := range aims {
		s.queue[index].foe = aims[index]
	}
	return nil
}

// checkAim is an error when the strike at index cannot aim at the foe: not a foe, already down, or
// out of reach for a melee strike.
func (s *sequence) checkAim(index int, aim int64) error {
	if aim < 0 || aim >= int64(len(s.foes)) {
		return fmt.Errorf("target %d is not a foe in reach", aim)
	}
	if s.foes[aim].HitPoints == 0 {
		return fmt.Errorf("foe %d is already down", aim)
	}
	if !s.handOf(s.queue[index].hand).ranged && !s.inReach[aim] {
		return fmt.Errorf("foe %d is out of reach for a melee strike", aim)
	}
	return nil
}

// copyRounds copies the rounds each ranged hand the input counts has, so the sequence spends its own.
func (s *sequence) copyRounds() {
	if s.input.Ammunition == nil {
		return
	}
	s.copyRound(data.HandMain)
	s.copyRound(data.HandOff)
}

// copyRound copies one hand's rounds when the input counts them and the hand is ranged.
func (s *sequence) copyRound(kind data.Hand) {
	given := *s.input.Ammunition.of(kind)
	if given == nil || !s.handOf(kind).ranged {
		return
	}
	var copied combat.Ammunition = *given
	*s.counted.of(kind) = &copied
}

// reloadSetUp reads the reload action's cost and the modifier added to it.
func (s *sequence) reloadSetUp() error {
	reloadAction, err := s.ruleset.Actions.Actions.Require("action", actionReload)
	if err != nil {
		return err
	}
	reloadAdd, err := s.on(targetReload)
	if err != nil {
		return err
	}
	s.reloadBase = max(reloadAction.Cost+reloadAdd, 0)
	return nil
}

// ready is the last set-up: the budget, the carries, the stance's attack terms, the unarmed damage,
// the rolls, and the Scissor Cut.
func (s *sequence) ready() error {
	s.copyRounds()
	if s.rules.spareAP {
		s.budget = s.result.AP - s.row.AP
	}
	s.carries = s.carryCount()
	modifiers := s.input.Attacker.Modifiers
	s.stance = modifier.Target(modifiers, targetAttackRoll)
	if len(s.foes) == 1 {
		s.stance = append(s.stance, modifier.Target(modifiers, targetSingleOpponent)...)
	}
	if s.input.AfterParry {
		s.afterParry = modifier.Target(modifiers, targetAfterParry)
	}
	if s.input.Loadout.Main == string(data.HandEmpty) {
		unarmed, err := s.on(targetUnarmedDamage)
		if err != nil {
			return err
		}
		s.unarmed = unarmed
	}
	s.rolls = s.input.Rolls
	s.scissorLeft = s.rules.scissorCut && slices.Contains(s.flags, data.PropertyScissorCut)
	s.result.HP = s.hitPoints
	s.result.Zone = zoneOf(s.ruleset, s.input.Maneuver)
	return nil
}

// carryCount is the carries the sequence starts with: none for the circle cut, one for carry
// through, and every foe for a reaping arc.
func (s *sequence) carryCount() int64 {
	if !s.rules.carries {
		return 0
	}
	if slices.Contains(s.flags, string(data.ActionReapingArc)) {
		return math.MaxInt64
	}
	if slices.Contains(s.flags, data.PropertyCarryThrough) {
		return 1
	}
	return 0
}

// step runs one strike of the queue, and reports whether the ammunition ends the sequence.
func (s *sequence) step(index int) (bool, error) {
	if !s.retarget(index) {
		return false, nil
	}
	stop, err := s.load(index)
	if err != nil || stop {
		return stop, err
	}
	roll, err := s.roll()
	if err != nil {
		return false, err
	}
	made, err := s.strike(index, roll)
	if err != nil {
		return false, err
	}
	s.after(index, made)
	return false, nil
}

// on is the value of a modifier target for the attacker, and the first error it raised.
func (s *sequence) on(target string) (int64, error) {
	value := s.apply.To(target, 0)
	return value, s.apply.Err()
}

// handOf is the hand of the kind: the off hand, or else the main hand.
func (s *sequence) handOf(kind data.Hand) *hand {
	if kind == data.HandOff {
		return &s.off
	}
	return &s.main
}

// standingFor is the first foe a strike of the hand can reach, -1 when none.
func (s *sequence) standingFor(kind data.Hand) int64 {
	h := s.handOf(kind)
	for foe := range s.hitPoints {
		if h.reaches(s.hitPoints[foe], s.inReach[foe]) {
			return int64(foe)
		}
	}
	return -1
}

// retarget moves a strike whose foe is down to the first foe still standing that the hand reaches.
// It reports false when the strike is lost: no carry is left, or no foe stands.
func (s *sequence) retarget(index int) bool {
	strike := &s.queue[index]
	if s.hitPoints[strike.foe] != 0 {
		return true
	}
	standing := s.standingFor(strike.hand)
	if s.carries == 0 || standing < 0 {
		s.result.Lost++
		return false
	}
	s.carries--
	strike.carried = true
	if s.rules.carryRetargets {
		for later := index; later < len(s.queue); later++ {
			s.queue[later].foe = standing
		}
	}
	strike.foe = standing
	return true
}

// load spends the strike's round, reloading first when the hand is loading and the spare AP fits
// the reload. It reports true when an empty hand stops the sequence (a full attack).
func (s *sequence) load(index int) (bool, error) {
	strike := &s.queue[index]
	rounds := *s.counted.of(strike.hand)
	if rounds == nil {
		return false, nil
	}
	h := s.handOf(strike.hand)
	loaded := rounds.Loaded != nil && *rounds.Loaded
	if rounds.Rounds > 0 && h.isLoading() && !loaded && s.rules.reloadInside {
		cost := h.reloadCost(s.reloadBase, s.ruleset.AttackSequences.FullAttack.OneHandedReloadExtra)
		if s.budget >= cost {
			s.budget -= cost
			s.reloads++
			loaded = true
		}
	}
	if rounds.Rounds <= 0 || (h.isLoading() && !loaded) {
		if !s.rules.ammoStops {
			why := "must reload first"
			if rounds.Rounds <= 0 {
				why = "has no rounds left"
			}
			return false, fmt.Errorf("the %s-hand weapon %s", strike.hand, why)
		}
		s.stopped = int64(len(s.queue) - index)
		return true, nil
	}
	rounds.Rounds--
	if h.isLoading() {
		var spent bool
		rounds.Loaded = &spent
	}
	return false, nil
}

// roll takes the next roll of the input for the strike.
func (s *sequence) roll() (Roll, error) {
	if len(s.rolls) == 0 {
		return Roll{}, fmt.Errorf("the %s needs a roll for strike %d", s.input.Action, len(s.result.Strikes)+1)
	}
	roll := s.rolls[0]
	s.rolls = s.rolls[1:]
	return roll, nil
}

// strike makes the strike at index with the roll: its damage (a bash and the Scissor Cut change
// it), its modifiers, and combat's outcome.
func (s *sequence) strike(index int, roll Roll) (swing, error) {
	strike := s.queue[index]
	foe := strike.foe
	h := s.handOf(strike.hand)
	scissor := s.scissorLeft && strike.hand == data.HandOff && s.struckByMain[foe] && !s.bashing
	bash := s.bashing && strike.hand == data.HandOff
	damage := h.damage
	damageRoll := roll.Damage + s.unarmed
	if scissor {
		damageRoll *= 2
	}
	perks := s.input.Attacker.Perks
	if bash {
		// A shield has no weapon attribute, so no rider rides a bash (GD_S05_04).
		damage = Damage{Type: s.ruleset.AttackSequences.ShieldBash.DamageType}
		damageRoll = *s.input.Attacker.ShieldDR + roll.Damage
		perks = nil
	}
	defender := s.foes[foe]
	defender.HitPoints = s.hitPoints[foe]
	outcome, err := combat.Run(s.ruleset, combat.Input{
		Range: h.rangeOf(),
		Attacker: combat.Attacker{
			Skill: h.skill, Roll: roll.Attack, Attributes: s.input.Attacker.Attributes, Flags: s.input.Attacker.Flags,
			WeaponProperties: h.properties, WeaponEffects: h.effects, Perks: perks,
		},
		Defender:   defender,
		Damage:     combat.Damage{Roll: damageRoll, Type: damage.Type, Ability: damage.Ability},
		Modifiers:  s.strikeModifiers(strike),
		Situations: s.input.Situations,
		Summoning:  s.input.Summoning,
	})
	if err != nil {
		return swing{}, err
	}
	return swing{foe: foe, scissor: scissor, bash: bash, outcome: outcome}, nil
}

// strikeModifiers is the input's modifiers, the strike's own attack value, the stance's attack
// terms, and the after-parry term on the first main-hand strike that follows a parry.
func (s *sequence) strikeModifiers(strike planned) []modifier.Modifier {
	mods := slices.Clone(s.input.Modifiers)
	if strike.attack != 0 {
		mods = append(mods, modifier.Modifier{Target: targetAttackRoll, Operation: modifier.Add, Value: float64(strike.attack), Source: "strike:" + string(strike.hand)})
	}
	mods = append(mods, asAttackRoll(s.stance)...)
	if strike.hand == data.HandMain && len(s.afterParry) > 0 {
		mods = append(mods, asAttackRoll(s.afterParry)...)
		s.afterParry = nil
	}
	return mods
}

// asAttackRoll is the modifiers with their target renamed to the attack roll.
func asAttackRoll(mods []modifier.Modifier) []modifier.Modifier {
	var renamed []modifier.Modifier = make([]modifier.Modifier, len(mods))
	for index, mod := range mods {
		renamed[index] = mod
		renamed[index].Target = targetAttackRoll
	}
	return renamed
}

// after applies a strike's outcome: the Scissor Cut and the struck-by-main flags, the foe's hit
// points, the strike's result, a drop's free strike, and Long Guard's carry on a crit.
func (s *sequence) after(index int, made swing) {
	strike := s.queue[index]
	hit := made.outcome.Outcome == data.OutcomeHit
	if made.scissor && hit {
		s.scissorLeft = false
	}
	if hit && strike.hand == data.HandMain {
		s.struckByMain[made.foe] = true
	}
	dropped := s.hitPoints[made.foe] > 0 && made.outcome.HitPoints == 0
	s.hitPoints[made.foe] = made.outcome.HitPoints
	s.record(index, made, hit)
	if dropped {
		s.freeStrike(index, made.foe)
	}
	s.longGuard(index, made, dropped)
}

// record appends the strike's result: its outcome, its carry and free flags, and the weapon effects
// and the bash's stagger when they apply.
func (s *sequence) record(index int, made swing, hit bool) {
	strike := s.queue[index]
	h := s.handOf(strike.hand)
	outcome := made.outcome
	s.result.Strikes = append(s.result.Strikes, StrikeResult{
		Hand: strike.hand, Foe: made.foe, Attack: strike.attack, Outcome: outcome.Outcome, Target: outcome.Target,
		Margin: outcome.Margin, Crit: outcome.Critical, Damage: outcome.Damage, HP: outcome.HitPoints,
		Carried: strike.carried, Free: strike.free, Scissor: made.scissor && hit,
		Rider: outcome.Rider, Effects: outcome.Effects, Events: outcome.Events, Save: outcome.Save,
	})
	last := &s.result.Strikes[len(s.result.Strikes)-1]
	if len(h.effects) > 0 {
		var landed []json.RawMessage = []json.RawMessage{}
		if outcome.WeaponEffects != nil {
			landed = *outcome.WeaponEffects
		}
		last.WeaponEffects = &landed
	}
	if made.bash {
		var stagger int64
		if hit && s.tier >= s.ruleset.AttackSequences.ShieldBash.Tiers.Stagger {
			stagger = s.ruleset.AttackSequences.ShieldBash.StaggerAP
		}
		last.Bash, last.StaggerAP = true, &stagger
	}
}

// anyReachable is whether the hand can reach a foe still standing.
func (s *sequence) anyReachable(kind data.Hand) bool {
	h := s.handOf(kind)
	for foe := range s.hitPoints {
		if h.reaches(s.hitPoints[foe], s.inReach[foe]) {
			return true
		}
	}
	return false
}

// freeStrike is the free strike after a drop: the same hand strikes again at the dropped foe, when
// the drop was the last strike of the queue, a carry is left, and a foe still stands.
func (s *sequence) freeStrike(index int, foe int64) {
	if index != len(s.queue)-1 || s.carries <= 0 || !s.anyReachable(s.queue[index].hand) {
		return
	}
	strike := s.queue[index]
	s.queue = append(s.queue, planned{hand: strike.hand, attack: strike.attack, foe: foe, free: true})
}

// longGuard is Long Guard: a crit that leaves its foe standing carries as a drop would, to the first
// other standing foe the hand reaches.
func (s *sequence) longGuard(index int, made swing, dropped bool) {
	if !made.outcome.Critical || dropped || s.carries <= 0 || !slices.Contains(s.flags, data.PropertyCarryOnCrit) {
		return
	}
	other := s.otherStanding(s.queue[index].hand, made.foe)
	if other < 0 || s.aimedElsewhere(index, made.foe) {
		return
	}
	s.carries--
	s.carryOn(index, other)
}

// otherStanding is the first foe other than foe that the hand reaches, -1 when none.
func (s *sequence) otherStanding(kind data.Hand, foe int64) int64 {
	h := s.handOf(kind)
	for index := range s.hitPoints {
		if h.reaches(s.hitPoints[index], s.inReach[index]) && int64(index) != foe {
			return int64(index)
		}
	}
	return -1
}

// aimedElsewhere is whether the next strike is aimed at another foe than the one just struck, which
// holds the carry back (every action but the full attack).
func (s *sequence) aimedElsewhere(index int, foe int64) bool {
	return s.rules.aimHolds && index < len(s.queue)-1 && s.queue[index+1].foe != foe
}

// carryOn sends the carry to the other foe: every later strike of a full attack, the next strike of
// the others, or a free strike at the end of the queue.
func (s *sequence) carryOn(index int, other int64) {
	if index < len(s.queue)-1 {
		if s.rules.carryRetargets {
			for later := index + 1; later < len(s.queue); later++ {
				s.queue[later].foe = other
			}
			s.queue[index+1].carried = true
		} else {
			s.queue[index+1].foe, s.queue[index+1].carried = other, true
		}
		return
	}
	strike := s.queue[index]
	s.queue = append(s.queue, planned{hand: strike.hand, attack: strike.attack, foe: other, free: true, carried: true})
}

// finish is the last step of the result: the stamina, and the rounds the counted hands have left.
func (s *sequence) finish() {
	s.result.Stamina = s.result.AP * s.ruleset.StaminaPerAP
	if s.input.Ammunition == nil {
		return
	}
	s.settle(data.HandMain)
	s.settle(data.HandOff)
	counted := s.counted
	reloads := s.reloads
	stopped := s.stopped
	s.result.Ammunition, s.result.Reloads, s.result.Stopped = &counted, &reloads, &stopped
}

// settle sets a counted hand's loaded state for the result: none for a hand that does not load, and
// unloaded for one that does.
func (s *sequence) settle(kind data.Hand) {
	rounds := *s.counted.of(kind)
	if rounds != nil && !s.handOf(kind).isLoading() {
		rounds.Loaded = nil
	} else if rounds != nil && rounds.Loaded == nil {
		var spent bool
		rounds.Loaded = &spent
	}
}
