"""The trained skill (GD_S01_10, docs/modules/backgrounds.md#the-trained-skill): a background
trains one fighting skill at +20, and a monster's main attack skill gets the same."""

import copy
import json
import sys
import tempfile
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import creation_reference  # noqa: E402
import kernel_reference  # noqa: E402
import monster_reference  # noqa: E402
import validate  # noqa: E402

DATA = _SCRIPTS.parent / "data"
BONUS = 20

DRAFT = {"name": "Brunna", "sex": "female", "race": "core:race/hill_dwarf",
         "points": {"str": 2, "per": 1, "end": 2, "int": 3, "wil": 0, "agi": 3, "cha": -3, "lck": 2},
         "background": "core:background/scout", "creation_perks": ["core:feature/small_frame"],
         "tag_skills": ["core:skill/survival", "core:skill/stealth", "core:skill/bows"]}


def _load(rel):
    return json.loads((DATA / rel).read_text())


def check(draft):
    return creation_reference.run_check({"operation": "check", "draft": draft})


def sheet(monster, read):
    return kernel_reference.run_monster_sheet({"monster": monster, "read_skills": read})


class TestData(unittest.TestCase):
    def test_the_bonus_is_twenty(self):
        self.assertEqual(_load("progression/core.json")["progression"]["trained_skill_bonus"], BONUS)

    def test_the_core_data_has_no_trained_skill_problem(self):
        self.assertEqual(validate.check_trained_skills(validate.collect_data_files()), [])


class TestValidate(unittest.TestCase):
    """check_trained_skills on a copy of the core files with one change."""

    def run_on(self, change):
        files = {"skills/core.json": _load("skills/core.json"), "skill_groups/core.json": _load("skill_groups/core.json"),
                 "backgrounds/core.json": _load("backgrounds/core.json"), "builds/core.json": _load("builds/core.json")}
        change(files)
        with tempfile.TemporaryDirectory() as tmp:
            paths = []
            for rel, data in files.items():
                path = Path(tmp) / rel
                path.parent.mkdir(parents=True)
                path.write_text(json.dumps(data))
                paths.append(path)
            return validate.check_trained_skills(paths)

    @staticmethod
    def background(files, key):
        return next(b for b in files["backgrounds/core.json"]["backgrounds"] if b["key"] == key)

    def test_a_skill_that_is_not_combat_or_magic(self):
        def change(files):
            self.background(files, "scout")["trained_skills"][0] = "core:skill/stealth"
        errors = self.run_on(change)
        self.assertTrue(any("scout" in e and "stealth" in e for e in errors), errors)

    def test_a_weapon_skill_no_background_trains(self):
        def change(files):
            for b in files["backgrounds/core.json"]["backgrounds"]:
                b["trained_skills"] = [s for s in b["trained_skills"] if s != "core:skill/guns"] or b["trained_skills"]
        errors = self.run_on(change)
        self.assertTrue(any("guns" in e for e in errors), errors)

    def test_a_color_no_background_trains(self):
        def change(files):
            self.background(files, "hedge_witch")["trained_skills"].remove("core:skill/black_magic")
        errors = self.run_on(change)
        self.assertTrue(any("black_magic" in e for e in errors), errors)

    def test_a_build_whose_trained_skill_its_background_does_not_train(self):
        def change(files):
            files["builds/core.json"]["builds"][0]["trained_skill"] = "core:skill/guns"
        errors = self.run_on(change)
        key = _load("builds/core.json")["builds"][0]["key"]
        self.assertTrue(any(key in e and "guns" in e for e in errors), errors)


class TestCreation(unittest.TestCase):
    def test_the_trained_skill_starts_twenty_higher(self):
        plain = check(DRAFT)
        trained = check(dict(DRAFT, trained_skill="core:skill/bows"))
        self.assertTrue(trained["complete"], trained["problems"])
        self.assertEqual(trained["skills"]["bows"], plain["skills"]["bows"] + BONUS)
        others = {k: v for k, v in trained["skills"].items() if k != "bows"}
        self.assertEqual(others, {k: v for k, v in plain["skills"].items() if k != "bows"})

    def test_a_skill_the_background_does_not_train_is_a_problem(self):
        result = check(dict(DRAFT, trained_skill="core:skill/guns"))
        self.assertFalse(result["complete"])
        self.assertTrue(any(p["step"] == "background" and "core:skill/guns" in p["message"] for p in result["problems"]),
                        result["problems"])
        self.assertEqual(result["skills"]["guns"], check(DRAFT)["skills"]["guns"])

    def test_no_trained_skill_is_still_complete(self):
        # BE_S01_11 makes the choice required in the command; the reference keeps it optional.
        self.assertTrue(check(DRAFT)["complete"])


class TestMonster(unittest.TestCase):
    ROW = {"attributes": {"str": 5, "agi": 5}, "level": 1}

    def test_the_trained_skill_takes_the_bonus(self):
        plain = sheet(self.ROW, ["blades", "bows"])["skills"]
        trained = sheet(dict(self.ROW, trained_skill="core:skill/blades"), ["blades", "bows"])["skills"]
        self.assertEqual(trained["blades"], plain["blades"] + BONUS)
        self.assertEqual(trained["bows"], plain["bows"])

    def test_main_attack_skill_of_a_carried_weapon(self):
        row = {"attacks": [{"key": "cut", "weapon": "core:weapon/shortsword"}, {"key": "shot", "weapon": "core:weapon/longbow"}]}
        self.assertEqual(monster_reference.main_attack_skill(row), "blades")

    def test_main_attack_skill_of_a_natural_weapon(self):
        row = {"attacks": [{"key": "bite", "weapon": "core:natural_weapon/bite"}]}
        self.assertEqual(monster_reference.main_attack_skill(row), "unarmed")

    def test_main_attack_skill_of_a_row_with_no_attack_slams(self):
        self.assertEqual(monster_reference.main_attack_skill({"attributes": {"str": 4}}), "unarmed")

    def test_every_core_monster_has_a_main_attack_skill_or_none(self):
        skills = {s["key"] for s in _load("skills/core.json")["skills"]}
        rows = copy.deepcopy(monster_reference.raw_monsters())
        data = {"monsters": rows}
        validate._resolve_monster_bases(data, [])
        for row in data["monsters"]:
            key = monster_reference.main_attack_skill(row)
            self.assertTrue(key is None or key in skills, (row["key"], key))


if __name__ == "__main__":
    unittest.main()
