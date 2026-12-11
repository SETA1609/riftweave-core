#!/usr/bin/env python3
"""Python reference for the `creation` command (BE_S07_08, docs/backend/creation.md): the
creation rules an app draws its form from, a check of a draft step by step, and the stored
actor a complete draft becomes.

A draft holds any steps in any order: `name`, `sex`, `race`, `background`, `creation_perks`,
`points` (spent per attribute, negative when lowered under the start), `tag_skills`, and `perks`
(the starting perks). The numbers are progression's `creation` block and `tag_skills`
(GD_S07_07); race traits and creation perks that `add` to `tag_skills`, `creation_perks`, or
`starting_perks` raise those limits. The order of the steps is the flow (BE_S25_03): `rules`
returns it, and `check` says which steps are done and which is next.
"""

import json
from pathlib import Path

DATA_DIR = Path(__file__).resolve().parent.parent / "data"
ABILITIES = ("str", "per", "end", "int", "wil", "agi", "cha", "lck")
# The steps of the flow, in order (docs/backend/creation.md#the-flow); a check lists its problems in it.
STEP_NAME, STEP_SEX, STEP_RACE, STEP_BACKGROUND = "name", "sex", "race", "background"
STEP_CREATION_PERKS, STEP_ATTRIBUTES, STEP_TAG_SKILLS, STEP_PERKS, STEP_REVIEW = (
    "creation_perks", "attributes", "tag_skills", "perks", "review")
GROUP_WHO, GROUP_ORIGIN, GROUP_ABILITIES, GROUP_PERKS, GROUP_REVIEW = "who", "origin", "abilities", "perks", "review"
FIELD_POINTS = "points"
# The draft's trained skill, which the chosen background must train (docs/modules/backgrounds.md#the-trained-skill).
FIELD_TRAINED_SKILL = "trained_skill"
# Each step's group and the draft fields it sets.
FLOW = (
    (STEP_NAME, GROUP_WHO, (STEP_NAME,)),
    (STEP_SEX, GROUP_WHO, (STEP_SEX,)),
    (STEP_RACE, GROUP_ORIGIN, (STEP_RACE,)),
    (STEP_BACKGROUND, GROUP_ORIGIN, (STEP_BACKGROUND, FIELD_TRAINED_SKILL)),
    (STEP_CREATION_PERKS, GROUP_ABILITIES, (STEP_CREATION_PERKS,)),
    (STEP_ATTRIBUTES, GROUP_ABILITIES, (FIELD_POINTS,)),
    (STEP_TAG_SKILLS, GROUP_ABILITIES, (STEP_TAG_SKILLS,)),
    (STEP_PERKS, GROUP_PERKS, (STEP_PERKS,)),
    (STEP_REVIEW, GROUP_REVIEW, ()),
)
STEPS = tuple(step for step, _, _ in FLOW)
STATUS_TODO, STATUS_PROBLEMS, STATUS_DONE = "todo", "problems", "done"
# The modifier target that raises the starting perks (GD_S25_02).
TARGET_STARTING_PERKS = "starting_perks"
# The ref categories and lineage roles creation reads (core:<category>/<key>), and the feature types.
RACE, BACKGROUND, FEATURE, SKILL = "race", "background", "feature", "skill"
ROLE_TEMPLATE, ROLE_SUBRACE, TYPE_CREATION, TYPE_PERK = "template", "subrace", "creation", "perk"


def load_data(rel_path):
    return json.loads((DATA_DIR / rel_path).read_text())


def _rows(rel, collection):
    return {row["key"]: row for row in load_data(rel)[collection]}


def _key(ref, category):
    prefix = f"core:{category}/"
    return ref[len(prefix):] if isinstance(ref, str) and ref.startswith(prefix) else None


def playable_races(races):
    """Every race a player may pick, in data order: all but templates."""
    return [race for race in races.values() if race["lineage"]["role"] != ROLE_TEMPLATE]


def race_parts(race, races):
    """A race's ability modifiers summed with its parent's, and its traits, parent's first."""
    rows = [race]
    if race["lineage"]["role"] == ROLE_SUBRACE:
        rows.insert(0, races[race["lineage"]["parent_race"].rsplit("/", 1)[-1]])
    modifiers, traits = {}, []
    for row in rows:
        for ability, value in row.get("ability_modifiers", {}).items():
            modifiers[ability] = modifiers.get(ability, 0) + value
        traits += [trait["id"] for trait in row.get("traits", [])]
    return modifiers, traits


# The creation numbers `rules` returns, as the contract's result names them (backend/contract/creation.json).
RULES_CREATION_FIELDS = (
    "attribute_start", "attribute_min", "attribute_points", "attribute_max", "creation_perks_max", "starting_perks", "sexes")


def run_rules(vector):  # noqa: ARG001  (every runner takes the vector)
    progression = load_data("progression/core.json")["progression"]
    races = _rows("races/core.json", "races")
    features = _rows("features/core.json", "features")
    creation = dict({key: progression["creation"][key] for key in RULES_CREATION_FIELDS}, tag_skills=progression["tag_skills"])
    race_rows = []
    for race in playable_races(races):
        modifiers, traits = race_parts(race, races)
        race_rows.append({"race": f"core:race/{race['key']}", "label": race["label"], "ability_modifiers": modifiers, "traits": traits})
    return {
        "creation": creation,
        "flow": [{"step": step, "group": group, "fields": list(fields)} for step, group, fields in FLOW],
        "abilities": list(ABILITIES),
        "races": race_rows,
        "backgrounds": [
            {"background": f"core:background/{row['key']}", "label": row["label"], "skill_bonuses": row.get("skill_bonuses", []),
             "suggested_tag_skills": row.get("suggested_tag_skills", []), "trained_skills": row.get("trained_skills", [])}
            for row in load_data("backgrounds/core.json")["backgrounds"]
        ],
        "creation_perks": [
            {"perk": f"core:feature/{row['key']}", "label": row["label"], "description": row["description"]}
            for row in features.values() if row["type"] == TYPE_CREATION
        ],
        "skills": [
            {"skill": f"core:skill/{row['key']}", "label": row["label"], "ability": row["associated_ability"]}
            for row in load_data("skills/core.json")["skills"]
        ],
    }


def _chosen(refs, category, kind, check, problems, step):
    """The keys of a list of refs; each unknown, unfitting, or repeated ref is a problem."""
    keys = []
    for ref in refs:
        key = _key(ref, category)
        if key is None or not check(key):
            problems.append({"step": step, "message": f'{kind} "{ref}" is not defined'})
        elif key in keys:
            problems.append({"step": step, "message": f'{kind} "{ref}" is chosen twice'})
        else:
            keys.append(key)
    return keys


def run_check(vector):
    from kernel_reference import apply_modifiers, emit_perk, evaluate_formula, run_derived, take_perk  # imports this module

    draft = vector.get("draft", {})
    progression = load_data("progression/core.json")["progression"]
    rules = progression["creation"]
    races = _rows("races/core.json", "races")
    features = _rows("features/core.json", "features")
    backgrounds = _rows("backgrounds/core.json", "backgrounds")
    skills = load_data("skills/core.json")["skills"]
    problems = []

    if not str(draft.get(STEP_NAME, "")).strip():
        problems.append({"step": STEP_NAME, "message": "a name is needed"})

    sexes = [row["key"] for row in rules["sexes"]]
    if STEP_SEX not in draft:
        problems.append({"step": STEP_SEX, "message": "a sex is needed"})
    elif draft[STEP_SEX] not in sexes:
        problems.append({"step": STEP_SEX, "message": f'sex "{draft[STEP_SEX]}" is not one of {", ".join(sexes)}'})

    race_modifiers, traits = {}, []
    if STEP_RACE not in draft:
        problems.append({"step": STEP_RACE, "message": "a race is needed"})
    else:
        key = _key(draft[STEP_RACE], RACE)
        if key not in races:
            problems.append({"step": STEP_RACE, "message": f'race "{draft[STEP_RACE]}" is not defined'})
        elif races[key]["lineage"]["role"] == ROLE_TEMPLATE:
            problems.append({"step": STEP_RACE, "message": f'race "{draft[STEP_RACE]}" is a template and is never played'})
        else:
            race_modifiers, traits = race_parts(races[key], races)

    points = draft.get(FIELD_POINTS, {})
    for ability in points:
        if ability not in ABILITIES:
            problems.append({"step": STEP_ATTRIBUTES, "message": f'attribute "{ability}" is not one of the eight'})
    base = {ability: rules["attribute_start"] + points.get(ability, 0) for ability in ABILITIES}
    in_range = True
    for ability in ABILITIES:
        if base[ability] > rules["attribute_max"]:
            problems.append({"step": STEP_ATTRIBUTES, "message": f"{ability} is {base[ability]}, over the maximum of {rules['attribute_max']}"})
            in_range = False
        elif base[ability] < rules["attribute_min"]:
            problems.append({"step": STEP_ATTRIBUTES, "message": f"{ability} is {base[ability]}, under the minimum of {rules['attribute_min']}"})
            in_range = False
    spent = sum(points.get(ability, 0) for ability in ABILITIES)
    left = max(rules["attribute_points"] - spent, 0)
    if in_range and spent > rules["attribute_points"]:
        problems.append({"step": STEP_ATTRIBUTES, "message": f"{spent} points spent, more than the {rules['attribute_points']} to distribute"})
    elif in_range and left > 0:
        problems.append({"step": STEP_ATTRIBUTES, "message": f"{left} point{'s' if left != 1 else ''} left"})

    background = None
    if STEP_BACKGROUND not in draft:
        problems.append({"step": STEP_BACKGROUND, "message": "a background is needed"})
    else:
        background = _key(draft[STEP_BACKGROUND], BACKGROUND)
        if background not in backgrounds:
            problems.append({"step": STEP_BACKGROUND, "message": f'background "{draft[STEP_BACKGROUND]}" is not defined'})
            background = None

    perk_problems = []
    perks = _chosen(draft.get(STEP_CREATION_PERKS, []), FEATURE, FEATURE, lambda key: key in features, perk_problems, STEP_CREATION_PERKS)
    for key in list(perks):
        if features[key]["type"] != TYPE_CREATION:
            perk_problems.append({"step": STEP_CREATION_PERKS, "message": f'feature "core:feature/{key}" is not a creation perk'})
            perks.remove(key)

    # The modifiers the character starts with: its race traits and creation perks, at rank 1.
    held = [key.rsplit("/", 1)[-1] for key in traits] + perks
    modifiers = [m for key in held for m in emit_perk(features[key], 1)]
    trait_modifiers = [m for key in traits for m in emit_perk(features[key.rsplit("/", 1)[-1]], 1)]
    most_perks = apply_modifiers(rules["creation_perks_max"], [m for m in trait_modifiers if m["target"] == STEP_CREATION_PERKS])
    if len(perks) > most_perks:
        perk_problems.append({"step": STEP_CREATION_PERKS, "message": f"at most {most_perks} creation perks, {len(perks)} chosen"})
    problems += perk_problems

    known = {row["key"] for row in skills}
    tag_problems = []
    tags = _chosen(draft.get(STEP_TAG_SKILLS, []), SKILL, SKILL, lambda key: key in known, tag_problems, STEP_TAG_SKILLS)
    needed = apply_modifiers(progression["tag_skills"], [m for m in modifiers if m["target"] == STEP_TAG_SKILLS])
    if len(draft.get(STEP_TAG_SKILLS, [])) != needed:
        tag_problems.append({"step": STEP_TAG_SKILLS, "message": f"{needed} tag skills are needed, {len(draft.get(STEP_TAG_SKILLS, []))} chosen"})
    problems += tag_problems

    stored = {ability: base[ability] + race_modifiers.get(ability, 0) for ability in ABILITIES}
    attributes = {ability: apply_modifiers(stored[ability], [m for m in modifiers if m["target"] == ability]) for ability in ABILITIES}
    if in_range:  # race and perks may pass the maximum, but not go under the minimum
        for ability in ABILITIES:
            if attributes[ability] < rules["attribute_min"]:
                problems.append({"step": STEP_ATTRIBUTES, "message": f"{ability} is {attributes[ability]} after race and perks, under the minimum of {rules['attribute_min']}"})
    bonuses = {}
    if background is not None:
        for bonus in backgrounds[background].get("skill_bonuses", []):
            bonuses[bonus["skill"].rsplit("/", 1)[-1]] = bonus["bonus"]
    starting = {
        row["key"]: evaluate_formula(progression["skill_start"], {}, {"attribute": attributes[row["associated_ability"]]}) + bonuses.get(row["key"], 0)
        for row in skills
    }
    if FIELD_TRAINED_SKILL in draft:
        trained = draft[FIELD_TRAINED_SKILL]
        trained_key = trained.rsplit("/", 1)[-1] if isinstance(trained, str) else None
        listed = set()
        if background is not None:
            listed = {ref.rsplit("/", 1)[-1] for ref in backgrounds[background].get("trained_skills", [])}
        if trained_key in listed:
            starting[trained_key] += progression["trained_skill_bonus"]
        else:
            problems.append({"step": STEP_BACKGROUND, "message": f'trained skill "{trained}" is not trained by the chosen background'})

    # The starting perks: each a perk the sheet so far meets, as a level-up perk is taken.
    most_starting = apply_modifiers(rules["starting_perks"], [m for m in modifiers if m["target"] == TARGET_STARTING_PERKS])
    starting_perks = _chosen(draft.get(STEP_PERKS, []), FEATURE, FEATURE, lambda key: key in features, problems, STEP_PERKS)
    for key in list(starting_perks):
        if features[key]["type"] != TYPE_PERK:
            problems.append({"step": STEP_PERKS, "message": f'feature "core:feature/{key}" is not a perk'})
            starting_perks.remove(key)
    sheet = {"attributes": attributes, "level": progression["start_level"], "skills": starting}
    perks_held = {key: 1 for key in held}
    for key in list(starting_perks):
        taken = take_perk(sheet, perks_held, key)
        if taken["taken"]:
            perks_held[key] = 1
        else:
            problems.append({"step": STEP_PERKS, "message": f'perk "core:feature/{key}" is not met: {", ".join(_unmet(item) for item in taken["unmet"])}'})
            starting_perks.remove(key)
    if len(starting_perks) > most_starting:
        problems.append({"step": STEP_PERKS, "message": f"at most {most_starting} starting perks, {len(starting_perks)} chosen"})

    # The derived maxima count the starting perks too, as a session emits every held perk again (BE_S25_10).
    counted = modifiers + [m for key in starting_perks for m in emit_perk(features[key], 1)]
    derived = run_derived({"actor": {"attributes": stored, "level": progression["start_level"]}, "modifiers": counted})

    problems.sort(key=lambda problem: STEPS.index(problem["step"]))
    steps = _steps(draft, problems, nothing_to_choose={STEP_PERKS} if most_starting == 0 else set())
    return {
        "complete": not problems,
        "problems": problems,
        "steps": steps,
        "next": next((row["step"] for row in steps if row["status"] != STATUS_DONE), None),
        "points_left": left,
        "attributes": attributes,
        "skills": starting,
        "derived": derived,
        # What finish stores; not part of the check's result.
        "_stored": {"attributes": stored, "held": held + starting_perks, "tags": tags},
    }


def run_finish(vector):
    checked = run_check(vector)
    if not checked["complete"]:
        return {"error": "the draft is not complete: " + "; ".join(problem["message"] for problem in checked["problems"])}
    stored, derived = checked["_stored"], checked["derived"]
    actor = {
        "sex": vector["draft"][STEP_SEX],
        "attributes": stored["attributes"],
        "level": load_data("progression/core.json")["progression"]["start_level"],
        "xp": 0,
        "skills": checked["skills"],
        "tags": stored["tags"],
        "growth": {"hp": 0, "mp": 0, "sp": 0},
        "resources": {pool: derived[pool] for pool in ("hp", "mp", "sp", "ap")},
        "conditions": [],
        "modifiers": [],
        "flags": [],
        "perks": {key: 1 for key in stored["held"]},
        "spells": [],
        "known_effects": [],
        "inventory": [],
        "equipped": {},
    }
    return {"name": vector["draft"][STEP_NAME].strip(), "actor": actor}


def _steps(draft, problems, nothing_to_choose):
    """Each flow step's status (docs/backend/creation.md#the-flow): todo while the draft has none of its
    fields, problems when it has one and a problem, done otherwise; review is done once every step is."""
    rows = []
    for step, _, fields in FLOW:
        messages = [problem["message"] for problem in problems if problem["step"] == step]
        if step == STEP_REVIEW:
            status = STATUS_DONE if all(row["status"] == STATUS_DONE for row in rows) else STATUS_TODO
        elif not any(field in draft for field in fields) and step not in nothing_to_choose:
            status = STATUS_TODO
        else:
            status = STATUS_PROBLEMS if messages else STATUS_DONE
        rows.append({"step": step, "status": status, "messages": messages})
    return rows


# How each kind of unmet prerequisite reads in a message, by its `needs` (progression take_perk).
UNMET_TEXT = {
    "rank": lambda item: f"at most rank {item['max']}",
    "level": lambda item: f"level {item['min']} (has {item['has']})",
    "attribute": lambda item: f"{item['key']} {item['min']} (has {item['has']})",
    "skill": lambda item: f"{' or '.join(item['keys'])} {item['min']} (has {item['has']})",
    "perk": lambda item: f"perk {item['key']}" + (f" rank {item['min']} (has {item['has']})" if "min" in item else ""),
    "not_excluded": lambda item: f"excluded by {item['key']}",
}


def _unmet(item):
    return UNMET_TEXT[item["needs"]](item)


def _checked(vector):
    result = run_check(vector)
    result.pop("_stored")
    return result


# The operations by name: one dict lookup (a hash), not a chain of comparisons.
OPERATION_RULES, OPERATION_CHECK, OPERATION_FINISH = "rules", "check", "finish"
OPERATIONS = {OPERATION_RULES: run_rules, OPERATION_CHECK: _checked, OPERATION_FINISH: run_finish}


def run_creation(vector):
    operation = vector.get("operation")
    run = OPERATIONS.get(operation)
    if run is None:
        return {"error": f'creation operation "{operation}" is not defined'}
    return run(vector)
