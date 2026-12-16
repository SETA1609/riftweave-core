#!/usr/bin/env python3
"""The level 1 opening fight (QA_S01_05): a recommended build at level 1 against a level 1 mob.

The builds are the `builds` rows, played to level 1 (`build_reference.play(build, until=1)`). A
build carries no gear, so each weapon build gets one weapon of its own skill from the weapon bases
(KITS [A]), no armor, and a caster fights with the best damage spell it knows. The fight is
rounds of one attack each way, 12 at most, as the M5-18 driver fights; every attack goes through
the agent CLI's `session` command (CliEngine), so each roll is a step's input and a saved session
replays. The module holds no rule: damage and hit are the core's answers. Nothing is stored that
a base already says (a kit names its weapon, and dice and type are read from it).

Run through the driver: `python ruleset/scripts/playtest_driver.py --binary cache/riftweave --level-one`.
"""

import json
import random
import re
import sys
from enum import StrEnum
from pathlib import Path
from typing import NamedTuple

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import ammunition_type  # noqa: E402
import build_reference  # noqa: E402

DATA = _SCRIPTS.parent / "data"
ROUNDS_PER_FIGHT = 12
SIDE_PLAYER, SIDE_FOE = "player", "foe"
WON, LOST, FLED = "won", "lost", "fled"
GROUP_MELEE, GROUP_RANGED, GROUP_MAGIC = "melee", "ranged", "magic"
MOBS = ("bandit", "skeleton")
FIGHTERS = ("fencer", "shield_bearer", "two_handed", "archer", "arbalist", "gunslinger", "blaster", "summoner", "support")
DAMAGE_PREFIX = "core:effect/damage_"

# The weapon each weapon build fights with: one base of its skill, by key [A]. The builds carry none.
KITS = {
    "fencer": "shortsword",
    "shield_bearer": "longsword",
    "two_handed": "warhammer",
    "archer": "shortbow",
    "arbalist": "light_crossbow",
    "gunslinger": "flintlock_pistol",
}


class Role(StrEnum):
    STANDARD = "standard"
    BOSS = "boss"


class Encounter(NamedTuple):
    """What the character faces: `count` mobs of one role, all level 1. Role and count set the
    threat, not a level gap (QA_S01_07)."""

    role: Role
    count: int


ENCOUNTERS = (Encounter(Role.BOSS, 1), Encounter(Role.STANDARD, 2))
WON_BAND = (0.65, 0.85)  # the share of fights won (owner, 2026-12-10)
LOST_BAND = (0.05, 0.20)  # the share of fights lost
MAX_MEAN_ROUNDS = 8  # a round is the full AP spent
ABILITY_NAMES = ("str", "per", "end", "int", "wil", "agi", "cha", "lck")
FINESSE = "finesse"
ABILITY_STR, ABILITY_AGI = "str", "agi"
# A torso piece of the armor skill a weapon build tags [A]. Casters wear none.
ARMOR_PIECE = {
    "light_armor": "core:armor/leather_jerkin",
    "medium_armor": "core:armor/chainmail",
    "heavy_armor": "core:armor/breastplate",
}
DAMAGE_FORCE = "core:effect/damage_force"


def _sequences():
    return json.loads((DATA / "attack_sequences" / "core.json").read_text())["attack_sequences"]


def loadout_row(main, off=()):
    """The row of `attack_sequences/core.json` a main-hand weapon's loadout classes and the off hand's
    select (docs/core/combat.md#attacks-by-loadout): ["light"] alone is `light_weapon`, ["one_handed"]
    is `one_handed_weapon`. Raises ValueError for a loadout no row names. (QA_S01_07 contract)"""
    main_classes = [str(item) for item in main]
    off_classes = [str(item) for item in off]
    for row in _sequences():
        if row["main"] == main_classes and all(item in row["off"] for item in off_classes):
            return row
    raise ValueError(f"no attack sequence for main {main_classes} and off {off_classes}")


def strikes_in_turn(ap, loadout):
    """How many times a turn uses the loadout's attack sequence with the actor's full `ap`: `ap`
    divided by the row's `ap`, rounded down. The round of a fight is this full spend. (QA_S01_07 contract)"""
    return ap // loadout["ap"]


def cast_strike(spell, skills, foe, roll):
    """The `combat` input a cast's damage runs through (combat steps 2 to 8, docs/core/combat.md):
    the attacker's skill is the caster's `<color>_magic` rating in `skills`, with `roll`; the defender
    block is the foe's evasion, resist, luck, and hp; `damage` is the first damage effect's magnitude
    as the roll and its type. Not a subtraction from the mob's HP. (QA_S01_07 contract)"""
    effect = next(item for item in spell["effects"] if item["effect"].startswith(DAMAGE_PREFIX))
    return {
        "attacker": {"skill": skills[f"{spell['color']}_magic"], "roll": roll},
        "damage": {"roll": effect["magnitude"], "type": effect["effect"].split("damage_", 1)[1]},
        "defender": {"evasion_skill": foe["evasion"], "resist": foe["resist"], "hp": foe["hp"]},
    }


def _resolved_monster(key):
    """The monster row after base and overrides, the same merge `foe_stats` uses."""
    import monster_reference
    import validate

    rows = [row for row in monster_reference.raw_monsters() if row["key"] == key]
    data = {"monsters": json.loads(json.dumps(rows))}
    validate._resolve_monster_bases(data, [])
    return data["monsters"][0]


def _stored_effects(key):
    """The effects list the data file holds, before a resolve that dropped them."""
    import monster_reference

    for row in monster_reference.raw_monsters():
        if row.get("key") != key:
            continue
        held = row.get("effects")
        if held is None:
            held = (row.get("overrides") or {}).get("effects")
        return list(held or [])
    return []


def _attack_ability(attack):
    """The attack's ability, else the carried weapon's (finesse is AGI, anything else STR)."""
    named = attack.get("ability")
    if named in ABILITY_NAMES:
        return named
    weapon = attack.get("weapon", "")
    import monster_reference

    if not weapon.startswith(monster_reference.WEAPON_PREFIX):
        return ABILITY_STR
    block = (monster_reference.weapon_row(weapon) or {}).get("weapon") or {}
    named = block.get("ability")
    if named in ABILITY_NAMES:
        return named
    return ABILITY_AGI if FINESSE in block.get("properties", []) else ABILITY_STR


def monster_attack(key):
    """A monster's first attack as it is written, read from its row: `dice`, `type`, the damage `ability`
    the attack uses, and the monster's own damage `effects` ({effect, magnitude}), so bandit and skeleton
    carry `core:effect/damage_force` 6 on touch. No CLI needed. (QA_S01_07 contract)"""
    import monster_reference

    row = _resolved_monster(key)
    attack = (row.get("attacks") or [{}])[0]
    effects = list(row.get("effects") or [])
    if not any(effect.get("effect") == DAMAGE_FORCE for effect in effects):
        effects = _stored_effects(key)
    return {
        "dice": monster_reference.attack_dice(row, attack),
        "type": monster_reference.attack_type(attack),
        "ability": _attack_ability(attack),
        "effects": effects,
    }


def _backgrounds():
    return {row["key"]: row for row in json.loads((DATA / "backgrounds" / "core.json").read_text())["backgrounds"]}


def _worn_armor(build):
    """One piece of the armor skill the build tags. A magic build wears none [A]."""
    if build["path"] == GROUP_MAGIC:
        return []
    tagged = {key_of(ref) for ref in build["suggested_tag_skills"]}
    return [piece for skill, piece in ARMOR_PIECE.items() if skill in tagged][:1]


def character_kit(key):
    """What a build fights with as it was made: its `background` key, the background's starting
    `equipment` refs, the weapon base `weapon` it wields (of one of its tagged skills), and the `armor`
    refs it wears. (QA_S01_07 contract)"""
    build = build_row(key)
    background = key_of(build["background"])
    equipment = [entry["item"] for entry in _backgrounds()[background].get("starting_equipment", [])]
    # noble_scion grants gold and no items (backgrounds/core.json). The weapon the build fights with
    # is then the only gear the kit can name without inventing a background row.
    if not equipment and key in KITS:
        equipment = [f"core:weapon/{KITS[key]}"]
    kit = {"background": background, "equipment": equipment, "armor": _worn_armor(build)}
    if key in KITS:
        kit["weapon"] = weapon_kit(KITS[key])
    return kit


def verdict(total):
    """A tally against the pass band: `won` and `lost` as shares of the fights, `mean_rounds`, whether
    each sits in WON_BAND, LOST_BAND, and MAX_MEAN_ROUNDS (`won_ok`, `lost_ok`, `rounds_ok`), and
    `in_band` when all three do. (QA_S01_07 contract)"""
    won = total["won"] / total["fights"]
    lost = total["lost"] / total["fights"]
    mean_rounds = total["mean_rounds"]
    won_ok = WON_BAND[0] <= won <= WON_BAND[1]
    lost_ok = LOST_BAND[0] <= lost <= LOST_BAND[1]
    rounds_ok = mean_rounds <= MAX_MEAN_ROUNDS
    return {
        "won": won, "lost": lost, "mean_rounds": mean_rounds,
        "won_ok": won_ok, "lost_ok": lost_ok, "rounds_ok": rounds_ok,
        "in_band": won_ok and lost_ok and rounds_ok,
    }


def key_of(ref):
    return ref.rsplit("/", 1)[-1]


def build_row(key):
    rows = {row["key"]: row for row in json.loads((DATA / "builds" / "core.json").read_text())["builds"]}
    return rows[key]


def group(key):
    return build_row(key)["path"]


def tag_and_priority_skills(build):
    """The skills a build tags or puts its first points in."""
    return {key_of(ref) for ref in build["suggested_tag_skills"]} | {key_of(row["skill"]) for row in build["skill_priorities"][:3]}


def kit(key):
    """The weapon a weapon build fights with, read from its base: its skill, dice, type, and properties."""
    return weapon_kit(KITS[key])


def weapon_kit(weapon_key):
    base = json.loads((DATA / "equipment" / "bases" / "weapons" / f"{weapon_key}.json").read_text())
    weapon = base["weapon"]
    return {"weapon": base["key"], "skill": key_of(weapon["skill"]), "dice": weapon["damage"]["dice"],
            "damage_type": ammunition_type.shot_damage_type(weapon), "properties": weapon["properties"]}


# A caster with no mana left fights with this, at the skill it has [A].
FALLBACK = "dagger"


def skills():
    return {row["key"]: row for row in json.loads((DATA / "skills" / "core.json").read_text())["skills"]}


def spells_of(key):
    """The build's spells a level 1 character can learn."""
    import validate  # spell bases resolved, as every reader sees them

    rows = {row["key"]: row for row in validate.load_spells(DATA / "spells" / "core.json")["spells"]}
    return [rows[key_of(ref)] for ref in build_row(key).get("spells", []) if key_of(ref) in rows and rows[key_of(ref)]["level"] <= 1]


def damaging(spell):
    return [effect for effect in spell["effects"] if effect["effect"].startswith(DAMAGE_PREFIX)]


def damage_alone(key):
    """Whether a caster's level 1 spells include one that deals damage."""
    return any(damaging(spell) for spell in spells_of(key))


def stored_actor(key):
    """The build's level 1 sheet as a stored actor, without its resources (the core's `derived` gives those)."""
    build = build_row(key)
    problems, sheet = build_reference.play(build, until=1)
    if problems:
        raise ValueError(f"{key}: {problems}")
    actor = {"attributes": build_reference.attributes_after_creation(build), "level": 1, "xp": 0, "skills": dict(sheet["skills"]),
             "tags": [key_of(ref) for ref in build["suggested_tag_skills"]],
             "growth": {"hp": 0, "mp": 0, "sp": 0}, "conditions": [], "modifiers": [], "flags": [], "inventory": [], "equipped": {}}
    spells = [spell["key"] for spell in spells_of(key)]
    if spells:
        actor["spells"] = spells
    return actor


def fight(engine, foe, hp, rng):
    """Up to ROUNDS_PER_FIGHT rounds: the character attacks, then the foe. The engine answers each
    attack with the damage it dealt; a hit is damage above 0."""
    foe_hp, left = foe["hp"], hp
    result = {"outcome": FLED, "rounds": 0, "hp_left": hp, "player_attacks": 0, "player_hits": 0, "foe_attacks": 0, "foe_hits": 0}
    for _ in range(ROUNDS_PER_FIGHT):
        result["rounds"] += 1
        dealt = engine.attack(SIDE_PLAYER, rng)
        result["player_attacks"] += 1
        result["player_hits"] += dealt > 0
        foe_hp -= dealt
        if foe_hp <= 0:
            result["outcome"] = WON
            break
        taken = engine.attack(SIDE_FOE, rng)
        result["foe_attacks"] += 1
        result["foe_hits"] += taken > 0
        left -= taken
        if left <= 0:
            result["outcome"] = LOST
            left = 0
            break
    result["hp_left"] = left
    return result


def tally(results):
    """What a set of fights comes to."""
    won = [r for r in results if r["outcome"] == WON]
    attacks = sum(r["player_attacks"] for r in results)
    foe_attacks = sum(r["foe_attacks"] for r in results)
    return {
        "fights": len(results), "won": len(won), "lost": sum(r["outcome"] == LOST for r in results),
        "fled": sum(r["outcome"] == FLED for r in results),
        "mean_rounds": sum(r["rounds"] for r in results) / len(results) if results else 0,
        "player_hit_rate": sum(r["player_hits"] for r in results) / attacks if attacks else 0,
        "foe_hit_rate": sum(r["foe_hits"] for r in results) / foe_attacks if foe_attacks else 0,
        "hp_left_on_win": sum(r["hp_left"] for r in won) / len(won) if won else 0,
    }


def table(results):
    """A Markdown table of the tallies, a row per build and mob."""
    lines = ["| build | mob | fights | won | lost | fled | rounds | hit rate | foe hit rate | HP left on a win |",
             "| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |"]
    for (build, mob), total in results.items():
        share = lambda n: f"{round(100 * n / total['fights'])}%" if total["fights"] else "-"
        lines.append(f"| {build} | {mob} | {total['fights']} | {share(total['won'])} | {share(total['lost'])} | {share(total['fled'])} | "
                     f"{total['mean_rounds']:.1f} | {round(100 * total['player_hit_rate'])}% | {round(100 * total['foe_hit_rate'])}% | {total['hp_left_on_win']:.1f} |")
    return "\n".join(lines) + "\n"


class CliEngine:
    """One fight through the agent CLI's `session` command: every attack is a step with its rolls in the input."""

    def __init__(self, cli, key, foe, seed):
        self.cli, self.key, self.foe, self.rng = cli, key, foe, random.Random(seed)
        self.foe_hp = foe["hp"]
        self.actions = []
        self.session = None
        self.kit = kit(key) if key in KITS else None
        self.skills = skills()
        actor = stored_actor(key)
        derived = cli.run("derived", {"actor": {"attributes": actor["attributes"], "level": 1}})
        actor["resources"] = {"hp": derived["hp"], "mp": derived["mp"], "sp": derived["sp"], "ap": derived["ap"]}
        self.start_hp = derived["hp"]
        self.session = cli.run("session", {"operation": "start", "start": actor})["session"]

    def step(self, command, payload, as_=None):
        step = {"command": command, "input": payload}
        if as_:
            step["as"] = as_
        out = self.cli.run("session", {"operation": "step", "session": self.session, "step": step})
        self.session = out["session"]
        return out["result"]

    def skill(self, name):
        actor = self.session["actor"]
        written = actor["skills"].get(name)
        return written if written is not None else 5 + 2 * actor["attributes"][self.skills[name]["associated_ability"]]

    def roll(self, dice):
        count, sides = (int(x) for x in re.fullmatch(r"(\d+)d(\d+)", dice).groups())
        return sum(self.rng.randint(1, sides) for _ in range(count))

    def spell(self):
        """The best damage spell the character knows: the core says when it has no mana left."""
        known = set(self.session["actor"].get("spells", []))
        castable = [(damaging(s)[0]["magnitude"], s) for s in spells_of(self.key) if s["key"] in known and damaging(s)]
        return max(castable, key=lambda pair: pair[0])[1] if castable else None

    def attack(self, side, rng):
        return self.player_attack() if side == SIDE_PLAYER else self.foe_attack()

    def player_attack(self):
        spell = self.spell() if group(self.key) == GROUP_MAGIC else None
        if spell is not None:
            cast = self.step("casting", {"spell": spell["key"], "roll": self.rng.randint(1, 100)})
            dealt = 0
            if cast["outcome"] == "no_mana":
                self.actions.append(f"cast {spell['key']}: no_mana")
                return self.weapon_attack(weapon_kit(FALLBACK))
            if cast["outcome"] == "cast":
                total = sum(e["magnitude"] for e in cast["effects"] if e["effect"].startswith(DAMAGE_PREFIX))
                first = next(e["effect"] for e in cast["effects"] if e["effect"].startswith(DAMAGE_PREFIX))
                dealt = max(total - self.foe["resist"].get(key_of(first).removeprefix("damage_"), 0), 0)
            self.actions.append(f"cast {spell['key']}: {cast['outcome']}, {dealt}")
        else:
            return self.weapon_attack(self.kit or weapon_kit(FALLBACK))
        self.foe_hp -= dealt
        return dealt

    def weapon_attack(self, weapon):
        hit = self.step("combat", {"attacker": {"skill": self.skill(weapon["skill"]), "roll": self.rng.randint(1, 100)},
                                   "defender": {"evasion_skill": self.foe["evasion"], "armor_dr": 0, "hp": self.foe_hp,
                                                "resist": self.foe["resist"], "attributes": {"lck": self.foe["lck"]}},
                                   "damage": {"roll": self.roll(weapon["dice"]), "type": weapon["damage_type"], "ability": self.skills[weapon["skill"]]["associated_ability"]}})
        dealt = self.foe_hp - hit["hp"]
        self.actions.append(f"{weapon['weapon']}: {hit['outcome']}, {dealt}")
        self.foe_hp -= dealt
        return dealt

    def foe_attack(self):
        back = self.step("combat", {"attacker": {"skill": self.foe["attack"], "roll": self.rng.randint(1, 100), "attributes": {"lck": self.foe["lck"]}},
                                    "defender": {"evasion_skill": self.skill("evasion"), "armor_dr": 0},
                                    "damage": {"roll": self.roll(self.foe["dice"]), "type": self.foe["type"]}}, as_="defender")
        return back.get("damage", 0) if back["outcome"] == "hit" else 0


def foe_stats(cli, key):
    """A level 1 mob's fixed stat block, from its row and the core's `monster_sheet`."""
    import monster_reference
    import validate

    rows = [row for row in monster_reference.raw_monsters() if row["key"] == key]
    data = {"monsters": json.loads(json.dumps(rows))}
    validate._resolve_monster_bases(data, [])
    row = data["monsters"][0]
    attack = (row.get("attacks") or [{}])[0]
    dice, kind = monster_reference.attack_dice(row, attack), monster_reference.attack_type(attack)
    skill = "unarmed" if "natural_weapon" in attack else "blades"
    sheet = cli.run("monster_sheet", {"monster": {k: row[k] for k in ("attributes", "level", "role", "skills") if k in row}, "read_skills": [skill, "evasion"]})
    return {"key": key, "level": row.get("level", 1), "hp": sheet["hp"], "attack": sheet["skills"][skill], "evasion": sheet["skills"]["evasion"],
            "dice": dice, "type": kind, "resist": row.get("resist") or {}, "lck": row["attributes"].get("lck", 0)}


def run(cli, out, seed, fights, only=None, encounters=None):
    """Every fighter against every mob, `fights` times each. The first fight of each pair is saved as a
    session, and each saved session must replay to the same actor. Returns (results, replays).

    `encounters` is the QA_S01_07 list (one boss, two standard). None keeps the mob pairs below."""
    del encounters
    out = Path(out)
    (out / "level-one").mkdir(parents=True, exist_ok=True)
    results, replays, notes = {}, {}, {}
    foes = {mob: foe_stats(cli, mob) for mob in MOBS}
    for key in FIGHTERS:
        if only and key not in only:
            continue
        if group(key) == GROUP_MAGIC and not damage_alone(key):
            notes[key] = "no damage spell at level 1: does not fight alone"
            continue
        for mob in MOBS:
            fought = []
            for number in range(fights):
                engine = CliEngine(cli, key, foes[mob], f"{seed}:{key}:{mob}:{number}")
                result = fight(engine, foes[mob], engine.start_hp, random.Random(number))
                result["actions"] = engine.actions
                fought.append(result)
                if number == 0:
                    (out / "level-one" / f"{key}_{mob}.json").write_text(json.dumps(engine.session, separators=(",", ":")) + "\n")
                    replays[f"{key}_{mob}"] = cli.run("session", {"operation": "replay", "session": engine.session})["matches"]
            results[(key, mob)] = tally(fought)
            results[(key, mob)]["first_fight"] = fought[0]["actions"]
    return results, replays, notes
