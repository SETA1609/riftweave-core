#!/usr/bin/env python3
"""Python reference for the kernel functions the golden vectors check.

One runner per kernel function, keyed by name in RUNNERS. Coefficients are read from
ruleset/data/, so a data change that breaks a rule fails a vector. The input and result
of each runner are listed in docs/core/vectors.md.
"""

import importlib
import json
import math
from dataclasses import dataclass
from enum import StrEnum
from functools import lru_cache
from pathlib import Path

from pydantic import ValidationError

import collection
import contract_models
import monster_reference
import validate
from bestiary_reference import run_bestiary
from casting_reference import cast_ap, run_casting, run_spellcraft, spell_cost, spell_row
from creation_reference import run_creation
from hazard_reference import run_hazard
from loot_reference import run_loot

RULESET = Path(__file__).resolve().parent.parent
DATA_DIR = RULESET / "data"


def load_data(rel_path):
    return json.loads((DATA_DIR / rel_path).read_text())


def summoning_modifiers(modifiers, active):
    """Resolve `while_summoning` for a holder whose summon state is known: with an active summon
    they hold while their source does (while_applied), without one they are dropped. A consumer
    that knows the holder's summons calls this once; live_modifiers drops unresolved ones."""
    resolved = []
    for modifier in modifiers:
        if modifier.get("duration") == "while_summoning":
            if not active:
                continue
            modifier = {**modifier, "duration": "while_applied"}
        resolved.append(modifier)
    return resolved


def live_modifiers(modifiers, elapsed_turns=0, removed_sources=()):
    """Step 1 of docs/core/modifier.md: drop removed sources, elapsed `turns` modifiers, and
    `while_summoning` modifiers that summoning_modifiers did not resolve."""
    live = []
    for modifier in modifiers:
        if modifier["source"] in removed_sources:
            continue
        if modifier.get("duration") == "while_summoning":
            continue
        if modifier.get("duration") == "turns" and elapsed_turns >= modifier["turns"]:
            continue
        live.append(modifier)
    return live


def origin_policies():
    """Stacking policy by origin ref, from ruleset/data/origins/core.json."""
    return {f"core:origin/{row['key']}": row["stack"] for row in load_data("origins/core.json")["origins"]}


def operation_of(modifier):
    """A modifier's operation (docs/core/modifier.md)."""
    return modifier["operation"]


def strongest(group):
    """The strongest bonus and the strongest penalty of one group, in list order.

    A group is (index, modifier) pairs with one operation. `set` is not ranked: the latest wins.
    For add and resist the neutral value is 0; for multiply it is 1.
    """
    if operation_of(group[0][1]) == "set":
        return [group[-1]]
    neutral = 1 if operation_of(group[0][1]) == "multiply" else 0
    bonuses = [pair for pair in group if pair[1]["value"] > neutral]
    penalties = [pair for pair in group if pair[1]["value"] < neutral]
    kept = []
    if bonuses:
        kept.append(max(bonuses, key=lambda pair: pair[1]["value"]))
    if penalties:
        kept.append(min(penalties, key=lambda pair: pair[1]["value"]))
    return kept


def _keep_strongest(pairs, key):
    groups = {}
    for pair in pairs:
        groups.setdefault(key(pair[1]), []).append(pair)
    return sorted((kept for group in groups.values() for kept in strongest(group)), key=lambda pair: pair[0])


def dedupe_modifiers(modifiers):
    """Steps 2 and 3: same origin, source, target, and operation keeps the strongest; then, for a
    `highest` origin, same origin, target, and operation keeps the strongest bonus and penalty."""
    policies = origin_policies()
    pairs = _keep_strongest(
        list(enumerate(modifiers)),
        lambda m: (m.get("origin"), m["source"], m["target"], operation_of(m)),
    )
    highest = [pair for pair in pairs if "origin" in pair[1] and policies[pair[1]["origin"]] == "highest"]
    rest = [pair for pair in pairs if pair not in highest]
    highest = _keep_strongest(highest, lambda m: (m["origin"], m["target"], operation_of(m)))
    return [m for _, m in sorted(rest + highest, key=lambda pair: pair[0])]


def apply_modifiers(value, modifiers, elapsed_turns=0, removed_sources=()):
    """Steps 1 to 6 for one numeric target: expire, dedupe, origin, add, multiply (floored), set.

    The caller passes the modifiers of one target; grant and resist carry no number here.
    """
    numeric = [
        m
        for m in dedupe_modifiers(live_modifiers(modifiers, elapsed_turns, removed_sources))
        if operation_of(m) in ("add", "multiply", "set")
    ]
    value += sum(m["value"] for m in numeric if operation_of(m) == "add")
    factor = 1
    for m in numeric:
        if operation_of(m) == "multiply":
            factor *= m["value"]
    if factor != 1:
        value = math.floor(value * factor)
    sets = [m["value"] for m in numeric if operation_of(m) == "set"]
    if sets:
        value = sets[-1]
    return value


def granted_flags(modifiers, elapsed_turns=0, removed_sources=()):
    """Flags that at least one live grant names."""
    live = live_modifiers(modifiers, elapsed_turns, removed_sources)
    return sorted({m["target"] for m in live if operation_of(m) == "grant"})


def apply_resist(amount, tag, modifiers, elapsed_turns=0, removed_sources=()):
    """A packet's amount after every live resist on its tag, never below zero."""
    live = dedupe_modifiers(live_modifiers(modifiers, elapsed_turns, removed_sources))
    resist = sum(m["value"] for m in live if operation_of(m) == "resist" and m["target"] == tag)
    return max(amount - resist, 0)


def run_modifiers(vector):
    # The one while_summoning rule, in the shared live step (docs/core/modifier.md).
    modifiers = summoning_modifiers(vector.get("modifiers", []), bool(vector.get("summoning")))
    elapsed = vector.get("elapsed_turns", 0)
    removed = vector.get("removed_sources", [])
    target = vector.get("target")
    own = [m for m in modifiers if target is None or m["target"] == target]
    result = {
        "value": apply_modifiers(vector["value"], own, elapsed, removed),
        "flags": granted_flags(modifiers, elapsed, removed),
    }
    if "packet" in vector:
        packet = vector["packet"]
        result["packet"] = apply_resist(packet["amount"], packet["tag"], modifiers, elapsed, removed)
    return result


DURATION_PERMANENT = "permanent"
COUNTED_DURATIONS = ("turns", "uses")
DURATIONS = COUNTED_DURATIONS + ("while_equipped", "while_applied", DURATION_PERMANENT)


def held_duration(event):
    """The duration an apply event names: {duration, count}, or the error text (docs/core/rest.md#how-long-a-condition-lasts)."""
    duration = event.get("duration", DURATION_PERMANENT)
    if duration not in DURATIONS:
        return f"{duration} is not a duration"
    if duration in COUNTED_DURATIONS:
        return {"duration": duration, "count": event["count"]} if "count" in event else f"a duration of {duration} needs a count"
    return f"a duration of {duration} takes no count" if "count" in event else {"duration": duration}


def run_conditions(vector):
    """Apply effect and remove events to an actor's conditions, then read its values and flags."""
    rows = {row["key"]: row for row in load_data("conditions/core.json")["conditions"]}
    active = dict(vector.get("conditions", {}))
    # What each held condition lasts (docs/core/rest.md#how-long-a-condition-lasts): permanent when none is recorded.
    held = {key: dict(vector.get("held", {}).get(key, {"duration": DURATION_PERMANENT})) for key in active}
    for event in vector.get("events", []):
        if "remove" in event:
            key = event["remove"].rsplit("/", 1)[-1]
            active.pop(key, None)
            held.pop(key, None)
            continue
        duration = held_duration(event)
        if isinstance(duration, str):
            return {"error": duration}
        effect = event["effect"]
        for key, row in rows.items():
            if effect in row.get("removed_by", []):
                active.pop(key, None)
                held.pop(key, None)
        for key, row in rows.items():
            if effect in row.get("applied_by", []):
                cap = row.get("max_stacks", 1) if row.get("stacking") else 1
                active[key] = min(active.get(key, 0) + 1, cap)
                if "duration" in event or key not in held:
                    held[key] = duration
    modifiers = list(vector.get("modifiers", []))
    for key in active:
        modifiers.extend(rows[key]["modifiers"])
    values = {
        target: apply_modifiers(base, [m for m in modifiers if m["target"] == target])
        for target, base in vector.get("base", {}).items()
    }
    return {"conditions": dict(sorted(active.items())), "held": dict(sorted(held.items())), "flags": granted_flags(modifiers), "values": values}


def run_resolution(vector):
    rules = load_data("resolution/core.json")["resolution"]
    actor = vector["actor"]
    skills = actor["skills"]
    skill = vector.get("skill")
    if skill is None:
        if len(skills) != 1:
            raise ValueError("actor has several skills; name one with `skill`")
        (skill,) = skills
    bonus = apply_modifiers(0, [m for m in vector.get("modifiers", []) if operation_of(m) == "add"])
    target = skills[skill] + bonus
    if rules["target_cap"] is not None:
        target = min(target, rules["target_cap"])
    roll = vector["roll"]
    fumble_at = rules["fumble_at"]
    success = roll <= target and roll < fumble_at
    luck = actor.get("attributes", {}).get("lck", 0)
    window = rules["crit_window"] + luck // rules["crit_window_per_two_luck"]
    tags = []
    if success and roll <= window:
        tags.append("crit")
    if roll >= fumble_at:
        tags.append("fumble")
    return {
        "target": target,
        "success": success,
        "margin": target - roll if success else None,
        "tags": tags,
    }


AP_TARGET = "ap"


TEMPLATE_PREFIX = "core:template/"


def with_templates(vector):
    """The actor's held character templates applied (docs/core/templates.md): attributes added,
    then the templates' modifiers and their granted perks' modifiers joined to modifiers. Two in
    one family raise ValueError."""
    held = vector.get("templates", [])
    if not held:
        return vector
    rows = {TEMPLATE_PREFIX + row["key"]: row for row in load_data("character_templates/core.json")["character_templates"]}
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    attributes = dict(vector["actor"].get("attributes", {}))
    modifiers = list(vector.get("modifiers", []))
    families = {}
    for entry in held:
        row = rows.get(entry["template"])
        if row is None:
            raise ValueError(f"{entry['template']} is not a character template")
        if row["family"] in families:
            raise ValueError(f"{families[row['family']]} and {row['key']} share the {row['family']} family")
        families[row["family"]] = row["key"]
        for ability, value in row["attributes"].items():
            attributes[ability] = attributes.get(ability, 0) + value
        modifiers += row["modifiers"]
        for perk in row["perks"]:
            modifiers += emit_perk(features[perk["perk"].rsplit("/", 1)[-1]], perk.get("rank", 1))
    return {**vector, "actor": {**vector["actor"], "attributes": attributes}, "modifiers": modifiers}


TEMPLATE_TAKE, TEMPLATE_REMOVE = "take", "remove"
TEMPLATE_BY_PLAYER = "player"
HOW_GRANTED, HOW_OUTSIDE_RULES = "granted", "outside_rules"


def run_character_template(vector):
    """Take on or remove a character template (docs/core/templates.md#taking-one-on): the GM
    grants one; a player takes one only outside the rules; one per family holds either way."""
    rows = {TEMPLATE_PREFIX + row["key"]: row for row in load_data("character_templates/core.json")["character_templates"]}
    held = list(vector.get("templates", []))
    ref = vector["template"]
    refs = [entry["template"] for entry in held]
    if vector["operation"] == TEMPLATE_REMOVE:
        if ref not in refs:
            return {"error": f"{ref} is not held"}
        return {"templates": [entry for entry in held if entry["template"] != ref]}
    if ref not in rows:
        return {"error": f"{ref} is not a character template"}
    if ref in refs:
        return {"error": f"{ref} is already held"}
    if "by" not in vector:
        return {"error": "take needs by: gm or player"}
    outside = vector.get("outside_rules", False)
    if vector["by"] == TEMPLATE_BY_PLAYER and not outside:
        return {"error": "a player cannot take a template by the rules: the GM grants it, or it is taken outside the rules"}
    family = rows[ref]["family"]
    for other in refs:
        if other in rows and rows[other]["family"] == family:
            return {"error": f"the {family} family is held by {other}"}
    return {"templates": held + [{"template": ref, "how": HOW_OUTSIDE_RULES if outside else HOW_GRANTED}]}


def run_derived(vector):
    try:
        vector = with_templates(vector)
    except ValueError as error:
        return {"error": str(error)}
    actor = vector["actor"]
    attributes = actor.get("attributes", {})
    level = actor.get("level", 1)
    modifiers = vector.get("modifiers", [])
    growth = actor.get("growth", {})
    result = {}
    for stat in load_data("derived/core.json")["derived"]:
        attribute = attributes.get(stat["attribute"], 0)
        attribute_term = (attribute * stat["per_point"]) // stat.get("per_point_divisor", 1)
        value = (
            stat["base"]
            + attribute_term
            + level * (attribute * stat["per_level_attribute"] + stat["per_level_flat"])
            + growth.get(stat["key"], 0)
        )
        own = [m for m in modifiers if m.get("target") == stat["key"]]
        result[stat["key"]] = apply_modifiers(value, own)
    # The derived ap is the action pool, kept between its floor and cap (GD_S19_07).
    pool_rules = load_data("actions/core.json")["pool"]
    result[AP_TARGET] = min(max(result[AP_TARGET], pool_rules["floor"]), pool_rules["cap"])
    return result


def evaluate_formula(node, attributes, variables=None):
    """Evaluate a formula tree: literal, attribute, variable, and the operations add, subtract,
    multiply, divide (floor)."""
    if "literal" in node:
        return node["literal"]
    if "attribute" in node:
        return attributes[node["attribute"]]
    if "variable" in node:
        return (variables or {})[node["variable"]]
    operation = node["operation"]
    arguments = [evaluate_formula(argument, attributes, variables) for argument in node["arguments"]]
    if operation == "add":
        return sum(arguments)
    if operation == "subtract":
        first, *rest = arguments
        return first - sum(rest)
    if operation == "multiply":
        product = 1
        for argument in arguments:
            product *= argument
        return product
    if operation == "divide":
        numerator, denominator = arguments
        return numerator // denominator
    raise NotImplementedError(f"formula operation {operation!r} has no reference")


def run_formula(vector):
    if "expression" in vector:
        expression = vector["expression"]
    else:
        expression = load_data(f"formulas/{vector['formula']}.json")["expression"]
    attributes = vector.get("actor", {}).get("attributes", {})
    return {"value": evaluate_formula(expression, attributes, vector.get("variables"))}


KIND_ACTION = "action"
KIND_ATTACK = "attack"
KIND_MANEUVER = "maneuver"
KIND_STANCE = "stance"
KIND_SPELL = "spell"
KIND_ORDER = "order"
KINDS = (KIND_ACTION, KIND_ATTACK, KIND_MANEUVER, KIND_STANCE, KIND_SPELL, KIND_ORDER)
UNLOCK_KINDS = {KIND_MANEUVER: KIND_MANEUVER, KIND_STANCE: KIND_STANCE}  # the unlock ref's category is the kind

WHY_LOADOUT = "loadout"
WHY_CONDITION = "condition"
WHY_NO_SUMMON = "no_summon"
WHY_AP = "ap"
WHY_MANA = "mana"
WHY_STAMINA = "stamina"

KEY_ATTACK = "attack"
KEY_JAB = "jab"
KEY_FULL_ATTACK = "full_attack"
KEY_CIRCLE_CUT = "circle_cut"
KEY_CAST = "cast"
KEY_COMMAND = "command"
KEY_BLOCK = "block"
KEY_STAND_UP = "stand_up"
ACTION_EXCLUDED = (KEY_ATTACK, KEY_JAB, KEY_FULL_ATTACK, KEY_CIRCLE_CUT, KEY_CAST, KEY_COMMAND)
FLAG_PRONE = "prone"
GRANT_CIRCLE_CUT = "can_circle_cut"
BLOCK_OFF_HANDS = ("shield", "buckler")
RANGE_MELEE = "melee"
RANGE_RANGED = "ranged"


@dataclass
class ActionMenu:
    """The inputs and the data rows one action menu is built from (docs/core/actions.md#the-action-menu)."""

    loadout: dict
    sequence: dict
    ap: int
    stamina: object
    mana: object
    summons: int
    turn_start: bool
    flags: set
    modifiers: list
    actions: list
    costs: dict
    per_ap: int
    guard_per_ap: int
    maneuvers: list
    stances: list
    spells: list
    stance_rules: dict
    cast_rules: dict
    extra_ap: int
    circle_cut_main: list
    ranged_hands: list
    grants_circle_cut: bool
    commands: bool


def _named(rows, key, what):
    if key not in rows:
        raise LookupError(f'{what} "{key}" is not defined')
    return rows[key]


def _build_menu(vector, sequence):
    """Read the actor's perks, spells, and the rows the menu needs; LookupError for an undefined one."""
    import validate  # validate resolves spell bases (a spell may be a template); it does not import this module

    actions = load_data("actions/core.json")
    attacks = load_data("attack_sequences/core.json")
    actor = vector["actor"]
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    held = []
    for ref, rank in held_refs(actor.get("perks")) or []:
        key = ref.rsplit("/", 1)[-1]
        if key not in features:
            raise LookupError(f'perk "{ref}" is not defined')
        held.append((features[key], rank))
    perk_modifiers = [m for feature, rank in held for m in emit_perk(feature, rank)]
    unlocked = {KIND_MANEUVER: set(), KIND_STANCE: set()}
    for feature, rank in held:
        for ref in feature.get("unlocks", []):
            category, key = ref.removeprefix("core:").split("/", 1)
            if category in UNLOCK_KINDS and rank >= feature.get("unlocks_at_rank", {}).get(ref, 1):
                unlocked[UNLOCK_KINDS[category]].add(key)
    maneuver_rows = {row["key"]: row for row in load_data("maneuvers/core.json")["maneuvers"]}
    stances = load_data("stances/core.json")
    stance_rows = {row["key"]: row for row in stances["stances"]}
    spell_rows = validate.load_spells(DATA_DIR / "spells/core.json")["spells"]
    spells = [spell_row(spell_rows, ref.rsplit("/", 1)[-1]) for ref in actor.get("spells", [])]
    modifiers = perk_modifiers + vector.get("modifiers", [])
    return ActionMenu(
        loadout=vector["loadout"],
        sequence=sequence,
        ap=vector["ap"],
        stamina=vector.get("stamina"),
        mana=vector.get("mana"),
        summons=vector.get("summons", 0),
        turn_start=vector.get("turn_start", False),
        flags=set(actor.get("flags", [])),
        modifiers=modifiers,
        actions=actions["actions"],
        costs={row["key"]: row["cost"] for row in actions["actions"]},
        per_ap=actions["stamina_per_ap"],
        guard_per_ap=actions["pool"]["guard_per_ap"],
        maneuvers=[_named(maneuver_rows, key, "maneuver") for key in sorted(unlocked[KIND_MANEUVER])],
        stances=[_named(stance_rows, key, "stance") for key in sorted(unlocked[KIND_STANCE])],
        spells=sorted(spells, key=lambda row: row["key"]),
        stance_rules=stances["rules"],
        cast_rules=load_data("casting/core.json")["casting"],
        extra_ap=attacks["full_attack"]["min_extra_ap"],
        circle_cut_main=attacks["circle_cut"]["main"],
        ranged_hands=attacks["ranged_hands"],
        grants_circle_cut=GRANT_CIRCLE_CUT in granted_flags(modifiers),
        commands=any("command" in feature for feature, _ in held),
    )


def _costed(menu, key, base):
    """An entry's AP: its base after the modifiers on its own key, never below 0."""
    return max(apply_modifiers(base, [m for m in menu.modifiers if m["target"] == key]), 0)


def _menu_entry(menu, key, kind, ap, gates=(), spell_mana=None, **extra):
    """One entry. The gates are (why, failed) pairs checked first, in order; then the AP left, the
    mana given (spells), and the stamina given. The first that applies is the why."""
    stamina = ap * menu.per_ap
    tests = [*gates, (WHY_AP, ap > menu.ap)]
    if spell_mana is not None:
        tests.append((WHY_MANA, menu.mana is not None and spell_mana > menu.mana))
        extra["mana"] = spell_mana
    if menu.stamina is not None:
        tests.append((WHY_STAMINA, stamina > menu.stamina))
    why = next((reason for reason, failed in tests if failed), None)
    entry = {"key": key, "kind": kind, "ap": ap, "stamina": stamina, **extra, "available": why is None}
    if why is not None:
        entry["why"] = why
    return entry


def _no_gates(menu):
    return ()


ACTION_GATES = {
    KEY_BLOCK: lambda menu: ((WHY_LOADOUT, menu.loadout["off"] not in BLOCK_OFF_HANDS),),
    KEY_STAND_UP: lambda menu: ((WHY_CONDITION, FLAG_PRONE not in menu.flags),),
}


def _action_entries(menu):
    entries = []
    for row in menu.actions:
        key = row["key"]
        if key in ACTION_EXCLUDED:
            continue
        # aimed is the attack's AP plus its own (adds_to: attack).
        base = menu.sequence["ap"] + row["cost"] if row.get("adds_to") == KEY_ATTACK else row["cost"]
        gates = ACTION_GATES.get(key, _no_gates)(menu)
        entries.append(_menu_entry(menu, key, KIND_ACTION, _costed(menu, key, base), gates))
    return entries


def _attack_entries(menu):
    sequence, jab = menu.sequence, menu.sequence.get("jab")
    full = sequence["ap"] + menu.extra_ap
    specs = [
        (KEY_ATTACK, sequence["ap"], ()),
        (KEY_JAB, jab["ap"] if jab else menu.costs[KEY_JAB], ((WHY_LOADOUT, jab is None),)),
        (KEY_FULL_ATTACK, full, ()),
    ]
    if menu.grants_circle_cut:
        specs.append((KEY_CIRCLE_CUT, full, ((WHY_LOADOUT, menu.loadout["main"] not in menu.circle_cut_main),)))
    return [_menu_entry(menu, key, KIND_ATTACK, _costed(menu, key, base), gates) for key, base, gates in specs]


def _maneuver_entries(menu):
    range_ = RANGE_RANGED if menu.loadout["main"] in menu.ranged_hands else RANGE_MELEE
    entries = []
    for row in menu.maneuvers:
        wanted = row.get("weapon_properties")
        held_properties = set(menu.loadout.get("weapon_properties", []))
        misfit = range_ not in row.get("ranges", [range_]) or bool(wanted) and not set(wanted) & held_properties
        ap, _ = maneuver_cost(row, menu.loadout)
        entries.append(_menu_entry(menu, row["key"], KIND_MANEUVER, ap, ((WHY_LOADOUT, misfit),), attack=row.get("attack", 0)))
    return entries


def _stance_entries(menu):
    ap = menu.stance_rules["turn_start_ap"] if menu.turn_start else menu.stance_rules["mid_turn_ap"]
    return [
        _menu_entry(menu, row["key"], KIND_STANCE, ap, ((WHY_LOADOUT, stance_misfit(row, menu.loadout) is not None),))
        for row in menu.stances
    ]


def _spell_entries(menu):
    return [
        _menu_entry(menu, row["key"], KIND_SPELL, cast_ap(row, menu.modifiers, menu.cast_rules), spell_mana=spell_cost(row))
        for row in menu.spells
    ]


def _order_entries(menu):
    if not menu.commands:
        return []
    gates = ((WHY_NO_SUMMON, menu.summons < 1),)
    return [_menu_entry(menu, KEY_COMMAND, KIND_ORDER, _costed(menu, KEY_COMMAND, menu.costs[KEY_COMMAND]), gates)]


BUILDERS = {
    KIND_ACTION: _action_entries,
    KIND_ATTACK: _attack_entries,
    KIND_MANEUVER: _maneuver_entries,
    KIND_STANCE: _stance_entries,
    KIND_SPELL: _spell_entries,
    KIND_ORDER: _order_entries,
}


def run_action_menu(vector):
    """What the actor can do on its turn and what each costs (docs/core/actions.md#the-action-menu):
    entries by kind (action, attack, maneuver, stance, spell, order), each with ap, stamina, mana
    for a spell, attack for a maneuver, available, and a why when it is not; and end_turn."""
    loadout = vector["loadout"]
    sequence = attack_sequence_of(loadout)
    if sequence is None:
        return {"error": no_sequence_error(loadout)}
    try:
        menu = _build_menu(vector, sequence)
    except LookupError as error:
        return {"error": str(error)}
    entries = [entry for kind in KINDS for entry in BUILDERS[kind](menu)]
    position = {row["key"]: index for index, row in enumerate(menu.actions)}
    entries.sort(key=lambda e: (KINDS.index(e["kind"]), position.get(e["key"], len(position)), e["key"]))
    return {
        "entries": entries,
        "end_turn": {"held": menu.ap, "guard": menu.ap * menu.guard_per_ap},
    }


def run_actions(vector):
    data = load_data("actions/core.json")
    pool_rules = data["pool"]
    costs = {action["key"]: action["cost"] for action in data["actions"]}
    attribute = vector["actor"]["attributes"][pool_rules["attribute"]]
    pool = pool_rules["base"] + (attribute * pool_rules["per_point"]) // pool_rules["per_point_divisor"]
    modifiers = vector.get("modifiers", [])
    # Modifiers on ap change the pool, kept between its floor and cap (GD_S19_07).
    pool = min(max(apply_modifiers(pool, [m for m in modifiers if m["target"] == AP_TARGET]), pool_rules["floor"]), pool_rules["cap"])
    cost = sum(
        max(apply_modifiers(costs[key], [m for m in modifiers if m["target"] == key]), 0)
        for key in vector.get("actions", [])
    )
    # Held AP (docs/core/actions.md#held-ap): what is left at the end of the turn guards until the
    # next one, may pay overwatch (Trigger Watch, GD_S17_06), and at most pool.carry of it carries.
    carried, held_spent = vector.get("carried", 0), vector.get("held_spent", 0)
    if carried > pool_rules["carry"]:
        return {"error": f'carried {carried} is more than pool.carry {pool_rules["carry"]}'}
    available = min(pool + carried, pool_rules["cap"])
    # A fight's first turn (docs/core/actions.md#pool, GD_S19_06): pool - less, at least minimum
    # and at most the pool; an ambusher's surprise round has the full pool. Nothing carries in.
    start = vector.get("start")
    if start is not None and carried:
        return {"error": "a fight starts with no carried AP"}
    if start == "combat":
        rule = pool_rules["combat_start"]
        available = min(max(pool - rule["less"], rule["minimum"]), pool)
    elif start == "surprise":
        available = min(pool, pool_rules["cap"])
    held = max(available - cost, 0)
    if held_spent > held:
        return {"error": f"held_spent {held_spent} is more than the {held} AP held"}
    left = held - held_spent
    carry = min(left, pool_rules["carry"])
    # One cost on two clocks: a real-time client pays AP times stamina_per_ap (docs/core/actions.md).
    result = {
        "pool": pool, "cost": cost, "stamina": cost * data["stamina_per_ap"],
        "available": available, "held": held, "guard": left * pool_rules["guard_per_ap"],
        "carry": carry, "next_pool": min(pool + carry, pool_rules["cap"]),
    }
    if "speed" in vector:
        # How far a move goes (docs/core/actions.md#how-far-a-move-goes): each action with a
        # speed_divisor covers floor(speed / speed_divisor) squares; modifiers change only its AP.
        divisors = {action["key"]: action["speed_divisor"] for action in data["actions"] if "speed_divisor" in action}
        result["squares"] = sum(vector["speed"] // divisors[key] for key in vector.get("actions", []) if key in divisors)
    return result


def run_rest(vector):
    """Apply one rest occasion: refill or fraction per resource, then clear timed conditions."""
    occasion = next(o for o in load_data("rest/core.json")["rest"] if o["key"] == vector["occasion"])
    maxima = run_derived(vector)
    maxima["stamina"] = vector.get("max", {}).get("stamina", 0)
    result = {resource: amount for resource, amount in vector["current"].items()}
    # The held durations, with the caller's `conditions` list as an override (docs/core/rest.md#how-long-a-condition-lasts).
    held = {**vector.get("held", {}), **{c["key"]: {"duration": c["duration"]} for c in vector.get("conditions", [])}}
    for row in occasion["recovery"]:
        resource, mode = row["resource"], row["mode"]
        if resource == "conditions":
            if mode == "clear":
                held = {key: kept for key, kept in held.items() if kept["duration"] not in row["durations"]}
        elif resource == "toxicity":
            if mode == "empty" and "toxicity" in result:
                result["toxicity"] = 0
        elif resource == "food":
            continue  # read below, after the pools
        elif mode == "full":
            result[resource] = maxima[resource]
        elif mode == "fraction":
            gain = maxima[resource] * row["numerator"] // row["denominator"]
            result[resource] = min(maxima[resource], result[resource] + gain)
    result["conditions"] = list(held)
    result["held"] = held
    # Food at rest (docs/core/rest.md#food-at-rest): the occasion's food row, then the meal.
    running = vector.get("running", {})
    ticks, held = list(running.get("ticks", [])), list(running.get("modifiers", []))
    food = next((row["mode"] for row in occasion["recovery"] if row["resource"] == "food"), "none")
    if food == "clear":
        ticks = [t for t in ticks if t["origin"] != FOOD_ORIGIN]
        held = [m for m in held if m["origin"] != FOOD_ORIGIN]
    refused = []
    if "meal" in vector:
        items = {row["key"]: row for row in load_data("equipment/consumables.json")["equipment"]}
        meal = items.get(vector["meal"])
        if meal is None or meal["type"] != "food":
            refused.append(vector["meal"])
        else:
            pools = ("hp", "mp", "stamina")
            eaten = run_consume({"current": {p: result[p] for p in pools}, "max": {p: maxima[p] for p in pools},
                                 "events": [{"item": vector["meal"]}]})
            result.update({p: eaten[p] for p in pools})
            ticks = [t for t in ticks if t["origin"] != FOOD_ORIGIN] + eaten["ticks"]
            held = [m for m in held if m["origin"] != FOOD_ORIGIN] + eaten["modifiers"]
    result["running"] = {"ticks": ticks, "modifiers": held}
    result["refused"] = refused
    return result


FOOD_ORIGIN = "core:origin/food"


def to_copper(economy, cost):
    value = {d["unit"]: d["value"] for d in economy["currency"]["denominations"]}
    return cost["quantity"] * value[cost["unit"]]


def run_economy(vector):
    """`convert` a cost to copper, or price one `trade` (buy or sell) with an optional barter check."""
    economy = load_data("economy/core.json")
    op = vector["operation"]
    if op == "convert":
        return {"cp": to_copper(economy, vector["cost"])}
    if op != "trade":
        raise ValueError(f"economy operation {op!r} is not defined")
    rules = economy["barter"]
    merchant = next(m for m in economy["merchants"] if m["key"] == vector["merchant"])
    buying = vector["side"] == "buy"
    shift = 0
    if "barter" in vector:
        check = run_resolution(
            {
                "actor": {"skills": {rules["skill"]: vector["barter"]["skill_value"]}},
                "roll": vector["barter"]["roll"],
            }
        )
        if "fumble" in check["tags"]:
            shift = -rules["fumble_penalty"]
        elif check["success"]:
            shift = min(rules["max_shift"], check["margin"] // rules["margin_divisor"])
    percent = merchant["buy_percent"] - shift if buying else merchant["sell_percent"] + shift
    base_cp = to_copper(economy, vector["item_cost"])
    price = evaluate_formula(
        load_data("formulas/price.json")["expression"],
        {},
        {"base_cp": base_cp, "value_percent": vector.get("value_percent", 100), "percent": percent},
    )
    return {"base_cp": base_cp, "shift": shift, "percent": percent, "price_cp": price}


def situation_modifiers(vector, delivery):
    """Step 0 of docs/core/combat.md: the attack modifiers of every situation that applies,
    and the called-shot row. A situation that forbids the range raises ValueError."""
    data = load_data("combat/situations.json")
    rows = {row["key"]: row for row in data["situations"]}
    range_ = vector.get("range", "melee")
    flags = {
        "attacker": set(vector["attacker"].get("flags", [])),
        "defender": set(vector["defender"].get("flags", [])),
    }
    applied = [rows[key] for key in vector.get("situations", [])]
    for row in data["situations"]:
        side, flag = next(iter(row.get("when", {}).items()), (None, None))
        if side is not None and flag in flags[side] and row not in applied:
            applied.append(row)
    modifiers = []
    for row in applied:
        if range_ in row.get("forbids", []):
            raise ValueError(f"{row['key']} forbids a {range_} attack")
        if delivery in row.get("deliveries", ["single", "area", "instant"]):
            modifiers.extend(row.get(range_, []))
    # A row's `adds`: the attacker's modifiers on that target join the attack while the row applies.
    for row in applied:
        if "adds" in row:
            modifiers.extend({**m, "target": "attack_roll"} for m in vector.get("modifiers", []) if m["target"] == row["adds"])
    called = None
    if "called_shot" in vector:
        called = next(c for c in data["called_shots"] if c["key"] == vector["called_shot"])
        if called["attack"]:
            modifiers.append({"target": "attack_roll", "operation": "add", "value": called["attack"], "source": f"called_shot:{called['key']}"})
    return modifiers, called


def maneuver_of(vector):
    """The maneuver the attack is performed with (docs/core/actions.md#maneuvers), checked
    against the attack's range and the weapon's properties. None without one; a maneuver that
    does not fit raises ValueError."""
    if "maneuver" not in vector:
        return None
    rows = {row["key"]: row for row in load_data("maneuvers/core.json")["maneuvers"]}
    key = vector["maneuver"]
    if key not in rows:
        raise ValueError(f'maneuver "{key}" is not defined')
    row = rows[key]
    check_maneuver(row, COMMAND_COMBAT, held_refs(vector["attacker"].get("perks")), vector["attacker"].get("maneuvers"))
    range_ = vector.get("range", "melee")
    if range_ not in row.get("ranges", [range_]):
        raise ValueError(f"{key} needs " + " or ".join(f"a {r} attack" for r in row["ranges"]))
    properties = vector["attacker"].get("weapon_properties", [])
    wanted = row.get("weapon_properties")
    if wanted and not set(wanted) & set(properties):
        raise ValueError(f"{key} needs " + " or ".join(f"a {p} weapon" for p in wanted))
    if "range_normal_min" in row:
        if "range_normal" not in vector["attacker"]:
            raise ValueError(f"{key} needs attacker.range_normal")
        if vector["attacker"]["range_normal"] < row["range_normal_min"]:
            raise ValueError(f"{key} needs a weapon with range_normal {row['range_normal_min']} or more")
    if row.get("still") and vector.get("moved"):
        raise ValueError(f"{key} needs no move this turn")
    return row


COMMAND_COMBAT = "combat"
COMMAND_ATTACK_SEQUENCE = "attack_sequence"
COMMAND_OVERWATCH = "overwatch"
MANEUVER_PREFIX = "core:maneuver/"


def held_refs(perks):
    """Held perks as (ref, rank): a bare ref (combat, attack_sequence) is held at rank 1, a held
    perk { perk, rank } at its rank. None when the input names no perks."""
    if perks is None:
        return None
    return [(perk, 1) if isinstance(perk, str) else (perk["perk"], perk.get("rank", 1)) for perk in perks]


def check_maneuver(row, command, perks, maneuvers):
    """A maneuver runs in its own command, and, when the input names the actor's perks or a
    monster's maneuvers, only when one of them unlocks it (docs/core/actions.md#ranged-maneuvers).
    A perk unlocks at the rank its unlocks_at_rank names, at rank 1 otherwise."""
    key, own = row["key"], row.get("command", COMMAND_COMBAT)
    if own != command:
        raise ValueError(f"{key} is {'an' if own[0] in 'aeiou' else 'a'} {own} maneuver")
    if perks is None and maneuvers is None:
        return
    if key in (maneuvers or []):
        return
    features = {f["key"]: f for f in load_data("features/core.json")["features"]}
    ref = MANEUVER_PREFIX + key
    for perk, rank in perks or []:
        feature = features.get(perk.rsplit("/", 1)[-1])
        if feature is None:
            raise ValueError(f'perk "{perk}" is not defined')
        if ref in feature.get("unlocks", []) and rank >= feature.get("unlocks_at_rank", {}).get(ref, 1):
            return
    raise ValueError(f"{key} needs a perk that unlocks it")


def maneuver_fits(row, vector):
    """Whether a plain attack fits a maneuver's ranges and weapon properties."""
    if vector.get("range", "melee") not in row.get("ranges", [vector.get("range", "melee")]):
        return False
    wanted = row.get("weapon_properties")
    return not wanted or bool(set(wanted) & set(vector["attacker"].get("weapon_properties", [])))


def rider_of(vector, maneuver):
    """The maneuver a held rider perk puts on a plain attack (docs/core/actions.md#rider-perks),
    or None: none held, the attack is a maneuver, or no rider's maneuver fits the attack (a
    melee rider on a ranged shot). Two riders that fit the same attack raise ValueError."""
    refs = vector["attacker"].get("perks", [])
    if not refs:
        return None
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    rows = {row["key"]: row for row in load_data("maneuvers/core.json")["maneuvers"]}
    fitting = []
    for ref in refs:
        key = ref.rsplit("/", 1)[-1]
        if key not in features:
            raise ValueError(f'perk "{key}" is not defined')
        rider = features[key].get("rider")
        if rider and maneuver_fits(rows[rider.rsplit("/", 1)[-1]], vector):
            fitting.append(key)
    if len(fitting) > 1:
        raise ValueError("two rider perks fit this attack: " + ", ".join(fitting))
    if not fitting or maneuver is not None:
        return None
    return rows[features[fitting[0]]["rider"].rsplit("/", 1)[-1]]


def maneuver_save(row, bonus, vector, pipeline):
    """A maneuver attempt's save (docs/core/actions.md#the-maneuver-attempt): the DC is the
    attacker's weapon attribute (damage.ability) x maneuver_save_multiplier plus the bonus, and
    the defender's save target is 100 minus it, never below 0. The caller rolls the save."""
    ability = vector["damage"]["ability"]
    dc = vector["attacker"].get("attributes", {}).get(ability, 0) * pipeline["maneuver_save_multiplier"] + bonus
    return {"attribute": ability, "dc": dc, "target": max(100 - dc, 0)}


def holds_two_weapons(loadout):
    """A loadout with a weapon in each hand (docs/core/combat.md#attacks-by-loadout)."""
    return loadout is not None and loadout["main"] in ("light", "one_handed") and loadout["off"] in ("light_weapon", "weapon")


def maneuver_cost(maneuver, loadout=None):
    """The AP of an action performed as the maneuver, at least 1, and its stamina in real time.
    With a loadout the attack costs the loadout's attack AP (attack_sequences/core.json)."""
    data = load_data("actions/core.json")
    actions = {a["key"]: a for a in data["actions"]}
    action = actions[maneuver["modifies"]]
    attack = attack_sequence_of(loadout)["ap"] if loadout is not None else actions["attack"]["cost"]
    base = action["cost"]
    if maneuver["modifies"] == "attack":
        base = attack
    elif action.get("adds_to") == "attack":
        # Held Breath: the aimed attack is the attack's AP plus the aimed action's.
        base = attack + action["cost"]
    ap = max(base + maneuver["ap"], 1)
    return ap, ap * data["stamina_per_ap"]


FIRES = ("ammunition", "thrown")
LOADING = "loading"
HEAVY = "heavy"
BAND_LONG = "long"
NO_ROUNDS_LEFT = "the weapon has no rounds left"
MUST_RELOAD = "the weapon must reload first"


GRENADE_PREFIX = "core:consumable/"
GRENADE_ALONE = "a grenade is thrown without a maneuver, a called shot, or ammunition"


FLAG_LOBBING_ARM = "lobbing_arm"
TARGET_THROWN_DAMAGE = "throwing_weapons_damage"


def lobbed_damage(vector):
    """Lobbing Arm (GD_S17_09): with the flag, the actor's thrown damage perks add to every grenade's
    damage, the one place a grenade's fixed damage moves (docs/core/combat.md#grenades)."""
    modifiers = vector.get("modifiers", [])
    if FLAG_LOBBING_ARM not in granted_flags(modifiers):
        return 0
    return apply_modifiers(0, [m for m in modifiers if m["target"] == TARGET_THROWN_DAMAGE])


def throw_grenade(vector):
    """A grenade thrown as an area attack (docs/core/combat.md#grenades): its own dice and damage
    type with no ability added, nothing past its radius, and its riders on a hit that is not
    evaded."""
    ref = vector["grenade"]
    rows = {GRENADE_PREFIX + row["key"]: row for row in load_data("equipment/consumables.json")["equipment"]}
    row = rows.get(ref)
    if row is None or row.get("type") != "grenade":
        return {"error": f"{ref} is not a grenade"}
    if any(field in vector for field in ("maneuver", "called_shot", "ammunition")):
        return {"error": GRENADE_ALONE}
    if vector.get("delivery", "area") != "area":
        return {"error": "a grenade is an area attack"}
    damage, consumable = vector["damage"], row["consumable"]
    if "ability" in damage:
        return {"error": "a grenade's damage adds no ability"}
    dealt = consumable.get("damage")
    if dealt is None:
        return {"error": f"the {row['label']} deals no damage: it is no attack"}
    count, sides = (int(part) for part in dealt["dice"].split("d"))
    if not count <= damage["roll"] <= count * sides:
        return {"error": f"the {row['label']} rolls {dealt['dice']}: {damage['roll']} is outside {count} to {count * sides}"}
    if damage.get("type", dealt["type"]) != dealt["type"]:
        return {"error": f"the {row['label']} deals {dealt['type']} damage, not {damage['type']}"}
    if vector.get("burst_distance", 0) > consumable["radius"]:
        return {
            "outcome": "outside", "target": 0, "margin": None, "crit": False, "evaded": False, "blocked": False,
            "evasion_rate": 0, "block_rate": 0, "parry_rate": 0, "parried": False, "warded": False, "ward_percent": 0,
            "counter": False, "stagger_ap": 0, "damage": 0, "hp": vector["defender"]["hp"], "effects": [],
        }
    thrown = {key: value for key, value in vector.items() if key not in ("grenade", "burst_distance")}
    # The thrown damage perks act on the damage here, not on the attack roll.
    own = [m for m in vector.get("modifiers", []) if m["target"] not in (FLAG_LOBBING_ARM, TARGET_THROWN_DAMAGE)]
    thrown = {**thrown, "delivery": "area", "modifiers": own, "damage": {**damage, "roll": damage["roll"] + lobbed_damage(vector), "type": dealt["type"]}}
    result = strike(thrown)
    if "error" in result:
        return result
    landed = result["outcome"] == "hit" and not result["evaded"]
    return {**result, "effects": list(consumable.get("effects", [])) if landed else []}


SCATTER = "scatter"
FLAG_TIGHT_CHOKE = "tight_choke"
TARGET_CONE_LENGTH = "scatter_cone_length"


def with_scatter(vector):
    """A scatter weapon's shot (docs/core/combat.md#scatter-weapons): an area attack along a cone,
    one creature at a time. Returns (vector, early, extra): the vector to resolve, a result that
    ends it (outside the cone, or an error), and the fields the result gains. None for a weapon
    without `scatter`."""
    if SCATTER not in vector["attacker"].get("weapon_properties", []):
        return None
    modifiers = vector.get("modifiers", [])
    if vector.get("choke"):
        if FLAG_TIGHT_CHOKE not in granted_flags(modifiers):
            return vector, {"error": "choke needs the tight_choke flag"}, {}
        return {**vector, "delivery": "single"}, None, {"dice_bonus": 1}
    if vector.get("delivery", "area") != "area":
        return vector, {"error": "a scatter weapon is an area attack"}, {}
    length = apply_modifiers(load_data("combat/pipeline.json")["pipeline"]["scatter_cone"], [m for m in modifiers if m["target"] == TARGET_CONE_LENGTH])
    if vector.get("cone_distance", 0) > length:
        outside = {
            "outcome": OUTSIDE, "target": 0, "margin": None, "crit": False, "evaded": False, "blocked": False,
            "evasion_rate": 0, "block_rate": 0, "parry_rate": 0, "parried": False, "warded": False, "ward_percent": 0,
            "counter": False, "stagger_ap": 0, "damage": 0, "hp": vector["defender"]["hp"], "cone": length,
        }
        return vector, outside, {}
    return {**vector, "delivery": "area"}, None, {"cone": length}


FLAG_WINDLASS_DRAW = "windlass_draw"
FAMILY_WINDLASS = "core:weapon_family/heavy_crossbow"
SKILL_PREFIX = "core:skill/"


def stepped_die(vector):
    """Windlass Draw (GD_S17_09): the damage die steps up one on the dice ladder (combat/dice_ladder.json)
    with the flag and a weapon of the heavy crossbow family, and the caller rolls the die. Returns the
    steps, or None."""
    attacker = vector["attacker"]
    held = attacker.get("weapon_skill")
    if held is None or FLAG_WINDLASS_DRAW not in granted_flags(vector.get("modifiers", [])):
        return None
    return 1 if weapon_fits(weapon_family(FAMILY_WINDLASS), SKILL_PREFIX + held, attacker.get("weapon_properties", [])) else None


def run_combat(vector):
    """One attack (docs/core/combat.md). A scatter weapon fires a cone (docs/core/combat.md#scatter-weapons)."""
    scattered = with_scatter(vector)
    if scattered is None:
        result = fire(vector)
        steps = None if "error" in result or "grenade" in vector else stepped_die(vector)
        return result if steps is None else {**result, "dice_step": steps}
    shot, early, extra = scattered
    if early is not None:
        return early
    # The cone's own modifiers are read here, not by the attack roll.
    own = [m for m in shot.get("modifiers", []) if m["target"] not in (TARGET_CONE_LENGTH, FLAG_TIGHT_CHOKE)]
    result = fire({**{key: value for key, value in shot.items() if key not in ("cone_distance", "choke", "modifiers")}, **({"modifiers": own} if own else {})})
    return result if "error" in result else {**result, **extra}


def fire(vector):
    """One attack (docs/core/combat.md). With `ammunition`, a weapon that fires or throws spends one
    round, and a loading weapon must hold one (docs/core/combat.md#ammunition). With `grenade`, the
    attack is a thrown grenade (docs/core/combat.md#grenades)."""
    if "grenade" in vector:
        if "round" in vector:
            return {"error": GRENADE_NO_ROUND}
        return throw_grenade(vector)
    try:
        vector = with_round(vector)
    except ValueError as error:
        return {"error": str(error)}
    ammunition = vector.get("ammunition")
    properties = vector["attacker"].get("weapon_properties", [])
    if ammunition is None or not any(prop in properties for prop in FIRES):
        return round_riders(vector, strike(vector))
    if ammunition["rounds"] <= 0:
        return {"error": NO_ROUNDS_LEFT}
    loading = LOADING in properties
    if loading and not ammunition.get("loaded", False):
        return {"error": MUST_RELOAD}
    result = round_riders(vector, strike({key: value for key, value in vector.items() if key != "ammunition"}))
    if "error" in result:
        return result
    left = {"rounds": ammunition["rounds"] - 1}
    if loading:
        left["loaded"] = False
    return {**result, "ammunition": left}


AMMUNITION_PREFIX = "core:ammunition/"
GRENADE_NO_ROUND = "a grenade is thrown, not fired with a round"
OUTSIDE = "outside"


def with_round(vector):
    """The round fired (docs/core/combat.md#elemental-rounds): its damage_type replaces the
    weapon's, and its effects ride the strike. With burst, this defender is caught in a bursting
    round's burst: an area roll, outside past the radius, and the shot's crit for the damage."""
    burst = vector.get("burst")
    if "round" not in vector:
        if burst is not None:
            raise ValueError("a burst needs a bursting round")
        return vector
    rows = {AMMUNITION_PREFIX + row["key"]: row for row in load_data("equipment/ammunition.json")["equipment"]}
    ref = vector["round"]
    if ref not in rows:
        raise ValueError(f"{ref} is not an ammunition row")
    round_ = rows[ref]["ammunition"]
    if burst is not None and "burst_radius" not in round_:
        raise ValueError(f"{ref} does not burst")
    damage = {**vector["damage"], "type": round_.get("damage_type", vector["damage"]["type"])}
    inner = {key: value for key, value in vector.items() if key not in ("round", "burst")}
    inner = {**inner, "damage": damage, "_round_effects": list(round_.get("effects", []))}
    if burst is not None:
        inner = {**inner, "delivery": "area", "_crit": bool(burst.get("crit", False)), "_outside": burst["distance"] > round_["burst_radius"]}
    return inner


def round_riders(vector, result):
    """A round's effects on a hit that is not evaded, after a maneuver's (if any)."""
    if "_round_effects" not in vector or "error" in result:
        return result
    landed = result["outcome"] == "hit" and not result["evaded"]
    return {**result, "effects": result.get("effects", []) + (vector["_round_effects"] if landed else [])}


def run_ammunition(vector):
    """Recover the rounds fired in a fight (docs/core/combat.md#ammunition): each kind's share in
    combat/ammunition.json, rounded down."""
    shares = {row["kind"]: row["recovered"] for row in load_data("combat/ammunition.json")["recovery"]}
    return {"recovered": {kind: math.floor(count * shares[kind] + 1e-9) for kind, count in vector["fired"].items()}}


def strike(vector):
    """One attack, in the order of docs/core/combat.md. Dice and rolls are inputs."""
    if vector.get("_outside"):
        # Past a burst's radius: no roll, no damage.
        return {
            "outcome": OUTSIDE, "target": 0, "margin": None, "crit": False, "evaded": False, "blocked": False,
            "evasion_rate": 0, "block_rate": 0, "parry_rate": 0, "parried": False, "warded": False, "ward_percent": 0,
            "counter": False, "stagger_ap": 0, "damage": 0, "hp": vector["defender"]["hp"],
        }
    # The attacker's while_summoning modifiers, resolved once; beside_summon means a summon is out.
    summoning = bool(vector.get("summoning")) or "beside_summon" in vector.get("situations", [])
    vector = {**vector, "modifiers": summoning_modifiers(vector.get("modifiers", []), summoning)}
    pipeline = load_data("combat/pipeline.json")["pipeline"]
    types = {t["key"]: t for t in load_data("combat/damage_types.json")["damage_types"]}
    attacker, defender, damage = vector["attacker"], vector["defender"], vector["damage"]
    tags = types[damage["type"]]["tags"]

    delivery = vector.get("delivery", "single")
    try:
        situation_mods, called = situation_modifiers(vector, delivery)
        maneuver = maneuver_of(vector)
        rider = rider_of(vector, maneuver)
    except ValueError as error:
        return {"error": str(error)}
    # A maneuver attempt (a save_bonus row, or a rider) saves against the weapon's attribute.
    attempt = rider is not None or (maneuver is not None and "save_bonus" in maneuver)
    if attempt and "ability" not in damage:
        return {"error": "a maneuver attempt needs the weapon's attribute (damage.ability)"}
    loadout = vector.get("loadout")
    if loadout is not None and attack_sequence_of(loadout) is None:
        return {"error": no_sequence_error(loadout)}
    # The longbow stands and hits hard: a heavy ranged weapon shot after a move takes the penalty (GD_S17_07).
    if vector.get("moved") and vector.get("range", "melee") == "ranged" and HEAVY in attacker.get("weapon_properties", []):
        situation_mods.append({"target": "attack_roll", "operation": "add", "value": pipeline["moved_heavy_attack"], "source": "moved_heavy_bow"})
    if maneuver is not None and maneuver.get("attack", 0):
        situation_mods.append({"target": "attack_roll", "operation": "add", "value": maneuver["attack"], "source": f"maneuver:{maneuver['key']}"})

    if delivery not in ("single", "area", "instant"):
        raise ValueError(f"delivery {delivery!r} is not defined")
    physical = pipeline["dr_applies_tag"] in tags
    # The defender's perks: adds on evasion, shields, block_band, and shield_dr, and grant flags.
    defender_mods = defender.get("modifiers", [])
    perk_flags = granted_flags(defender_mods)
    stance = defender.get("stance")
    if stance not in (None, "dodge", "block"):
        return {"error": f'stance "{stance}" is not defined'}
    if stance == "block" and ("shield_dr" not in defender or "shields_skill" not in defender):
        return {"error": "a block needs shield_dr and shields_skill"}
    if "parry" in perk_flags and "weapon_skill" not in defender:
        return {"error": "a parry needs weapon_skill"}
    on = lambda target: [m for m in defender_mods if m["target"] == target]
    evasion_rate = evaluate_formula(pipeline["evasion_rate"], {}, {"skill": apply_modifiers(defender.get("evasion_skill", 0), on("evasion"))})
    if stance == "dodge":
        evasion_rate = evaluate_formula(pipeline["dodge_evasion_rate"], {}, {"rate": evasion_rate})
    if holds_two_weapons(defender.get("loadout")):
        evasion_rate = max(apply_modifiers(evasion_rate, on("two_weapon_evasion_band")), 0)
    # A fighting stance's evasion_band (forward, low, and long guard; docs/core/combat.md#fighting-stances).
    evasion_rate = max(apply_modifiers(evasion_rate, on("evasion_band")), 0)
    # Unarmored Grace: no body armor widens the band (GD_S05_03).
    if defender.get("armor", "none") == "none":
        evasion_rate = max(apply_modifiers(evasion_rate, on("unarmored_evasion_band")), 0)
    # Spell Ward: the block band does not stop a spell, it marks the rolls that are warded.
    ward_tier = apply_modifiers(0, on("spell_ward"))
    block_rate = 0
    if stance == "block" and (physical or ward_tier > 0):
        shields = apply_modifiers(defender["shields_skill"], on("shields"))
        if "block_with_weapon" in perk_flags and "weapon_skill" in defender:
            shields = max(shields, defender["weapon_skill"])
        block_rate = max(apply_modifiers(evaluate_formula(pipeline["block_rate"], {}, {"skill": shields}), on("block_band")), 0)
    # A parrying stance's band sits under the block band, physical hits only.
    parry_rate = 0
    if "parry" in perk_flags and physical:
        parry_rate = defender["weapon_skill"] // load_data("stances/core.json")["rules"]["parry_band_divisor"]
    if delivery == "instant":
        evasion_rate = block_rate = parry_rate = 0
    rules = load_data("resolution/core.json")["resolution"]
    defender_window = rules["crit_window"] + defender.get("attributes", {}).get("lck", 0) // rules["crit_window_per_two_luck"]

    # A situation's `adds` target joins the attack only through its row (situation_modifiers).
    adds = {row["adds"] for row in load_data("combat/situations.json")["situations"] if "adds" in row}
    attack = run_resolution(
        {
            "actor": {"skills": {"attack_roll": attacker["skill"]}, "attributes": attacker.get("attributes", {})},
            "modifiers": [m for m in vector.get("modifiers", []) if m["target"] not in adds] + situation_mods,
            "roll": attacker["roll"],
        }
    )
    crit = "crit" in attack["tags"]
    if maneuver is not None and "crit_window" in maneuver and attack["margin"] is not None:
        # Held Breath: the attacker's crit window, widened by the maneuver's.
        window = rules["crit_window"] + attacker.get("attributes", {}).get("lck", 0) // rules["crit_window_per_two_luck"]
        crit = crit or attacker["roll"] <= window + maneuver["crit_window"]
    damage_crit = crit
    if "_crit" in vector:
        # In a burst the shot's crit doubles the damage; the burst roll's own crit counts for
        # nothing, and no crit carries the burst through the bands.
        crit, damage_crit = False, vector["_crit"] and attack["margin"] is not None
    result = {
        "target": attack["target"],
        "margin": attack["margin"],
        "crit": damage_crit,
        "evaded": False,
        "blocked": False,
        "evasion_rate": evasion_rate,
        "block_rate": block_rate,
        "parry_rate": parry_rate,
        "parried": False,
        "warded": False,
        "ward_percent": 0,
        "counter": False,
        "stagger_ap": 0,
    }
    if called is not None:
        result["riders"] = []
    if attacker.get("weapon_effects") is not None:
        result["weapon_effects"] = []
    if maneuver is not None:
        result["ap"], result["stamina"] = maneuver_cost(maneuver, vector.get("loadout"))
        result["effects"] = []
    # A maneuver's or a rider's check and events (GD_S05_04); the caller rolls the check.
    carried = maneuver if maneuver is not None else rider
    if rider is not None:
        result.update(rider=rider["key"], effects=[])
    if carried is not None:
        result["events"] = []
    if not attack["success"]:
        result.update(outcome="fumble" if "fumble" in attack["tags"] else "miss", damage=0, hp=defender["hp"])
        return result

    # One roll, read in bands (docs/core/combat.md step 2): the evasion band, then a block
    # stance's band under it, then a parry band under that. A crit always hits; instant meets no band.
    margin, window, rate, block = attack["margin"], defender_window, evasion_rate, block_rate
    if not crit and margin < rate:
        result["evaded"] = True
        result["counter"] = stance == "dodge" and delivery == "single" and "riposte" in perk_flags and margin >= rate - window
        if delivery == "single":
            result.update(outcome="evaded", damage=0, hp=defender["hp"])
            return result
    elif not crit and margin < rate + block and not physical:
        ward = evaluate_formula(pipeline["spell_ward_percent"], {}, {"end": defender.get("attributes", {}).get("end", 0), "tier": ward_tier})
        result.update(warded=True, ward_percent=min(ward, pipeline["spell_ward_max_percent"]))
    elif not crit and margin < rate + block:
        result.update(outcome="blocked", blocked=True, damage=0, hp=defender["hp"])
        if "bulwark" in perk_flags and margin >= rate + block - window:
            result["stagger_ap"] = pipeline["bulwark_stagger_ap"]
        return result
    elif not crit and margin < rate + block + parry_rate:
        result.update(outcome="blocked", blocked=True, parried=True, damage=0, hp=defender["hp"])
        return result
    result["outcome"] = "hit"

    amount = damage["roll"]
    if "ability" in damage:
        attribute = vector["attacker"].get("attributes", {}).get(damage["ability"], 0)
        modifier = evaluate_formula(load_data("formulas/attribute_modifier.json")["expression"], {}, {"attribute": attribute})
        amount = max(amount + modifier, 0)
    if called is not None:
        amount = math.floor(amount * called["damage_multiplier"])
    if maneuver is not None:
        amount = math.floor(amount * maneuver.get("damage_multiplier", 1))
    # The weapon's effects (docs/core/combat.md#weapon-effects).
    weapon_effects = attacker.get("weapon_effects")
    for applied in weapon_effects or []:
        # A bane needs a parameter, as in Go: no parameter matches no creature type, not a defender without one.
        if applied["effect"] == "core:effect/bane" and applied.get("parameter") and applied["parameter"] == defender.get("creature_type"):
            amount += applied["magnitude"]
    if damage_crit:
        amount = evaluate_formula(pipeline["crit_damage"], {}, {"damage": amount})
    if result["evaded"]:
        amount = evaluate_formula(pipeline["area_evade_damage"], {}, {"damage": amount})
    if physical:
        dr = defender.get("armor_dr", 0)
        if "shield_dr" in defender:
            dr += apply_modifiers(defender["shield_dr"], on("shield_dr"))
        if pipeline["pierce_tag"] in tags:
            dr = evaluate_formula(pipeline["pierce_dr"], {}, {"dr": dr})
        pierce = min(sum(a["magnitude"] for a in weapon_effects or [] if a["effect"] == "core:effect/armor_pierce"), 100)
        dr -= dr * pierce // 100
        amount = max(amount - dr, 0)
    amount = max(amount - defender.get("resist", {}).get(damage["type"], 0), 0)
    amount -= amount * result["ward_percent"] // 100
    result.update(damage=amount, hp=max(defender["hp"] - amount, 0))
    if called is not None and not result["evaded"]:
        result["riders"] = [dict(rider) for rider in called.get("riders", [])]
    if maneuver is not None and not result["evaded"]:
        result["effects"] = [dict(applied) for applied in maneuver["effects"]]
        result["events"] = list(maneuver.get("events", []))
        if "save_bonus" in maneuver:
            result["save"] = maneuver_save(maneuver, maneuver["save_bonus"], vector, pipeline)
    # A rider: the attack resolves as a plain one, then on a hit the maneuver's attempt
    # follows, with no save bonus.
    if rider is not None and not result["evaded"]:
        result["effects"] = [dict(applied) for applied in rider["effects"]]
        result["events"] = list(rider.get("events", []))
        result["save"] = maneuver_save(rider, 0, vector, pipeline)
    if weapon_effects is not None and not result["evaded"]:
        result["weapon_effects"] = landed_weapon_effects(weapon_effects, damage["type"], defender)
    return result


def attack_sequence_of(loadout):
    """The attack_sequences row that covers a loadout (docs/core/combat.md#attacks-by-loadout),
    or None when no row does."""
    data = load_data("attack_sequences/core.json")
    for row in data["attack_sequences"]:
        if loadout["main"] in row["main"] and loadout["off"] in row["off"]:
            return row
    return None


def no_sequence_error(loadout):
    return 'no attack sequence fits main hand "%s" and off hand "%s"' % (loadout["main"], loadout["off"])


def soften(value, softening):
    """A negative strike value after mainhand_penalty or offhand_penalty, never past 0."""
    return min(value + softening, 0) if value < 0 else value


def plan_strikes(vector, row, flags, on):
    """The strikes of the action in order, as (hand, attack value), and the AP it spends."""
    data = load_data("attack_sequences/core.json")
    action = vector["action"]
    soft = {"main": apply_modifiers(0, on("mainhand_penalty")), "off": apply_modifiers(0, on("offhand_penalty"))}
    table = [(strike["hand"], soften(strike["attack"], soft[strike["hand"]])) for strike in row["strikes"]]
    left = vector.get("ap")
    if action in ("attack", "jab"):
        if action == "jab":
            if "jab" not in row:
                raise ValueError(f"a jab needs a weapon in the off hand ({row['key']} has none)")
            table, cost = [("off", soften(row["jab"]["attack"], soft["off"]))], row["jab"]["ap"]
        else:
            cost = row["ap"]
        if left is not None and left < cost:
            raise ValueError(f"{action} needs {cost} AP")
        return table, cost
    need = row["ap"] + data["full_attack"]["min_extra_ap"]
    if left is None or left < need:
        raise ValueError(f"{action} needs {need} AP")
    if action == "circle_cut":
        if "can_circle_cut" not in flags:
            raise ValueError("circle_cut needs a perk that grants can_circle_cut")
        if vector["loadout"]["main"] not in data["circle_cut"]["main"]:
            raise ValueError("circle_cut needs " + " or ".join(f"a {m} main hand" for m in data["circle_cut"]["main"]))
        return [("main", data["circle_cut"]["attack"])] * len(vector["foes"]), left
    extra = data["full_attack"]["extra_main_attacks"]
    count = max(min(apply_modifiers(0, on("full_attack_strikes")), len(extra)), 0)
    strikes = table + [("main", value) for value in extra[:count]]
    off = [value for hand, value in table if hand == "off"]
    if off and apply_modifiers(0, on("full_attack_off_strikes")) >= 1:
        strikes.append(("off", off[0] + data["full_attack"]["extra_off_attack"]))
    if "off_hand_parries" in flags:
        # Espada y Daga: the off-hand weapon parries instead of striking in a full attack.
        strikes = [(hand, value) for hand, value in strikes if hand == "main"]
    return strikes, left


def sequence_maneuver(vector, plan, ap):
    """An attack_sequence maneuver (Split Nock, docs/core/actions.md#ranged-maneuvers): with the
    attack action, its strikes of the main hand, each at its attack, for the attack's AP plus its own."""
    if "maneuver" not in vector:
        return plan, ap
    rows = {row["key"]: row for row in load_data("maneuvers/core.json")["maneuvers"]}
    key = vector["maneuver"]
    if key not in rows:
        raise ValueError(f'maneuver "{key}" is not defined')
    row = rows[key]
    check_maneuver(row, COMMAND_ATTACK_SEQUENCE, held_refs(vector["attacker"].get("perks")), vector["attacker"].get("maneuvers"))
    if vector["action"] != "attack":
        raise ValueError("a maneuver is made with the attack action")
    if "loadouts" in row and vector["loadout"]["main"] not in row["loadouts"]:
        raise ValueError(f"{key} needs " + " or ".join(f"a {kind} main hand" for kind in row["loadouts"]))
    properties = vector["attacker"].get("weapon_properties", [])
    for wanted in row.get("weapon_properties", []):
        if wanted not in properties:
            raise ValueError(f"{key} needs a {wanted} weapon")
    if "range_band" in row and vector.get("range_band") != row["range_band"]:
        raise ValueError(f"{key} is made at {row['range_band']} range")
    cost = max(ap + row["ap"], 1)
    if vector.get("ap") is not None and vector["ap"] < cost:
        raise ValueError(f"{key} needs {cost} AP")
    if row.get("spends_all") and vector.get("ap") is not None:
        cost = vector["ap"]
    if "area" in row:
        # Every creature in the zone (each foe given) takes at least one strike.
        missing = set(range(len(vector["foes"]))) - set(vector.get("targets", []))
        if missing:
            raise ValueError(f"{key} strikes every creature in the zone")
    return [("main", row.get("attack", 0))] * row.get("strikes", 1), cost


ACTION_OPPORTUNITY = "opportunity"
REASON_DISENGAGED = "disengaged"
REASON_NO_REACTION_LEFT = "no_reaction_left"
REACTIONS_FROM_AGI = "reactions_from_agi"
REACTIONS_PER_ROUND = "reactions_per_round"
REASON_RANGED = "ranged"
EMPTY_HANDS = ("empty", "two_handed")


def reactions_most(attacker):
    """The reactions an actor has between two of its turns (docs/core/combat.md#attacks-out-of-turn):
    reactions_per_round, or the AGI modifier (at least 1) with reactions_from_agi, then its
    reactions_per_round modifiers (Phalanx +1)."""
    modifiers = attacker.get("modifiers", [])
    most = load_data("actions/core.json")["pool"]["reactions_per_round"]
    if REACTIONS_FROM_AGI in granted_flags(modifiers):
        agi = attacker.get("attributes", {}).get("agi", 0)
        most = max(1, math.floor(evaluate_formula(load_data("formulas/attribute_modifier.json")["expression"], {}, {"attribute": agi})))
    return apply_modifiers(most, [m for m in modifiers if m["target"] == REACTIONS_PER_ROUND])


def run_opportunity(vector):
    """An opportunity attack (docs/core/combat.md#opportunity-attacks): one melee attack of the
    loadout when a foe leaves reach without disengaging, a reaction at no AP. With no reaction left,
    or when the foe disengaged, it does not fire and nothing is spent."""
    row = attack_sequence_of(vector["loadout"])
    if row is None:
        return {"error": no_sequence_error(vector["loadout"])}
    reason = None
    if vector["loadout"]["main"] in load_data("attack_sequences/core.json")["ranged_hands"]:
        reason = REASON_RANGED
    elif vector.get("disengaged"):
        reason = REASON_DISENGAGED
    elif vector.get("reactions_used", 0) >= reactions_most(vector["attacker"]):
        reason = REASON_NO_REACTION_LEFT
    if reason:
        return {"action": ACTION_OPPORTUNITY, "fired": False, "reason": reason, "sequence": row["key"], "ap": 0, "stamina": 0,
                "strikes": [], "hp": [foe["hp"] for foe in vector["foes"]], "lost": 0}
    inner = {key: value for key, value in vector.items() if key not in ("ap", "disengaged", "reactions_used")}
    result = run_attack_sequence({**inner, "action": "attack"})
    if "error" in result:
        return result
    return {**result, "action": ACTION_OPPORTUNITY, "fired": True, "ap": 0, "stamina": 0}


def run_attack_sequence(vector):
    """One attack action by loadout (docs/core/combat.md#attacks-by-loadout): the loadout's
    strikes, each its own roll through run_combat, against the foes in reach. Rolls are inputs."""
    action = vector["action"]
    if action == ACTION_OPPORTUNITY:
        return run_opportunity(vector)
    if action not in ("attack", "jab", "full_attack", "circle_cut"):
        return {"error": f'action "{action}" is not defined'}
    row = attack_sequence_of(vector["loadout"])
    if row is None:
        return {"error": no_sequence_error(vector["loadout"])}
    attacker, foes = vector["attacker"], vector["foes"]
    modifiers = attacker.get("modifiers", [])
    flags = granted_flags(modifiers)
    on = lambda target: [m for m in modifiers if m["target"] == target]
    # Boss Strike (GD_S05_03): from its jab tier a jab with a shield is a bash, and from its
    # attack tier the attack strikes with the shield too, as the row of a light off-hand weapon.
    bash = load_data("attack_sequences/core.json")["shield_bash"]
    tier = apply_modifiers(0, on("boss_strike"))
    bashing = vector["loadout"]["off"] in bash["off"] and tier >= bash["tiers"]["jab" if action == "jab" else "attack"] and action != "circle_cut"
    if bashing:
        if "shield_dr" not in attacker:
            return {"error": "a shield bash needs shield_dr"}
        # The bash rolls on the Shields skill, never silently on the main-hand weapon's.
        if "off_skill" not in attacker:
            return {"error": "a shield bash needs off_skill"}
        row = attack_sequence_of({**vector["loadout"], "off": bash["as_off"]})
        if row is None:
            return {"error": no_sequence_error({**vector["loadout"], "off": bash["as_off"]})}
        if action == "jab" and vector.get("after_block") and tier >= bash["tiers"]["after_block"]:
            row = {**row, "jab": {**row["jab"], "ap": bash["after_block_ap"]}}
    try:
        plan, ap = plan_strikes(vector, row, flags, on)
        plan, ap = sequence_maneuver(vector, plan, ap)
    except ValueError as error:
        return {"error": str(error)}
    # Ranged loadouts (GD_S17_05, docs/core/combat.md#ranged-loadouts): a hand of a ranged kind
    # strikes at range, and a melee strike reaches only a foe in reach.
    sequences = load_data("attack_sequences/core.json")
    ranged = {hand: vector["loadout"][hand] in sequences["ranged_hands"] for hand in ("main", "off")}
    in_reach = [foe.get("in_reach", True) for foe in foes]
    foes = [{key: value for key, value in foe.items() if key != "in_reach"} for foe in foes]
    if action == "circle_cut":
        plan = [strike for strike, near in zip(plan, in_reach) if near]
    if action in ("full_attack", "circle_cut"):
        aims = [0] * len(plan) if action == "full_attack" else [i for i, near in enumerate(in_reach) if near]
    else:
        aims = vector.get("targets", [0] * len(plan))
        if len(aims) != len(plan):
            return {"error": f"targets names {len(aims)} foes for {len(plan)} strikes"}
    for (hand, _), aim in zip(plan, aims):
        if aim < 0 or aim >= len(foes):
            return {"error": f"target {aim} is not a foe in reach"}
        if foes[aim]["hp"] == 0:
            return {"error": f"foe {aim} is already down"}
        if not ranged[hand] and not in_reach[aim]:
            return {"error": f"foe {aim} is out of reach for a melee strike"}
    # Ammunition per hand: a counted ranged hand spends a round a strike, and a loading one
    # reloads first; in a full attack the reload spends the budget over the attack AP.
    counted = {hand: dict(rounds) for hand, rounds in vector.get("ammunition", {}).items() if ranged[hand]}
    loading = {hand: "loading" in attacker.get(("off_" if hand == "off" else "") + "weapon_properties", []) for hand in ("main", "off")}
    costs = {a["key"]: a["cost"] for a in load_data("actions/core.json")["actions"]}
    def reload_cost(hand):
        other = vector["loadout"]["off" if hand == "main" else "main"]
        extra = sequences["full_attack"]["one_handed_reload_extra"] if other not in EMPTY_HANDS else 0
        return max(apply_modifiers(costs["reload"], on("reload")), 0) + extra
    budget = (ap - row["ap"]) if action == "full_attack" else 0
    reloads, stopped = 0, 0
    reachable = lambda hand, i: hp[i] > 0 and (ranged[hand] or in_reach[i])
    hp = [foe["hp"] for foe in foes]
    # A circle cut strikes each foe once, so nothing carries (its own rule, [A]).
    carries = 0 if action == "circle_cut" else math.inf if "reaping_arc" in flags else 1 if "carry_through" in flags else 0
    rolls = list(vector["rolls"])
    queue = [{"hand": hand, "attack": value, "foe": aim, "free": False, "carried": False} for (hand, value), aim in zip(plan, aims)]
    # A fighting stance's attack terms (docs/core/combat.md#fighting-stances): attack_roll on
    # every strike, attack_single_opponent with one foe in reach, attack_after_parry on the
    # first main-hand strike after a parry, and unarmed_damage on an empty main hand.
    stance_attack = on("attack_roll") + (on("attack_single_opponent") if len(foes) == 1 else [])
    after_parry = on("attack_after_parry") if vector.get("after_parry") else []
    unarmed = apply_modifiers(0, on("unarmed_damage")) if vector["loadout"]["main"] == "empty" else 0
    struck_by_main, scissor_left = set(), action == "full_attack" and "scissor_cut" in flags
    strikes, lost, index = [], 0, 0
    while index < len(queue):
        strike = queue[index]
        index += 1
        carried = strike["carried"]
        if hp[strike["foe"]] == 0:
            standing = [i for i in range(len(hp)) if reachable(strike["hand"], i)]
            if carries > 0 and standing:
                carries -= 1
                carried = True
                if action == "full_attack":
                    for later in queue[index - 1:]:
                        later["foe"] = standing[0]
                strike["foe"] = standing[0]
            else:
                lost += 1
                continue
        hand = strike["hand"]
        if hand in counted:
            rounds = counted[hand]
            if rounds["rounds"] > 0 and loading[hand] and not rounds.get("loaded", False) and action == "full_attack" and budget >= reload_cost(hand):
                budget -= reload_cost(hand)
                reloads += 1
                rounds["loaded"] = True
            if rounds["rounds"] <= 0 or (loading[hand] and not rounds.get("loaded", False)):
                if action != "full_attack":
                    why = "has no rounds left" if rounds["rounds"] <= 0 else "must reload first"
                    return {"error": f"the {hand}-hand weapon {why}"}
                stopped = len(queue) - index + 1
                break
            rounds["rounds"] -= 1
            if loading[hand]:
                rounds["loaded"] = False
        if not rolls:
            return {"error": f"the {action} needs a roll for strike {len(strikes) + 1}"}
        roll = rolls.pop(0)
        foe = strike["foe"]
        # A shield has no weapon dice, so a bash is never the Scissor Cut strike.
        scissor = scissor_left and hand == "off" and foe in struck_by_main and not bashing
        damage = dict(vector["off_damage"] if hand == "off" and "off_damage" in vector else vector["damage"])
        damage["roll"] = (roll["damage"] + unarmed) * (2 if scissor else 1)
        if bashing and hand == "off":
            damage = {"type": bash["damage_type"], "roll": attacker["shield_dr"] + roll["damage"]}
        skill = attacker.get("off_skill", attacker["skill"]) if hand == "off" else attacker["skill"]
        # An off-hand weapon has only its own properties and effects, never the main hand's.
        prefix = "off_" if hand == "off" else ""
        properties, effects = attacker.get(f"{prefix}weapon_properties", []), attacker.get(f"{prefix}weapon_effects", [])
        strike_modifiers = list(vector.get("modifiers", []))
        if strike["attack"]:
            strike_modifiers.append({"target": "attack_roll", "operation": "add", "value": strike["attack"], "source": f"strike:{hand}"})
        strike_modifiers += [{**m, "target": "attack_roll"} for m in stance_attack]
        if hand == "main" and after_parry:
            strike_modifiers += [{**m, "target": "attack_roll"} for m in after_parry]
            after_parry = []
        outcome = run_combat(
            {
                "attacker": {
                    "skill": skill,
                    "roll": roll["attack"],
                    "attributes": attacker.get("attributes", {}),
                    "flags": attacker.get("flags", []),
                    "weapon_properties": properties,
                    "weapon_effects": effects,
                    # A shield has no weapon attribute, so no rider rides a bash (GD_S05_04).
                    "perks": [] if bashing and hand == "off" else attacker.get("perks", []),
                },
                "defender": {**foes[foe], "hp": hp[foe]},
                "damage": damage,
                "modifiers": strike_modifiers,
                "situations": vector.get("situations", []),
                "summoning": vector.get("summoning", False),
                **({"range": "ranged"} if ranged[hand] else {}),
            }
        )
        if "error" in outcome:
            return outcome
        hit = outcome["outcome"] == "hit"
        if scissor and hit:
            scissor_left = False
        elif scissor:
            scissor = False
        if hit and hand == "main":
            struck_by_main.add(foe)
        dropped = hp[foe] > 0 and outcome["hp"] == 0
        hp[foe] = outcome["hp"]
        strikes.append(
            {
                "hand": hand,
                "foe": foe,
                "attack": strike["attack"],
                "outcome": outcome["outcome"],
                "target": outcome["target"],
                "margin": outcome["margin"],
                "crit": outcome["crit"],
                "damage": outcome["damage"],
                "hp": outcome["hp"],
                "carried": carried,
                "free": strike["free"],
                "scissor": scissor and hit,
                # The landed effects, listed only when the strike's hand has any.
                **({"weapon_effects": outcome.get("weapon_effects", [])} if effects else {}),
                # A rider perk's attempt, as in combat; left out on a strike no rider rides.
                **{key: outcome[key] for key in ("rider", "effects", "events", "save") if key in outcome},
            }
        )
        if bashing and hand == "off":
            strikes[-1].update(bash=True, stagger_ap=bash["stagger_ap"] if hit and tier >= bash["tiers"]["stagger"] else 0)
        if dropped and index == len(queue) and carries > 0 and any(reachable(hand, i) for i in range(len(hp))):
            queue.append({"hand": hand, "attack": strike["attack"], "foe": foe, "free": True, "carried": False})
        # Long Guard: a crit that leaves its foe standing carries as a drop would, to the first
        # other standing foe.
        others = [i for i in range(len(hp)) if reachable(hand, i) and i != foe]
        # In an attack, only a next strike aimed at the critted foe is carried; one the caller
        # aimed elsewhere keeps its foe, and the carry is not spent.
        aimed_elsewhere = action != "full_attack" and index < len(queue) and queue[index]["foe"] != foe
        if outcome["crit"] and not dropped and "carry_on_crit" in flags and carries > 0 and others and not aimed_elsewhere:
            carries -= 1
            if index < len(queue):
                for later in queue[index:] if action == "full_attack" else queue[index:index + 1]:
                    later["foe"] = others[0]
                queue[index]["carried"] = True
            else:
                queue.append({"hand": hand, "attack": strike["attack"], "foe": others[0], "free": True, "carried": True})
    stamina = ap * load_data("actions/core.json")["stamina_per_ap"]
    result = {"action": action, "sequence": row["key"], "ap": ap, "stamina": stamina, "strikes": strikes, "hp": hp, "lost": lost}
    zone = next((m["area"] for m in load_data("maneuvers/core.json")["maneuvers"] if m["key"] == vector.get("maneuver") and "area" in m), None)
    if zone is not None:
        result["zone"] = dict(zone)
    if "ammunition" in vector:
        left = {hand: {"rounds": rounds["rounds"], **({"loaded": rounds.get("loaded", False)} if loading[hand] else {})} for hand, rounds in counted.items()}
        result.update(ammunition=left, reloads=reloads, stopped=stopped)
    return result


def stance_misfit(row, loadout):
    """Why a loadout does not hold what a stance needs (docs/core/combat.md#fighting-stances),
    or None when it fits."""
    key = row["key"]
    if loadout["main"] not in row.get("main", [loadout["main"]]) or loadout["off"] not in row.get("off", [loadout["off"]]):
        return 'stance "%s" does not fit main hand "%s" and off hand "%s"' % (key, loadout["main"], loadout["off"])
    for hand in ("main", "off"):
        skills = row.get(f"{hand}_skills")
        if skills and loadout.get(f"{hand}_skill") not in skills:
            return 'stance "%s" needs a %s-hand weapon of skill %s' % (key, hand, " or ".join(skills))
    return None


def run_stance(vector):
    """A fighting stance over one stretch of turns (docs/core/combat.md#fighting-stances): take
    or change one (free at the start of the actor's own turn, mid_turn_ap later), end it, or
    change the loadout, which ends a stance it no longer fits. At most one is active."""
    data = load_data("stances/core.json")
    rows = {row["key"]: row for row in data["stances"]}
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    unlocked = set()
    for ref in vector.get("perks", []):
        key = ref.removeprefix("core:feature/")
        if not ref.startswith("core:feature/") or key not in features:
            return {"error": f'feature "{ref}" is not defined'}
        unlocked.update(features[key].get("unlocks", []))

    def check(key, loadout):
        if key not in rows:
            return f'stance "{key}" is not defined'
        if f"core:stance/{key}" not in unlocked:
            return f'stance "{key}" needs a perk that unlocks it'
        return stance_misfit(rows[key], loadout)

    # A loadout change paid by an action (GD_S19_03): its AP after the held perks' modifiers on it.
    actions = {row["key"]: row for row in load_data("actions/core.json")["actions"]}
    perk_modifiers = [m for ref in vector.get("perks", []) for m in features[ref.removeprefix("core:feature/")].get("modifiers", [])]
    loadout, held = vector["loadout"], vector.get("stance")
    if held is not None and (error := check(held, loadout)):
        return {"error": error}
    total, steps = 0, []
    for event in vector.get("events", []):
        step = {"ap": 0, "ended": None}
        if ("take" in event) + bool(event.get("end")) + ("loadout" in event) > 1:
            return {"error": "a stance event takes one of take, end, or loadout"}
        if "take" in event:
            key = event["take"]
            if error := check(key, loadout):
                return {"error": error}
            if key != held:
                step["ap"] = data["rules"]["mid_turn_ap" if event.get("mid_turn") else "turn_start_ap"]
                step["ended"], held = held, key
        elif event.get("end"):
            step["ended"], held = held, None
        elif "loadout" in event:
            if "by" in event:
                by = event["by"]
                if by not in actions:
                    return {"error": f'action "{by}" is not defined'}
                if not actions[by].get("changes_loadout"):
                    return {"error": f'action "{by}" does not change the loadout'}
                step["ap"] = max(apply_modifiers(actions[by]["cost"], [m for m in perk_modifiers if m["target"] == by]), 0)
            loadout = event["loadout"]
            if held is not None and stance_misfit(rows[held], loadout):
                step["ended"], held = held, None
        else:
            return {"error": "a stance event needs take, end, or loadout"}
        total += step["ap"]
        step["stance"] = held
        steps.append(step)
    modifiers = [dict(m) for m in rows[held]["modifiers"]] if held is not None else []
    return {"stance": held, "ap": total, "modifiers": modifiers, "steps": steps}


WEAPON_STEP_EFFECTS = ("core:effect/armor_pierce", "core:effect/bane")


def landed_weapon_effects(weapon_effects, damage_type, defender):
    """The weapon effects a hit lists for the caller (docs/core/combat.md#weapon-effects):
    lingering damage of the attack's type, a banish only on a summoned defender, and any other
    effect as written. Armor pierce and bane already acted on the damage."""
    landed = []
    for applied in weapon_effects:
        if applied["effect"] in WEAPON_STEP_EFFECTS:
            continue
        if applied["effect"] == "core:effect/banish_summoned" and "summoned" not in defender.get("flags", []):
            continue
        effect = dict(applied)
        if effect["effect"] == "core:effect/lingering_damage":
            effect = {"effect": effect["effect"], "parameter": damage_type, **{k: v for k, v in effect.items() if k not in ("effect", "parameter")}}
        landed.append(effect)
    return landed


PROGRESSION_LIST_PERKS = "list_perks"


def run_progression(vector):
    """XP and level, one level-up pool, spending a pool on one skill, reading a skill, taking a
    perk, listing what a level-up can take or a character's perks, and checking a creation
    point-buy; `op` picks which."""
    rules = load_data("progression/core.json")["progression"]
    op = vector["operation"]
    if op == "xp":
        level = vector["level"]
        total = evaluate_formula(rules["xp_to_reach"], {}, {"level": level})
        step = None
        if level > rules["start_level"]:
            step = total - evaluate_formula(rules["xp_to_reach"], {}, {"level": level - 1})
        return {"xp_total": total, "xp_step": step}
    if op == "level":
        level = rules["start_level"]
        while level < rules["max_level"]:
            needed = evaluate_formula(rules["xp_to_reach"], {}, {"level": level + 1})
            if needed > vector["xp"]:
                break
            level += 1
        return {"level": level}
    if op == "level_up":
        attributes = vector["actor"]["attributes"]
        luck_roll = vector["luck_roll"]
        ceiling = attributes[rules["luck_roll"]["max_attribute"]]
        if not rules["luck_roll"]["min"] <= luck_roll <= ceiling:
            return {"error": "luck_roll out of range"}
        highest = evaluate_formula(rules["pool_roll_max"], attributes)
        flat = {stat["key"]: stat["per_level_flat"] for stat in load_data("derived/core.json")["derived"]}
        gain = {}
        for pool in ("hp", "mp", "sp"):
            roll = vector[f"{pool}_roll"]
            if not 0 <= roll <= highest:
                return {"error": f"{pool}_roll out of range"}
            gain[pool] = flat[pool] + roll
        points = evaluate_formula(rules["skill_points"], attributes, {"luck_roll": luck_roll})
        return {"skill_points": points, "perks": rules["perks_per_level"], "gain": gain}
    if op == "spend":
        cost = rules["skill_cost"]["tag" if vector["tagged"] else "normal"]
        if "group" in vector:
            group = next((g for g in load_data("skill_groups/core.json")["skill_groups"] if g["key"] == vector["group"]), None)
            if group is None:
                return {"error": f'skill group "{vector["group"]}" is not defined'}
            if not group["is_tracked"]:
                return {"error": f'skill group "{vector["group"]}" is not tracked'}
            step = rules["skill_group_cost"]["members_per_step"]
            cost *= -(-len(group["skills"]) // step)
        room = rules["skill_cap"] - vector["skill"]
        ranks = min(vector["points"] // cost, max(room, 0))
        return {"ranks": ranks, "spent": ranks * cost, "left": vector["points"] - ranks * cost}
    if op == "point_buy":
        return point_buy(rules["creation"], vector["actor"]["attributes"])
    if op == "read_skill":
        return read_skill(vector["actor"], vector["read"], vector.get("groups"))
    if op == "take_perk":
        return take_perk(vector["actor"], vector.get("perks") or {}, vector["perk"])
    if op == PROGRESSION_LIST_PERKS:
        return list_perks(vector.get("perks") or {})
    if op == "options":
        return perk_options(vector["actor"], vector.get("perks") or {}, vector.get("points", 0), vector.get("tags", []), vector.get("keys"))
    raise ValueError(f"progression operation {op!r} is not defined")


POINT_BUY_ABILITIES = ("str", "per", "end", "int", "wil", "agi", "cha", "lck")


def point_buy(creation, attributes):
    """A creation point-buy checked against progression's `creation` block (docs/core/progression.md,
    rule 7): the attributes as assigned, before race and creation perks. Each attribute must be
    given and lie from attribute_min to attribute_max, in ability order; then the points spent,
    each attribute minus attribute_start (an attribute under the start frees points), may not pass
    attribute_points. Fewer points are a draft, not an error."""
    start, lowest, points, highest = creation["attribute_start"], creation["attribute_min"], creation["attribute_points"], creation["attribute_max"]
    for ability in POINT_BUY_ABILITIES:
        if ability not in attributes:
            return {"error": f"attribute {ability} is missing"}
        value = attributes[ability]
        if value < lowest:
            return {"error": f"attribute {ability} is {value}, under the point-buy min of {lowest}"}
        if value > highest:
            return {"error": f"attribute {ability} is {value}, over the point-buy max of {highest}"}
    spent = sum(attributes[ability] - start for ability in POINT_BUY_ABILITIES)
    if spent > points:
        return {"error": f"{spent} points spent, more than the {points} to distribute"}
    return {"spent": spent, "left": points - spent}


def weapon_family(ref):
    """The row of a weapon family ref (weapon_families/core.json): its skill and properties."""
    rows = {f"core:weapon_family/{row['key']}": row for row in load_data("weapon_families/core.json")["weapon_families"]}
    return rows[ref]


def weapon_fits(wanted, skill, properties):
    """Whether a weapon of this skill (a core:skill ref) and these properties meets a weapon
    requirement or a family row: the skill, every allowed property, and none denied."""
    carried = set(properties)
    return skill == wanted["skill"] and set(wanted.get("allow_properties", [])) <= carried and not set(wanted.get("deny_properties", [])) & carried


def perk_options(actor, held, points, tags, keys=None):
    """What a character can take at a level up (docs/core/progression.md#what-is-open): the unspent
    skill points, the tag skills, and each perk (the `keys` given, else every perk in data order) as
    take_perk words it. A creation draft is the same call at level 1."""
    perks = keys if keys is not None else [row["key"] for row in load_data("features/core.json")["features"] if row["type"] == "perk"]
    options = []
    for key in perks:
        checked = take_perk(actor, held, key)
        if "error" in checked:
            return checked
        options.append(checked)
    return {"skill_points": points, "tag_skills": tags, "options": options}


TEMPLATE_ONLY_FLAG = "template_only"
NEEDS_TEMPLATE = "template"


def take_perk(actor, held, key):
    """One perk checked against a sheet (docs/core/progression.md, rule 5): rank, level,
    attributes, skills, and perks, in that order; the next rank is taken only when none fails."""
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    if key not in features:
        return {"error": f'perk "{key}" is not defined'}
    feature = features[key]
    if feature["type"] != "perk":
        return {"error": f'feature "{key}" is not a perk'}
    ranks = feature.get("ranks") or 1
    rank = held.get(key, 0)
    need = feature.get("prerequisite") or {}
    unmet = []
    if rank >= ranks:
        unmet.append({"needs": "rank", "max": ranks, "has": rank})
    level = actor.get("level", 1)
    # A tiered perk's next tier has its own gate (rank_levels, GD_S05_03).
    gate = need.get("level", 0)
    if feature.get("rank_levels") and rank < len(feature["rank_levels"]):
        gate = feature["rank_levels"][rank]
    if gate > level:
        unmet.append({"needs": "level", "min": gate, "has": level})
    attributes = actor.get("attributes", {})
    for ability in sorted(need.get("abilities", {})):
        has = attributes.get(ability, 0)
        if has < need["abilities"][ability]:
            unmet.append({"needs": "attribute", "key": ability, "min": need["abilities"][ability], "has": has})
    for requirement in need.get("skills", []):
        keys = [ref.rsplit("/", 1)[-1] for ref in requirement["any_of"]]
        best = max(read_skill(actor, skill)["value"] for skill in keys)
        if best < requirement["min"]:
            unmet.append({"needs": "skill", "keys": keys, "min": requirement["min"], "has": best})
    for item in need.get("perks", []):
        # A held perk { perk, rank } needs that rank, 1 when left out (M3-14, M5-70).
        ref, wanted = item["perk"], item.get("rank", 1)
        has = held.get(ref.rsplit("/", 1)[-1], 0)
        if has < wanted:
            entry = {"needs": "perk", "key": ref.rsplit("/", 1)[-1]}
            if wanted > 1:
                entry.update({"min": wanted, "has": has})
            unmet.append(entry)
    # The held weapon, by skill and properties (GD_S17_07): no weapon in hand fails the entry.
    named = need.get("weapon")
    if named:
        # A family (GD_S17_14) is read as the skill and properties of its row.
        wanted = named if "family" not in named else weapon_family(named["family"])
        held_weapon = actor.get("weapon") or {}
        if not weapon_fits(wanted, held_weapon.get("skill"), held_weapon.get("properties", [])):
            if "family" in named:
                entry = {"needs": "weapon", "family": named["family"].rsplit("/", 1)[-1]}
            else:
                entry = {"needs": "weapon", "skill": wanted["skill"].rsplit("/", 1)[-1]}
                entry.update({name: wanted[name] for name in ("allow_properties", "deny_properties") if name in wanted})
            unmet.append(entry)
    # A held perk that excludes this one, or that this one excludes, blocks it: the trip line
    # blocks the disarm line (docs/core/progression.md#excluded-perks, GD_S05_04).
    for other in sorted(held):
        listed = {ref.rsplit("/", 1)[-1] for ref in feature.get("excludes") or []}
        back = {ref.rsplit("/", 1)[-1] for ref in features.get(other, {}).get("excludes") or []}
        if held[other] > 0 and (other in listed or key in back):
            unmet.append({"needs": "not_excluded", "key": other})
    # A template-only perk is granted by a character template, never taken at a level up (GD_S20_16).
    if feature.get(TEMPLATE_ONLY_FLAG):
        unmet.append({"needs": NEEDS_TEMPLATE})
    if unmet:
        return {"taken": False, "perk": key, "rank": rank, "unmet": unmet}
    return {"taken": True, "perk": key, "rank": rank + 1, "unmet": []}


def read_skill(actor, key, groups=None):
    """One skill off a sheet (docs/core/progression.md#two-sheets-one-rule-set). A full sheet reads the
    written value, else the skill's start; a grouped sheet (`groups` given) reads the start plus the
    member's group ranks, or the start alone for an untracked group."""
    governing = {s["key"]: s["associated_ability"] for s in load_data("skills/core.json")["skills"]}
    if key not in governing:
        return {"error": f'skill "{key}" is not defined'}
    rule = load_data("progression/core.json")["progression"]["skill_start"]
    start = evaluate_formula(rule, {}, {"attribute": actor.get("attributes", {}).get(governing[key], 0)})
    if groups is None:
        written = actor.get("skills", {})
        if key in written:
            return {"value": written[key], "read_from": "sheet"}
        return {"value": start, "read_from": "start"}
    group = next(g for g in load_data("skill_groups/core.json")["skill_groups"] if f"core:skill/{key}" in g["skills"])
    if not group["is_tracked"]:
        return {"value": start, "read_from": "start"}
    return {"value": start + groups.get(group["key"], 0), "read_from": "group"}


def emit_perk(feature, rank):
    """A perk's modifiers at a rank (docs/modules/progression.md#perks-and-traits): an add at
    value x rank, a multiply of m at 1 + (m - 1) x rank, a grant or a set once. A target in
    rank_values takes that rank's value instead (GD_S05_03)."""
    emitted = []
    for modifier in feature.get("modifiers", []):
        modifier = dict(modifier)
        by_rank = feature.get("rank_values", {}).get(modifier["target"])
        if by_rank is not None:
            modifier["value"] = by_rank[min(rank, len(by_rank)) - 1]
        elif operation_of(modifier) == "add":
            modifier["value"] = modifier["value"] * rank
        elif operation_of(modifier) == "multiply":
            modifier["value"] = 1 + (modifier["value"] - 1) * rank
        emitted.append(modifier)
    return emitted


def list_perks(perks):
    """A character's perks, key to rank, in key order: each one's ref, label, type, rank, and
    what it emits at that rank (docs/core/progression.md#a-characters-perks), as
    {"perks": [...]}. A key that is not a feature answers {"error": 'feature "<key>" is not
    defined'}, as the other runners answer a rule error."""
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    items = []
    for key in sorted(perks or {}):
        feature = features.get(key)
        if feature is None:
            return {"error": f'feature "{key}" is not defined'}
        rank = perks[key]
        items.append({"perk": f"core:feature/{key}", "label": feature["label"], "type": feature["type"], "rank": rank, "modifiers": emit_perk(feature, rank)})
    return {"perks": items}


def held_perk_modifiers(perks):
    """The modifiers of perks held as {perk, rank} (M3-15), in list order."""
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    modifiers = []
    for held in perks:
        modifiers += emit_perk(features[held["perk"].rsplit("/", 1)[-1]], held.get("rank", 1))
    return modifiers


def scaled_hp(formula, share):
    """floor(formula x share), with a tolerance so a share stored just under its decimal (0.7 is
    0.6999...) does not lose a point: 90 x 0.7 is 63, not 62. Go's monster sheet does the same."""
    return math.floor(formula * share + 1e-9)


def monster_sheet_refusal(row):
    """Why monster_sheet refuses a row, or None: a level over max_level, a written skill over
    skill_cap, or an unknown perk. A custom monster drops a player's other limits
    (docs/core/actor-sheet.md#a-custom-monster)."""
    progression = load_data("progression/core.json")["progression"]
    level = row.get("level", 1)
    if level > progression["max_level"]:
        return f"level {level} is over the maximum level {progression['max_level']}"
    for key, value in sorted(row.get("skills", {}).items()):
        if value > progression["skill_cap"]:
            return f'skill "{key}" {value} is over the skill cap {progression["skill_cap"]}'
    features = {feature["key"] for feature in load_data("features/core.json")["features"]}
    for held in row.get("perks", []):
        key = held["perk"].rsplit("/", 1)[-1]
        if key not in features:
            return f'perk "{key}" is not defined'
    return None


def run_monster_sheet(vector):
    """A monster's stats and skills by the player rules (docs/core/actor-sheet.md)."""
    row = vector["monster"]
    refusal = monster_sheet_refusal(row)
    if refusal:
        return {"error": refusal}
    attributes = row.get("attributes", {})
    perk_modifiers = held_perk_modifiers(row.get("perks", []))
    actor = {"attributes": attributes, "level": row.get("level", 1)}
    result = run_derived({"actor": actor, "modifiers": perk_modifiers})
    progression = load_data("progression/core.json")["progression"]
    # Its HP: the player formula before perks, times its role's share, rounded down and at
    # least 1; the perks' hp modifiers apply after (DE_S02_03, docs/core/actor-sheet.md).
    formula = run_derived({"actor": actor, "modifiers": [m for m in perk_modifiers if m["target"] != "hp"]})["hp"]
    share = progression["monster_hp_multiplier"][row.get("role", "standard")]
    result["hp"] = apply_modifiers(max(1, scaled_hp(formula, share)), [m for m in perk_modifiers if m["target"] == "hp"])
    rows = {s["key"]: s for s in load_data("skills/core.json")["skills"]}
    growth = progression.get("monster_skill_growth", {"per_level": 0, "categories": []})
    level = row.get("level", 1)
    written = row.get("skills", {})
    skills = {}
    for key in vector.get("read_skills", []):
        if key in written:
            skills[key] = written[key]
        elif key in rows:
            start = evaluate_formula(progression["skill_start"], {}, {"attribute": attributes.get(rows[key]["associated_ability"], 0)})
            if rows[key]["category"] in growth["categories"]:
                start = min(progression["skill_cap"], start + growth["per_level"] * level)
            skills[key] = start
        if key in skills:
            skills[key] = apply_modifiers(skills[key], [m for m in perk_modifiers if m["target"] == key])
        else:
            return {"error": f'skill "{key}" is not defined'}
    result["skills"] = skills
    # Its maneuvers: the ones the row lists and the ones its perks unlock; a rider perk puts
    # its maneuver on the monster's plain attacks that fit it, and no two held perks exclude
    # each other (GD_S05_04).
    features = {f["key"]: f for f in load_data("features/core.json")["features"]}
    held = [features[item["perk"].rsplit("/", 1)[-1]] for item in row.get("perks", [])]
    unlocked = [ref for feature in held for ref in feature.get("unlocks", []) if ref.startswith("core:maneuver/")]
    result["maneuvers"] = sorted(set(row.get("maneuvers", [])) | set(unlocked))
    for index, first in enumerate(held):
        for second in held[index + 1:]:
            if f"core:feature/{second['key']}" in first.get("excludes", []) or f"core:feature/{first['key']}" in second.get("excludes", []):
                return {"error": f"perks {first['key']} and {second['key']} exclude each other"}
    riders = sorted(feature["rider"] for feature in held if feature.get("rider"))
    if riders:
        result["riders"] = riders
    return result


POOL_OF_PARAMETER = {"health": "hp", "mana": "mp", "stamina": "stamina"}
USED_BY_CONSUMING = ("drink", "eat")


def _origin_of(item, effect):
    """The effect's own origin, else the default for food or for a consumable."""
    if "origin" in effect:
        return effect["origin"]
    emitter = "food" if item["type"] == "food" else "consumable"
    row = next(o for o in load_data("origins/core.json")["origins"] if emitter in o.get("default_for", []))
    return f"core:origin/{row['key']}"


def run_consume(vector):
    """Use items and let time pass (docs/core/modifier.md#effects-over-time)."""
    items = {row["key"]: row for row in load_data("equipment/consumables.json")["equipment"]}
    policies = origin_policies()
    actions = load_data("actions/core.json")
    seconds_per_turn = actions["seconds_per_turn"]
    # At a table a stamina restore is AP that arrives next turn (docs/core/actions.md#one-rule-set-two-clocks).
    at_table = vector.get("at_table", False)
    stamina_per_ap, ap_cap = actions["stamina_per_ap"], actions["pool"]["cap"]
    table = {"ap": vector["current"].get("ap", 0), "pending_ap": 0, "stamina": 0}
    decay = load_data("rest/core.json")["toxicity_decay"]["per_second"]
    pools = dict(vector["current"])
    toxicity = pools.pop("toxicity", 0)
    pools.pop("ap", None)

    def restore(pool, amount):
        if at_table and pool == "stamina":
            table["stamina"] += amount
            table["pending_ap"] += table["stamina"] // stamina_per_ap
            table["stamina"] %= stamina_per_ap
        else:
            pools[pool] = min(pools[pool] + amount, maximum[pool])
    maximum = vector["max"]
    ticks, held, refused = [], [], []

    def advance(seconds):
        nonlocal toxicity
        toxicity = max(0, toxicity - decay * seconds)
        for tick in ticks:
            pool = tick["pool"]
            restore(pool, tick["magnitude"] * min(seconds, tick["seconds_left"]))
            tick["seconds_left"] -= seconds
        for row in held:
            row["seconds_left"] -= seconds
        ticks[:] = [tick for tick in ticks if tick["seconds_left"] > 0]
        held[:] = [row for row in held if row["seconds_left"] > 0]

    def consume(event):
        item = items[event["item"]]
        food = item["type"] == "food"
        if item["consumable"]["delivery"] not in USED_BY_CONSUMING or (food and event.get("in_combat")):
            refused.append(event["item"])
            return
        nonlocal toxicity
        toxicity += item["consumable"].get("toxicity", 0)
        source = f"{'food' if food else 'item'}:{event['item']}"
        effects = item["consumable"]["effects"]
        gone = {_origin_of(item, e) for e in effects if policies[_origin_of(item, e)] == "replace"}
        ticks[:] = [t for t in ticks if t["origin"] not in gone and t["source"] != source]
        held[:] = [m for m in held if m["origin"] not in gone and m["source"] != source]
        for effect in effects:
            key = effect["effect"].rsplit("/", 1)[-1]
            duration = effect.get("duration", 1)
            origin = _origin_of(item, effect)
            if key == "restore_resource":
                pool = POOL_OF_PARAMETER[effect["parameter"]]
                if duration == 1:
                    restore(pool, effect["magnitude"])
                else:
                    ticks.append({"source": source, "origin": origin, "pool": pool,
                                  "magnitude": effect["magnitude"], "seconds_left": duration})
            elif duration > 1:
                operation = "resist" if key == "resist" else "add" if "magnitude" in effect else "grant"
                held.append({"source": source, "origin": origin, "target": effect.get("parameter", key), "operation": operation,
                             "value": effect.get("magnitude", 1), "seconds_left": duration})

    for event in vector["events"]:
        if "item" in event:
            consume(event)
        elif "turns" in event:
            for _ in range(event["turns"]):
                # The AP restored last turn arrives at the start of this one, up to the pool cap.
                table["ap"] = min(table["ap"] + table["pending_ap"], ap_cap)
                table["pending_ap"] = 0
                advance(seconds_per_turn)
        else:
            advance(event["advance"])
    # Overdosed while toxicity stays above the limit (docs/core/modifier.md#toxicity).
    limit = maximum.get("toxicity")
    conditions = ["core:condition/overdosed"] if limit is not None and toxicity > limit else []
    result = {**pools, "toxicity": toxicity, "conditions": conditions, "ticks": ticks, "modifiers": held, "refused": refused}
    if at_table:
        result.update(ap=table["ap"], pending_ap=table["pending_ap"])
    return result
POOLS = ("hp", "mp", "sp", "ap")


def new_stored_actor(new):
    """A new stored actor (docs/core/state.md#the-stored-actor, BE_S23_03): that level, xp 0, nothing
    held, and every pool full at the maximum the derived stats give."""
    level = new.get("level", 1)
    derived = run_derived({"actor": {"attributes": new["attributes"], "level": level}})
    return {
        "attributes": new["attributes"], "level": level, "xp": 0, "skills": {}, "tags": list(new.get("tags", [])),
        "growth": {"hp": 0, "mp": 0, "sp": 0}, "resources": {pool: derived[pool] for pool in POOLS},
        "conditions": [], "modifiers": [], "flags": [], "inventory": [], "equipped": {},
    }


def run_stored_actor(vector):
    """A stored actor comes back unchanged, if it is consistent (docs/core/state.md); with `new`, a new
    one is made."""
    if "new" in vector:
        if "actor" in vector:
            return {"error": "stored_actor takes actor or new, not both"}
        return {"actor": new_stored_actor(vector["new"])}
    actor = vector["actor"]
    seen = set()
    for item in actor["inventory"]:
        if item["id"] in seen:
            return {"error": f"inventory: id {item['id']} is used twice"}
        seen.add(item["id"])
    for slot, item_id in sorted(actor["equipped"].items()):
        if item_id not in seen:
            return {"error": f"equipped {slot}: no inventory item {item_id}"}
    return {"actor": actor}


def run_share(vector):
    """What one ally gets from the sharers near it (docs/core/share.md, M3-14)."""
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    groups = {row["key"]: row for row in load_data("summons/bonuses.json")["summon_bonuses"]}
    modifier_of = load_data("formulas/attribute_modifier.json")["expression"]
    elapsed = vector.get("elapsed_turns", 0)
    emitted = []
    for sharer in vector["sharers"]:
        perk = features.get(sharer["perk"])
        if perk is None:
            return {"error": f'feature "{sharer["perk"]}" is not defined'}
        share = perk.get("share")
        if share is None:
            return {"error": "share needs a perk with a share object"}
        rank = sharer.get("rank", 1)
        group = groups[share["bonus"].rsplit("/", 1)[-1]]
        rank_share = share.get("rank_share", group["rank_share"])
        if not 1 <= rank <= len(rank_share) or rank > perk.get("ranks", 1):
            return {"error": f'share rank "{rank}" is not defined'}
        if sharer["distance"] > share["range"]:
            continue
        attribute = sharer["attributes"].get(group["attribute"], 0)
        modifier = evaluate_formula(modifier_of, {}, {"attribute": attribute})
        value = math.floor(max(modifier, 0) * rank_share[rank - 1])
        if value <= 0:
            continue
        for target in group["attributes"]:
            emitted.append({"target": target, "operation": "add", "value": value,
                            "source": f"share:{perk['key']}:{sharer['name']}", "origin": "core:origin/morale",
                            "duration": "turns", "turns": share["turns"]})
    live = live_modifiers(emitted, elapsed)
    bonus = {}
    for modifier in live:
        if modifier["target"] not in bonus:
            bonus[modifier["target"]] = apply_modifiers(0, [m for m in live if m["target"] == modifier["target"]])
    return {"modifiers": live, "bonus": bonus}


def run_command_summons(vector):
    """What each of a commander's summons gets from an order and a held command
    (docs/core/commanding.md, GD_S06_03)."""
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    commander = vector["commander"]
    summons = vector["summons"]
    granted = {name: [] for name in summons}
    ap = 0
    if "order" in vector:
        perk = features.get(commander.get("perk", ""))
        command = perk.get("command") if perk else None
        if command is None:
            return {"error": "an order needs a perk with a command object"}
        targets = vector["order"]["targets"]
        for name in targets:
            if name not in granted:
                return {"error": f"{name} is not an active summon"}
        if command["reach"] == "one" and len(targets) > 1:
            return {"error": f"an order with {perk['key']} reaches 1 summon, not {len(targets)}"}
        base = next(a["cost"] for a in load_data("actions/core.json")["actions"] if a["key"] == "command")
        ap = max(apply_modifiers(base, [m for m in commander.get("modifiers", []) if m["target"] == "command"]), 0)
        for name in targets:
            granted[name].append({"target": "ap", "operation": "add", "value": command["ap"],
                                  "source": f"command:{perk['key']}:{commander['name']}", "origin": "core:origin/morale",
                                  "duration": "turns", "turns": command["turns"]})
    held = commander.get("concentration")
    if held is not None:
        from casting_reference import load_data as load_casting_data  # spell bases resolved

        spells = {row["key"]: row for row in load_casting_data("spells/core.json")["spells"]}
        if held not in spells:
            return {"error": f"{held} is not a spell"}
        for applied in spells[held]["effects"]:
            if applied["effect"] != "core:effect/command_summons":
                continue
            for name in summons:
                granted[name].append({"target": "attack_roll", "operation": "add", "value": applied["magnitude"],
                                      "source": f"command:{held}:{commander['name']}", "origin": "core:origin/morale",
                                      "duration": "while_applied"})
    return {"ap": ap, "modifiers": granted}


ENCOUNTER_START = "start"
ENCOUNTER_TURN_END = "turn_end"
START_COMBAT = "combat"
START_SURPRISE = "surprise"


def initiative_key(combatant):
    """Highest initiative first, then AGI, then LCK, then the roll-off lowest first
    (docs/core/derived.md#initiative-ties)."""
    return (-combatant["initiative"], -combatant["agi"], -combatant["lck"], combatant.get("rolls", []))


def encounter_view(state):
    """The state with whose turn it is (current, with its start) and whose comes next."""
    order, turn = state["order"], state["turn"]
    current = {"id": order[turn]}
    if state["round"] == 0:
        current["start"] = START_SURPRISE
    elif order[turn] not in state["acted"]:
        current["start"] = START_COMBAT
    return {"encounter": state, "current": current, "next": order[advance(state)["turn"]]}


def advance(state):
    """The state after the current turn ends: the next actor in the round, or round + 1 from the
    top. In the surprise round only the ambushers act."""
    order, turn, round_ = state["order"], state["turn"], state["round"]
    acted = state["acted"] + ([order[turn]] if order[turn] not in state["acted"] else [])
    for index in range(turn + 1, len(order)):
        if round_ > 0 or order[index] in state["surprise"]:
            return {**state, "turn": index, "acted": acted}
    return {**state, "round": round_ + 1, "turn": 0, "acted": acted}


def run_encounter(vector):
    """An offline fight (docs/backend/sessions.md#encounters): the initiative order, whose turn it
    is, and the round. It holds no dice: the roll-off is an input, kept in the step."""
    if vector["operation"] == ENCOUNTER_TURN_END:
        if "encounter" not in vector:
            return {"error": "turn_end needs the encounter"}
        return encounter_view(advance(vector["encounter"]))
    combatants = vector["combatants"]
    seen = set()
    for combatant in combatants:
        if combatant["id"] in seen:
            return {"error": f"{combatant['id']} is in the fight twice"}
        seen.add(combatant["id"])
    ranked = sorted(combatants, key=initiative_key)
    for first, second in zip(ranked, ranked[1:]):
        if initiative_key(first) == initiative_key(second):
            return {"error": f"{first['id']} and {second['id']} tie: roll off again"}
    order = [combatant["id"] for combatant in ranked]
    surprise = [combatant["id"] for combatant in ranked if combatant.get("surprise")]
    state = {"round": 0 if surprise else 1, "order": order, "turn": order.index(surprise[0]) if surprise else 0, "acted": [], "surprise": surprise}
    return encounter_view(state)


# The arena (BE_S08_32, docs/backend/sessions.md#the-arena): a fight turn by turn over encounter,
# action_menu, and attack_sequence. It adds no rule: it holds the pools, draws every roll from a
# seed, and writes each turn's AP into a ledger.
ARENA_START = "start"
ARENA_ACT = "act"
ARENA_TURN_END = "turn_end"
ARENA_AUTO = "auto"
ARENA_MASK = (1 << 64) - 1
ARENA_GAMMA = 0x9E3779B97F4A7C15
ARENA_MIX_ONE = 0xBF58476D1CE4E5B9
ARENA_MIX_TWO = 0x94D049BB133111EB
ARENA_MAX_ROUNDS = 50
ARENA_STRIKES_DRAWN = 8
ARENA_DRAW = "draw"
KIND_ATTACK = "attack"
VERDICT_SPENT = "spent"
VERDICT_HELD = "held"
VERDICT_PASSED = "passed"
VERDICT_UNSPENT = "unspent"


def arena_draw(arena, sides):
    """The next roll, 1 to sides: SplitMix64 at the seed plus the draw count, so a step needs no
    hidden generator and a replay is the same."""
    arena["draws"] += 1
    value = (arena["seed"] + arena["draws"] * ARENA_GAMMA) & ARENA_MASK
    value = ((value ^ (value >> 30)) * ARENA_MIX_ONE) & ARENA_MASK
    value = ((value ^ (value >> 27)) * ARENA_MIX_TWO) & ARENA_MASK
    return 1 + (value ^ (value >> 31)) % sides


def arena_rolls(arena, dice):
    """The attack and damage rolls of up to ARENA_STRIKES_DRAWN strikes, drawn on a copy: only the
    strikes made are kept, by the draws they used."""
    scratch = {"seed": arena["seed"], "draws": arena["draws"]}
    count, sides = (int(part) for part in dice.split("d"))
    rolls = []
    for _ in range(ARENA_STRIKES_DRAWN):
        attack = arena_draw(scratch, 100)
        rolls.append({"attack": attack, "damage": sum(arena_draw(scratch, sides) for _ in range(count))})
    return rolls


def arena_combatant(arena, key):
    return next(combatant for combatant in arena["combatants"] if combatant["id"] == key)


def arena_menu(arena, combatant, ap):
    return run_action_menu({**combatant["menu"], "ap": ap, "turn_start": True})


def arena_turn(arena, key):
    combatant = arena_combatant(arena, key)
    return {"id": key, "ap_start": combatant["ap"], "ap": combatant["ap"], "actions": []}


def arena_view(arena, **rest):
    view = {"arena": arena, **rest}
    if "winner" not in arena:
        view["current"] = {"id": arena["turn"]["id"], "ap": arena["turn"]["ap"]}
    return view


def arena_opponents(arena, combatant):
    return [other for other in arena["combatants"] if other["side"] != combatant["side"] and other["hp"] > 0]


def arena_winner(arena):
    for side in {combatant["side"] for combatant in arena["combatants"]}:
        if not any(other["hp"] > 0 for other in arena["combatants"] if other["side"] != side):
            return side
    return None


def arena_act(arena, entry_key):
    """One menu entry of the actor on turn: refused unless it is available, then its strikes run
    through attack_sequence on the rolls the seed gives, and its AP is spent."""
    turn = arena["turn"]
    actor = arena_combatant(arena, turn["id"])
    menu = arena_menu(arena, actor, turn["ap"])
    entry = next((candidate for candidate in menu["entries"] if candidate["key"] == entry_key), None)
    if entry is None:
        return {"error": f'"{entry_key}" is not in the menu of {actor["id"]}'}
    if not entry["available"]:
        return {"error": f'"{entry_key}" is not available to {actor["id"]}: {entry["why"]}'}
    if entry["kind"] != KIND_ATTACK:
        return {"error": f'the arena resolves attacks; "{entry_key}" is a {entry["kind"]}'}
    foes = arena_opponents(arena, actor)
    result = run_attack_sequence({
        "action": entry_key, "loadout": actor["menu"]["loadout"], "ap": turn["ap"], "attacker": actor["attacker"],
        "foes": [{**foe["defender"], "hp": foe["hp"]} for foe in foes], "damage": actor["damage"],
        "rolls": arena_rolls(arena, actor["dice"])})
    if "error" in result:
        return result
    arena["draws"] += 2 * len(result["strikes"])
    for foe, hp in zip(foes, result["hp"]):
        foe["hp"] = hp
    turn["actions"].append({"entry": entry_key, "ap": result["ap"]})
    turn["ap"] -= result["ap"]
    winner = arena_winner(arena)
    if winner:
        arena["winner"] = winner
    return {"entry": entry_key, "ap": result["ap"], "lost": result["lost"], "strikes": result["strikes"]}


def arena_end_turn(arena, passing):
    """Close the actor's turn in the ledger: spent, held, or unspent (an affordable entry is left,
    which needs pass: true and is then passed); then the next living actor's turn opens."""
    turn = arena["turn"]
    actor = arena_combatant(arena, turn["id"])
    menu = arena_menu(arena, actor, turn["ap"])
    left = [entry for entry in menu["entries"] if entry["available"] and entry["ap"] > 0]
    if left and not passing:
        return {"error": f'{actor["id"]} has {turn["ap"]} AP and can still take {left[0]["key"]} ({left[0]["ap"]} AP): end the turn with pass: true'}
    if left:
        verdict = VERDICT_PASSED
    elif turn["ap"] > 0 and menu["end_turn"]["held"] > 0:
        verdict = VERDICT_HELD
    else:
        verdict = VERDICT_SPENT
    arena["ledger"].append({
        "round": arena["encounter"]["round"], "id": turn["id"], "ap_start": turn["ap_start"],
        "actions": turn["actions"], "ap_end": turn["ap"], "verdict": verdict})
    encounter = arena["encounter"]
    while True:
        encounter = advance(encounter)
        if arena_combatant(arena, encounter["order"][encounter["turn"]])["hp"] > 0:
            break
    arena["encounter"] = encounter
    if encounter["round"] > ARENA_MAX_ROUNDS:
        arena["winner"] = ARENA_DRAW
        return None
    arena["turn"] = arena_turn(arena, encounter["order"][encounter["turn"]])
    return None


def arena_play_auto(arena):
    """Every auto actor on turn takes the first attack its AP covers until none is left, then ends
    its turn, until a manual actor is on turn or the fight is over."""
    while "winner" not in arena and arena_combatant(arena, arena["turn"]["id"])["control"] == ARENA_AUTO:
        actor = arena_combatant(arena, arena["turn"]["id"])
        while "winner" not in arena:
            menu = arena_menu(arena, actor, arena["turn"]["ap"])
            pick = next((e for e in menu["entries"] if e["kind"] == KIND_ATTACK and e["available"] and e["ap"] > 0), None)
            if pick is None:
                break
            if "error" in arena_act(arena, pick["key"]):
                break
        if "winner" not in arena:
            arena_end_turn(arena, True)


class Hand(StrEnum):
    EMPTY = "empty"
    LIGHT = "light"
    ONE_HANDED = "one_handed"
    TWO_HANDED = "two_handed"


class Property(StrEnum):
    FINESSE = "finesse"
    LIGHT = "light"
    TWO_HANDED = "two_handed"


class Ability(StrEnum):
    STR = "str"
    AGI = "agi"
    LCK = "lck"


class Skill(StrEnum):
    EVASION = "evasion"


class Side(StrEnum):
    FOES = "foes"


class Control(StrEnum):
    MANUAL = "manual"


MONSTER_PREFIX = "core:monster/"
SKILL_PREFIX = "core:skill/"
GROWTH = "growth"
ARMOR_DR = 0
SHEET_FIELDS = ("attributes", "level", "skills", "role", "perks", "maneuvers")
ENCOUNTER_KEYS = ("id", "initiative", "agi", "lck", "rolls")


@lru_cache(maxsize=None)
def foe_monsters():
    """Every core monster by its ref, composed as the Go catalog composes it (the fighters are built
    from that row): its base's fields under its overrides, with the base's attribute growth left out.
    validate resolves a base's growth, so the growth is taken out of its base cache for this resolve
    and put back after."""
    saved = validate._BASE_CACHE
    validate._BASE_CACHE = {key: {field: value for field, value in base.items() if field != GROWTH}
                            for key, base in validate._base_cache().items()}
    try:
        data = {"monsters": collection.monster_rows(DATA_DIR)}
        validate._resolve_monster_bases(data, [])
    finally:
        validate._BASE_CACHE = saved
    return {MONSTER_PREFIX + row["key"]: row for row in data["monsters"]}


def main_hand(properties):
    """The main hand a weapon's properties make: two-handed first, then light, else one-handed
    (docs/core/combat.md#attacks-by-loadout)."""
    if Property.TWO_HANDED in properties:
        return Hand.TWO_HANDED
    if Property.LIGHT in properties:
        return Hand.LIGHT
    return Hand.ONE_HANDED


def off_hand(properties):
    """The off hand of a foe: a two-handed weapon fills it too, else it is empty
    (docs/core/combat.md#attacks-by-loadout)."""
    return Hand.TWO_HANDED if Property.TWO_HANDED in properties else Hand.EMPTY


def arena_build_foes(foes):
    """One arena_combatant per foe, per count, built from the monster rows and the commands that
    already answer each field (docs/backend/sessions.md#building-the-fighters, BE_S08_36). Each is
    on the foes side; foes made from one entry carry `rolls` that put the lower number first. A
    refusal is `{"error": ...}`. run_arena's start joins them to the combatants as given."""
    built = []
    for foe in foes:
        ref = foe["monster"]
        count = foe.get("count", 1)
        if count < 1:
            return {"error": f'count {count} of "{ref}" is below 1'}
        monster = foe_monsters().get(ref)
        if monster is None:
            return {"error": f'unknown monster "{ref}"'}
        if not monster.get("attacks"):
            return {"error": f'monster "{ref}" has no attacks'}
        weapon_ref = monster["attacks"][0]["weapon"]
        weapon_row = monster_reference.weapon_row(weapon_ref)
        if weapon_row is None:
            return {"error": f'"{weapon_ref}" is not a weapon'}
        weapon = weapon_row["weapon"]
        skill = weapon["skill"].removeprefix(SKILL_PREFIX)
        sheet = run_monster_sheet({"monster": {field: monster[field] for field in SHEET_FIELDS if field in monster},
                                   "read_skills": [skill, Skill.EVASION]})
        if "error" in sheet:
            return sheet
        key = ref.removeprefix(MONSTER_PREFIX)
        properties = list(weapon.get("properties", []))
        attributes = monster["attributes"]
        ability = Ability.AGI if Property.FINESSE in properties else Ability.STR
        for number in range(1, count + 1):
            built.append({
                "id": key if count == 1 else f"{key}-{number}",
                "side": Side.FOES,
                "control": foe.get("control", Control.MANUAL),
                "initiative": sheet["initiative"],
                "agi": attributes.get(Ability.AGI, 0),
                "lck": attributes.get(Ability.LCK, 0),
                "ap": sheet["ap"],
                "hp": sheet["hp"],
                "menu": {"actor": {"attributes": attributes},
                         "loadout": {"main": main_hand(properties), "off": off_hand(properties), "main_skill": weapon["skill"],
                                     "weapon_properties": properties}},
                "attacker": {"skill": sheet["skills"][skill], "attributes": attributes, "weapon_properties": properties},
                "damage": {"type": weapon["damage"]["type"], "ability": ability},
                "dice": weapon["damage"]["dice"],
                "defender": {"evasion_skill": sheet["skills"][Skill.EVASION], "armor_dr": ARMOR_DR},
                "rolls": [number],
            })
    return built


def run_arena(vector):
    """The arena command: start a fight, take one menu entry, or end the turn; an auto side plays
    its own turns in the same call."""
    operation = vector["operation"]
    if operation == ARENA_START:
        built = arena_build_foes(vector.get("foes", []))
        if isinstance(built, dict):
            return built
        combatants = [{**c, "hp_max": c["hp"], "control": c.get("control", Control.MANUAL)} for c in vector.get("combatants", []) + built]
        started = run_encounter({"operation": ENCOUNTER_START, "combatants": [
            {key: c[key] for key in ENCOUNTER_KEYS if key in c} for c in combatants]})
        if "error" in started:
            return started
        arena = {"seed": vector["seed"], "draws": 0, "encounter": started["encounter"], "ledger": [], "combatants": [
            {"id": c["id"], "side": c["side"], "control": c["control"], "hp": c["hp"], "hp_max": c["hp_max"], "ap": c["ap"],
             "menu": c["menu"], "attacker": c["attacker"], "damage": c["damage"], "dice": c["dice"], "defender": c["defender"]}
            for c in combatants]}
        arena["turn"] = arena_turn(arena, started["current"]["id"])
        arena_play_auto(arena)
        return arena_view(arena)
    arena = json.loads(json.dumps(vector["arena"]))
    if "winner" in arena:
        return {"error": "the fight is over"}
    if operation == ARENA_ACT:
        done = arena_act(arena, vector["entry"])
        if "error" in done:
            return done
        return arena_view(arena, action=done)
    if operation == ARENA_TURN_END:
        refused = arena_end_turn(arena, vector.get("pass", False))
        if refused:
            return refused
        arena_play_auto(arena)
        return arena_view(arena)
    return {"error": f'arena operation "{operation}" is not defined'}


EVENT_MOVE = "move"
EVENT_ATTACK = "attack"
HAND_GUN = "hand_gun"


def run_overwatch(vector):
    """Pinning Fire and Trigger Watch (docs/core/actions.md#ranged-maneuvers): which events draw a
    strike until the shooter's next turn, and the AP and rounds spent. The caller resolves each
    strike with combat at its attack."""
    rows = {row["key"]: row for row in load_data("maneuvers/core.json")["maneuvers"]}
    key = vector["maneuver"]
    if key not in rows:
        return {"error": f'maneuver "{key}" is not defined'}
    row = rows[key]
    shooter = vector.get("shooter", {})
    try:
        check_maneuver(row, COMMAND_OVERWATCH, held_refs(shooter.get("perks")), shooter.get("maneuvers"))
    except ValueError as error:
        return {"error": str(error)}
    loadout = vector.get("loadout")
    if loadout is not None and attack_sequence_of(loadout) is None:
        return {"error": no_sequence_error(loadout)}
    two_hand_guns = loadout is not None and loadout["main"] == HAND_GUN and loadout["off"] == HAND_GUN
    for refused in row.get("without_weapon_properties", []):
        if refused in shooter.get("weapon_properties", []) and not two_hand_guns:
            return {"error": f"{key} is refused with a {refused} weapon"}
    cost, _ = maneuver_cost(row, loadout)
    rounds = row.get("rounds", 1)
    if "rounds" in vector and vector["rounds"] < rounds:
        return {"error": f"{key} needs {rounds} rounds"}
    left, events = vector["ap"], vector["events"]
    shots, zone_attacks = [], []
    if row.get("hold"):
        if left < cost:
            return {"error": f"{key} needs {cost} held AP"}
        drawn = next((i for i, event in enumerate(events) if event.get("in_range")), None)
        if drawn is not None:
            shots.append({"event": drawn, "foe": events[drawn]["foe"], "attack": row.get("attack", 0)})
        spent, back, used = (cost, 0, rounds) if shots else (0, cost, 0)
    else:
        if left < cost:
            return {"error": f"{key} needs {cost} AP"}
        struck = set()
        for i, event in enumerate(events):
            if not event.get("in_zone"):
                continue
            if event["kind"] == EVENT_ATTACK:
                zone_attacks.append({"event": i, "foe": event["foe"], "attack": row["zone"]["attack"]})
            elif event["foe"] not in struck and len(shots) < rounds:
                struck.add(event["foe"])
                shots.append({"event": i, "foe": event["foe"], "attack": row.get("attack", 0)})
        spent, back, used = left, 0, rounds
    result = {"ap": spent, "ap_returned": back, "rounds": used, "shots": shots, "zone_attacks": zone_attacks}
    if "rounds" in vector:
        result["rounds_left"] = vector["rounds"] - used
    return result


# The build command (BE_S07_05, docs/backend/builds.md): list the suggested builds with their problems,
# and make a character from one at a level by a creation draft and a replay of its level-ups.
BUILD_OPERATION_LIST, BUILD_OPERATION_APPLY = "list", "apply"
BUILD_FROM_CORE, BUILD_FROM_CUSTOM = "core", "custom"
BUILD_PAGE_DIRECTORY = "docs/modules/builds/"
BUILD_PATH_PAGES = {"melee": "melee.md", "magic": "magic.md", "ranged": "ranged.md", "hybrid": "hybrids.md"}
# The creation steps a build's own draft answers for; the others (name, race, ...) are the player's.
BUILD_CREATION_STEPS = ("creation_perks", "attributes", "tag_skills")
BUILD_PLAYER_FIELDS = ("name", "sex", "race", "background")
TARGET_SKILL_POINT_POOL, TARGET_STARTING_SKILL_POINTS = "skill_point_pool", "starting_skill_points"
BUILD_ROLLS = ("luck_roll", "hp_roll", "mp_roll", "sp_roll")
BUILD_POOLS = ("hp", "mp", "sp")
BUILD_RESOURCE_POOLS = ("hp", "mp", "sp", "ap")
BUILD_MESSAGE_NO_PERK = "the build names no perk"
BUILD_MESSAGE_ONE_BUILD = "build apply takes build or one custom build"
BUILD_MESSAGE_HAS_PROBLEMS = "the build has problems: "


class BuildStop(Exception):
    """A level the replay cannot reach; the message says why."""


class BuildRuleError(Exception):
    """A rule error that is the input's fault (a roll out of range), not a stop."""


def _key(ref):
    return ref.rsplit("/", 1)[-1]


def _target(modifiers, target):
    return [modifier for modifier in modifiers if modifier["target"] == target]


def build_page(build):
    """A core build's page and the anchor of its label's heading: docs/modules/builds/melee.md#shield-bearer."""
    anchor = "".join(char for char in build["label"].lower() if char.isalnum() or char in " -_").replace(" ", "-")
    return BUILD_PAGE_DIRECTORY + BUILD_PATH_PAGES[build["path"]] + "#" + anchor


def build_draft(build, given=None):
    """The player's draft (given, or none) with the build's points (each attribute minus
    attribute_start), its creation_perks, and its tag_skills followed by the draft's; perks are the
    draft's starting perks, [] when none."""
    given = given or {}
    start = load_data("progression/core.json")["progression"]["creation"]["attribute_start"]
    draft = {field: given[field] for field in BUILD_PLAYER_FIELDS if field in given}
    draft["points"] = {ability: value - start for ability, value in build["attributes"].items()}
    draft["creation_perks"] = list(build.get("creation_perks", []))
    draft["tag_skills"] = list(build.get("suggested_tag_skills", [])) + list(given.get("tag_skills", []))
    draft["perks"] = list(given.get("perks", []))
    return draft


def build_perk_modifiers(perks):
    """The modifiers of a character's perks ({key: rank}), each at its rank, by key in sorted order."""
    features = {row["key"]: row for row in load_data("features/core.json")["features"]}
    modifiers = []
    for key in sorted(perks):
        modifiers += emit_perk(features[key], perks[key])
    return modifiers


def spend_priorities(build, skills, tags, points):
    """Spend points along skill_priorities in order, each skill up to min(to, skill_cap) at the tag or
    normal cost; skills changes in place. Returns the points left."""
    rules = load_data("progression/core.json")["progression"]
    known = {row["key"] for row in load_data("skills/core.json")["skills"]}
    for priority in build["skill_priorities"]:
        key = _key(priority["skill"])
        if key not in known:
            raise BuildStop(f'skill "{key}" is not defined')
        cost = rules["skill_cost"]["tag" if key in tags else "normal"]
        ceiling = min(priority["to"], rules["skill_cap"])
        value = skills[key]
        while points >= cost and value < ceiling:
            value += 1
            points -= cost
        skills[key] = value
    return points


def replay_build(build, state, level, rolls):
    """Play start_level to level on state (attributes, skills, tags, perks, growth, carried, level),
    committing a level only when it is reached. Returns {level, message} for the first level it
    cannot reach, or None."""
    rules = load_data("progression/core.json")["progression"]
    for current in range(rules["start_level"], level + 1):
        index = current - 1
        roll = dict.fromkeys(BUILD_ROLLS, 0)
        if 0 <= index < len(rolls):
            roll.update({field: rolls[index].get(field, 0) for field in BUILD_ROLLS})
        stopped = _replay_level(build, state, current, roll, rules)
        if stopped:
            return stopped
    return None


def _replay_level(build, state, level, roll, rules):
    start = rules["start_level"]
    perk_modifiers = build_perk_modifiers(state["perks"])
    gained = run_progression({
        "operation": "level_up",
        "actor": {"attributes": state["attributes"]},
        "luck_roll": roll["luck_roll"],
        "hp_roll": roll["hp_roll"],
        "mp_roll": roll["mp_roll"],
        "sp_roll": roll["sp_roll"],
    })
    if "error" in gained:
        raise BuildRuleError(gained["error"])
    pool = apply_modifiers(gained["skill_points"], _target(perk_modifiers, TARGET_SKILL_POINT_POOL))
    if level == start:
        pool = apply_modifiers(pool, _target(perk_modifiers, TARGET_STARTING_SKILL_POINTS))
    skills = dict(state["skills"])
    try:
        left = spend_priorities(build, skills, state["tags"], state["carried"] + max(pool, 0))
    except BuildStop as stop:
        return {"level": level, "message": str(stop)}
    perks = dict(state["perks"])
    if level != start:
        stopped = _take_level_perk(build, state, level, skills, perks)
        if stopped:
            return stopped
    state.update(skills=skills, perks=perks, carried=left, level=level)
    for pool_name, value in zip(BUILD_POOLS, (roll["hp_roll"], roll["mp_roll"], roll["sp_roll"])):
        state["growth"][pool_name] += value
    return None


def _take_level_perk(build, state, level, skills, perks):
    """Take the perk the build names for a level (in perks, in place), or return the stop."""
    ref = build["perks_by_level"].get(str(level))
    if ref is None:
        return {"level": level, "message": BUILD_MESSAGE_NO_PERK}
    actor = {"attributes": state["attributes"], "level": level, "skills": skills}
    if "weapon" in build:
        actor["weapon"] = {"skill": build["weapon"]["skill"], "properties": build["weapon"]["carries"]}
    taken = take_perk(actor, perks, _key(ref))
    if "error" in taken:
        return {"level": level, "message": taken["error"]}
    if not taken["taken"]:
        texts = ", ".join(_unmet_text(item) for item in taken["unmet"])
        return {"level": level, "message": f'perk "{ref}" is not met: {texts}'}
    perks[_key(ref)] = taken["rank"]
    return None


def _unmet_text(item):
    import creation_reference

    return creation_reference.UNMET_TEXT.get(item["needs"], lambda found: found["needs"])(item)


def check_build(build):
    """A build's problems ({level, message}): the build creation steps a draft of it fails, at level 1;
    else the first level a replay to max_level cannot reach with no race, no background, every roll 0."""
    import creation_reference

    checked = creation_reference.run_check({"draft": build_draft(build)})
    problems = [{"level": 1, "message": found["message"]} for found in checked["problems"] if found["step"] in BUILD_CREATION_STEPS]
    if problems:
        return problems
    rules = load_data("progression/core.json")["progression"]
    state = {
        "attributes": checked["attributes"],
        "skills": dict(checked["skills"]),
        "tags": [_key(ref) for ref in build["suggested_tag_skills"]],
        "perks": {_key(ref): 1 for ref in build.get("creation_perks", [])},
        "growth": dict.fromkeys(BUILD_POOLS, 0),
        "carried": 0,
        "level": rules["start_level"],
    }
    stopped = replay_build(build, state, rules["max_level"], [])
    return [stopped] if stopped else []


def list_builds(vector):
    """{builds: [{build, from, page (core only), problems}]}: core builds in data order, then
    vector["custom"], filtered by path and sub_path."""
    rows = [(build, BUILD_FROM_CORE) for build in load_data("builds/core.json")["builds"]]
    rows += [(build, BUILD_FROM_CUSTOM) for build in vector.get("custom", [])]
    path, sub_path = vector.get("path"), vector.get("sub_path")
    builds = []
    for build, source in rows:
        if path is not None and build["path"] != path:
            continue
        if sub_path is not None and build["sub_path"] != sub_path:
            continue
        listed = {"build": build, "from": source, "problems": check_build(build)}
        if source == BUILD_FROM_CORE:
            listed["page"] = build_page(build)
        builds.append(listed)
    return {"builds": builds}


def apply_build(vector):
    """{name, actor (with build_key), unspent_points, stopped}: the data build of vector["build"], or the one
    custom row (which must have no problems), made at vector["level"] from vector["draft"]."""
    custom = vector.get("custom", [])
    has_build = vector.get("build") is not None
    if has_build == bool(custom) or len(custom) > 1:
        return {"error": BUILD_MESSAGE_ONE_BUILD}
    if has_build:
        build = next((row for row in load_data("builds/core.json")["builds"] if row["key"] == vector["build"]), None)
        if build is None:
            return {"error": f'build "{vector["build"]}" is not defined'}
    else:
        build = custom[0]
        problems = check_build(build)
        if problems:
            return {"error": BUILD_MESSAGE_HAS_PROBLEMS + "; ".join(f"level {found['level']}: {found['message']}" for found in problems)}
    return _make_build(build, vector)


def _make_build(build, vector):
    """The character a build makes at the level: its creation finish, then the replay to the level."""
    import creation_reference

    rules = load_data("progression/core.json")["progression"]
    start, maximum = rules["start_level"], rules["max_level"]
    level = vector.get("level", start)
    if not start <= level <= maximum:
        return {"error": f"level {level} is not from {start} to {maximum}"}
    draft = build_draft(build, vector.get("draft"))
    finished = creation_reference.run_finish({"draft": draft})
    if "error" in finished:
        return finished
    checked = creation_reference.run_check({"draft": draft})
    made = finished["actor"]
    state = {
        "attributes": checked["attributes"],
        "skills": dict(made["skills"]),
        "tags": list(made["tags"]),
        "perks": dict(made["perks"]),
        "growth": dict.fromkeys(BUILD_POOLS, 0),
        "carried": 0,
        "level": start,
    }
    try:
        stopped = replay_build(build, state, level, vector.get("rolls", []))
    except BuildRuleError as error:
        return {"error": str(error)}
    if stopped and stopped["level"] == start:
        return {"error": stopped["message"]}
    return {
        "name": finished["name"],
        "actor": _built_actor(build, made, state, rules),
        "unspent_points": state["carried"],
        "stopped": stopped,
    }


def _built_actor(build, made, state, rules):
    """The finished actor at the level the replay reached, with the build's key."""
    level = state["level"]
    modifiers = build_perk_modifiers(state["perks"])
    # Each derived stat reads its attribute after that attribute's own modifiers (docs/core/derived.md).
    attributes = {
        ability: apply_modifiers(value, [m for m in modifiers if m.get("target") == ability])
        for ability, value in made["attributes"].items()
    }
    derived = run_derived({
        "actor": {"attributes": attributes, "level": level, "growth": state["growth"]},
        "modifiers": modifiers,
    })
    return dict(
        made,
        level=level,
        xp=evaluate_formula(rules["xp_to_reach"], {}, {"level": level}),
        skills=state["skills"],
        perks=state["perks"],
        growth=dict(state["growth"]),
        resources={pool: derived[pool] for pool in BUILD_RESOURCE_POOLS},
        build_key=build["key"],
    )


BUILD_OPERATIONS = {BUILD_OPERATION_LIST: list_builds, BUILD_OPERATION_APPLY: apply_build}


def run_build(vector):
    run = BUILD_OPERATIONS.get(vector.get("operation"))
    if run is None:
        return {"error": f'build operation "{vector.get("operation")}" is not defined'}
    return run(vector)


RUNNERS = {
    "encounter": run_encounter,
    "overwatch": run_overwatch,
    "monster_sheet": run_monster_sheet,
    "bestiary": run_bestiary,
    "resolution": run_resolution,
    "derived": run_derived,
    "formula": run_formula,
    "modifiers": run_modifiers,
    "conditions": run_conditions,
    "actions": run_actions,
    "rest": run_rest,
    "consume": run_consume,
    "stored_actor": run_stored_actor,
    "economy": run_economy,
    "combat": run_combat,
    "ammunition": run_ammunition,
    "attack_sequence": run_attack_sequence,
    "stance": run_stance,
    "action_menu": run_action_menu,
    "character_template": run_character_template,
    "arena": run_arena,
    "loot": run_loot,
    "hazard": run_hazard,
    "casting": run_casting,
    "spellcraft": run_spellcraft,
    "progression": run_progression,
    "share": run_share,
    "command_summons": run_command_summons,
    "creation": run_creation,
    "build": run_build,
}


# The vector keys that name the case rather than the input the command takes.
HARNESS_KEYS = ("name", "expect", "function")
MODEL_MODULES = {command: importlib.import_module(f"models.{command}") for command in contract_models.COMMANDS}
INPUT_MODELS = {
    command: getattr(MODEL_MODULES[command], contract_models.model_name(command, "input"))
    for command in contract_models.COMMANDS
}


def check_input(function, vector):
    """An error result when the vector's input does not fit the command's generated input model, else None."""
    model = INPUT_MODELS.get(function)
    if model is None:
        return None
    data = {key: value for key, value in vector.items() if key not in HARNESS_KEYS}
    try:
        # Strict JSON, as the Go core decodes it: "3" is not an integer there, so it is not one here.
        model.model_validate_json(json.dumps(data), strict=True)
    except ValidationError as error:
        problems = "; ".join(
            f"{'.'.join(str(part) for part in problem['loc'])}: {problem['msg']}" for problem in error.errors()
        )
        return {"error": f"{function} input is invalid: {problems}"}
    return None


def run_vector(function, vector):
    refused = check_input(function, vector)
    if refused is not None:
        return refused
    return RUNNERS[function](vector)
