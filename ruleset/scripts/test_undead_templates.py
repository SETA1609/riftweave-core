"""The undead templates (GD_S20_06): a lich and a vampire, the first `nature` templates of the undeath
family, checked row by row, on the sheet at levels 5, 10, and 20, and against the balance band."""

import json
import subprocess
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import balance_report  # noqa: E402
import kernel_reference  # noqa: E402

DATA = _SCRIPTS.parent / "data"
INNATE = "core:origin/innate"
LEVELS = (5, 10, 20)
MAX_RATIO = 2.0


def _rows(rel, collection):
    return {row["key"]: row for row in json.loads((DATA / rel).read_text())[collection]}


TEMPLATES = _rows("character_templates/core.json", "character_templates")
FEATURES = _rows("features/core.json", "features")
CONDITIONS = _rows("conditions/core.json", "conditions")
TARGETS = _rows("modifier_targets/core.json", "modifier_targets")


def _by_target(template):
    return {(m["target"], m["operation"]): m["value"] for m in template["modifiers"]}


class TestUndeadRows(unittest.TestCase):
    def test_both_are_nature_templates_of_the_undeath_family_that_count_as_undead(self):
        for key in ("lich", "vampire"):
            with self.subTest(key=key):
                row = TEMPLATES[key]
                self.assertEqual((row["slot"], row["family"]), ("nature", "undeath"))
                self.assertEqual(row["creature_type"], "core:creature_type/undead")
                self.assertTrue(row["label"] and row["description"])

    def test_the_lich_trades_charisma_for_mind_and_mana_and_takes_a_radiant_weakness(self):
        row = TEMPLATES["lich"]
        self.assertEqual(row["attributes"], {"int": 3, "wil": 2, "cha": -2})
        self.assertEqual(row["skills"], {"core:skill/black_magic": 10})
        self.assertEqual(_by_target(row), {("mp", "add"): 20, ("cold_resistance", "add"): 50,
                                           ("necrotic_resistance", "add"): 50, ("radiant_vulnerability", "add"): 25})
        self.assertEqual([perk["perk"] for perk in row["perks"]], ["core:feature/phylactery"])

    def test_the_vampire_is_a_strong_fast_charming_predator_with_a_bite_and_a_sunlight_weakness(self):
        row = TEMPLATES["vampire"]
        self.assertEqual(row["attributes"], {"str": 2, "agi": 2, "cha": 2})
        self.assertEqual(_by_target(row), {("hp", "add"): 20, ("sp", "add"): 15, ("sunlight_sensitive", "grant"): 1,
                                           ("radiant_vulnerability", "add"): 25})
        self.assertEqual([perk["perk"] for perk in row["perks"]],
                         ["core:feature/vampiric_bite", "core:feature/fed_regeneration", "core:feature/night_sight"])

    def test_every_modifier_is_innate_and_names_its_template_as_the_source(self):
        for key in ("lich", "vampire"):
            for modifier in TEMPLATES[key]["modifiers"]:
                with self.subTest(key=key, target=modifier["target"]):
                    self.assertEqual(modifier["origin"], INNATE)
                    self.assertEqual(modifier["source"], f"template:{key}")

    def test_the_granted_perks_exist_and_none_of_them_changes_a_pool(self):
        pools = {"hp", "mp", "sp", "ap", "carry"}
        for key in ("lich", "vampire"):
            for perk in TEMPLATES[key]["perks"]:
                with self.subTest(perk=perk["perk"]):
                    feature = FEATURES[perk["perk"].split("/")[1]]
                    self.assertEqual(perk["rank"], 1)
                    self.assertTrue(feature["label"] and feature["description"])
                    self.assertFalse(pools & {m["target"] for m in feature.get("modifiers", [])})

    def test_the_bite_drains_and_the_regeneration_and_the_night_sight_are_named_as_such(self):
        self.assertIn("drain", FEATURES["vampiric_bite"]["description"].lower())
        self.assertIn("fed", FEATURES["fed_regeneration"]["description"].lower())
        targets = {m["target"] for m in FEATURES["night_sight"]["modifiers"]}
        self.assertIn("darkvision", targets)
        self.assertIn("return", FEATURES["phylactery"]["description"].lower())

    def test_sunlight_weakness_is_a_condition_that_costs_something(self):
        condition = CONDITIONS["sunlight_weakness"]
        self.assertIn("sunlight", condition["description"].lower())
        self.assertTrue(any(m["value"] < 0 for m in condition["modifiers"] if m["operation"] == "add"))

    def test_the_new_modifier_targets_are_defined_as_numbers(self):
        for target in ("cold_resistance", "necrotic_resistance", "radiant_vulnerability"):
            with self.subTest(target=target):
                self.assertEqual(TARGETS[target]["kind"], "number")

    def test_the_whole_ruleset_validates_with_them(self):
        done = subprocess.run([sys.executable, str(_SCRIPTS / "validate.py")], capture_output=True, text=True)
        self.assertEqual(done.returncode, 0, done.stdout[-800:] + done.stderr[-400:])


def _sheet(level, templates):
    actor = {"attributes": {ability: 5 for ability in ("str", "per", "end", "int", "wil", "agi", "cha", "lck")}, "level": level}
    held = [{"template": f"core:template/{key}", "how": "granted"} for key in templates]
    return kernel_reference.run_derived({"actor": actor, "templates": held})


class TestUndeadOnTheSheet(unittest.TestCase):
    def test_a_lich_gains_mana_only_and_a_vampire_gains_hit_points_and_stamina_at_every_level(self):
        for level in LEVELS:
            plain, lich, vampire = _sheet(level, []), _sheet(level, ["lich"]), _sheet(level, ["vampire"])
            with self.subTest(level=level):
                self.assertEqual(lich["mp"] - plain["mp"], 8 * 3 + 20)
                self.assertEqual((lich["hp"], lich["sp"]), (plain["hp"], plain["sp"]))
                self.assertEqual((vampire["hp"] - plain["hp"], vampire["sp"] - plain["sp"]), (20, 15))
                self.assertEqual(vampire["mp"], plain["mp"])
                self.assertEqual(vampire["carry"] - plain["carry"], 20)


class TestUndeadBalance(unittest.TestCase):
    def setUp(self):
        self.bands = json.loads((DATA / "balance/core.json").read_text())

    def test_the_band_names_the_levels_and_the_ratio_and_the_check_is_a_gate(self):
        band = self.bands["template_power"]
        self.assertEqual((band["levels"], band["max_ratio"]), (list(LEVELS), MAX_RATIO))
        check = next(c for c in self.bands["checks"] if c["key"] == "template_power")
        self.assertEqual(check["mode"], "gate")

    def test_no_shipped_template_doubles_a_pool_at_levels_5_10_and_20(self):
        templates = list(TEMPLATES.values())
        self.assertEqual(balance_report.template_power_findings(self.bands, templates), [])
        findings = [f for f in balance_report.report(*balance_report.load_all()) if f["check"] == "template_power"]
        self.assertEqual(findings, [])

    def test_a_template_that_doubles_hit_points_is_a_finding_at_every_level_it_does(self):
        greedy = {"key": "greedy", "attributes": {}, "skills": {}, "perks": [],
                  "modifiers": [{"target": "hp", "operation": "add", "value": 1000, "source": "template:greedy", "origin": INNATE}]}
        found = balance_report.template_power_findings(self.bands, [greedy])
        self.assertEqual(sorted({f["subject"] for f in found}), ["greedy"])
        self.assertEqual(len(found), len(LEVELS))
        self.assertTrue(all(f["check"] == "template_power" and f["value"] >= MAX_RATIO for f in found))

    def test_the_gate_passes_on_the_shipped_data(self):
        self.assertEqual(balance_report.main(["--gate"]), 0)


if __name__ == "__main__":
    unittest.main()
