"""A campaign as a module (GD_S29_02, docs/modules/campaigns.md)."""

import copy
import json
import sys
import tempfile
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import validate  # noqa: E402

ROOT = _SCRIPTS.parent
SCHEMA = ROOT / "schemas" / "campaign.schema.json"
MODULE = ROOT / "modules" / "example-campaign"
DATA = MODULE / "data" / "campaign.json"
LOOT_TABLES = {"bandit_purse"}


class Field(StrEnum):
    CAMPAIGNS = "campaigns"
    KEY = "key"
    ACTS = "acts"
    CHAPTERS = "chapters"
    EXITS = "exits"
    TO = "to"
    IF = "if"
    FLAG = "flag"
    LOOT = "loot"
    ENCOUNTERS = "encounters"
    FOES = "foes"
    MONSTER = "monster"
    READ_ALOUD = "read_aloud"
    ID = "id"
    DATA = "data"


def chapter(key, *targets, **extra):
    return {"key": key, "label": key.title(), "summary": f"What happens in {key}.", "exits": [{"to": to} for to in targets], **extra}


def campaign(*acts, key="tale"):
    return {"key": key, "label": key.title(), "description": "A test campaign.", "acts": [{"key": f"act_{i}", "label": f"Act {i}", "chapters": list(chapters)} for i, chapters in enumerate(acts, 1)]}


def schema_errors(document):
    schema = json.loads(SCHEMA.read_text())
    return list(validate.schema_validator(schema, SCHEMA.resolve().as_uri(), validate.load_store()).iter_errors(document))


class TestTheSchema(unittest.TestCase):
    def test_a_small_campaign_is_valid(self):
        document = {Field.CAMPAIGNS: [campaign([chapter("start", "end"), chapter("end")])]}
        self.assertEqual(schema_errors(document), [])

    def test_a_chapter_without_a_summary_an_exit_without_a_target_and_an_unknown_cue_are_refused(self):
        good = {Field.CAMPAIGNS: [campaign([chapter("start", "end"), chapter("end")])]}
        for name, change in {
            "no summary": lambda d: d[Field.CAMPAIGNS][0][Field.ACTS][0][Field.CHAPTERS][0].pop("summary"),
            "an exit with no target": lambda d: d[Field.CAMPAIGNS][0][Field.ACTS][0][Field.CHAPTERS][0][Field.EXITS][0].pop(Field.TO),
            "an unknown cue kind": lambda d: d[Field.CAMPAIGNS][0][Field.ACTS][0][Field.CHAPTERS][0].update(cues=[{"kind": "rumor", "text": "x"}]),
            "a monster that is a bare key": lambda d: d[Field.CAMPAIGNS][0][Field.ACTS][0][Field.CHAPTERS][0].update(encounters=[{"key": "a", "label": "A", "foes": [{"monster": "bandit"}]}]),
            "a handout outside assets": lambda d: d[Field.CAMPAIGNS][0][Field.ACTS][0][Field.CHAPTERS][0].update(handouts=["../x.png"]),
        }.items():
            with self.subTest(name):
                document = copy.deepcopy(good)
                change(document)
                self.assertNotEqual(schema_errors(document), [])


class TestWhatTheValidatorRefuses(unittest.TestCase):
    def test_a_sound_campaign_has_no_problems_and_a_cycle_is_allowed(self):
        rows = [campaign([chapter("start", "middle"), chapter("middle", "start", "end")], [chapter("end")])]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), [])

    def test_an_exit_to_a_chapter_that_is_not_there_is_refused(self):
        rows = [campaign([chapter("start", "nowhere")])]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), ["campaign tale: chapter start exit to nowhere: no such chapter"])

    def test_a_chapter_nothing_leads_to_is_refused(self):
        rows = [campaign([chapter("start", "end"), chapter("end"), chapter("island")])]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), ["campaign tale: chapter island is not reachable from start"])

    def test_a_chapter_reached_only_through_a_branch_is_reachable(self):
        rows = [campaign([chapter("start", "left", "right"), chapter("left", "end"), chapter("right", "end")], [chapter("end")])]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), [])

    def test_a_loot_table_that_is_not_defined_is_refused(self):
        rows = [campaign([chapter("start", loot=["bandit_purse", "dragon_hoard"])])]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), ["campaign tale: chapter start: loot table dragon_hoard is not defined"])

    def test_a_chapter_key_used_twice_is_refused(self):
        rows = [campaign([chapter("start", "end"), chapter("end")], [chapter("end")])]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), ["campaign tale: chapter end is defined twice"])

    def test_each_campaign_is_checked_on_its_own(self):
        rows = [campaign([chapter("start", "x")], key="first"), campaign([chapter("start")], key="second")]
        self.assertEqual(validate.campaign_problems(rows, LOOT_TABLES), ["campaign first: chapter start exit to x: no such chapter"])


class TestTheExampleModule(unittest.TestCase):
    def rows(self):
        return json.loads(DATA.read_text())[Field.CAMPAIGNS]

    def chapters(self):
        return [c for row in self.rows() for act in row[Field.ACTS] for c in act[Field.CHAPTERS]]

    def test_the_module_is_declared_and_its_data_is_listed(self):
        manifest = json.loads((MODULE / "manifest.json").read_text())
        self.assertEqual(manifest[Field.ID], "example_campaign")
        self.assertIn("data/campaign.json", manifest[Field.DATA])
        self.assertIn("campaigns", manifest["extends"]["collections"])
        self.assertIn(DATA.resolve(), [path for path, _ in validate.collect_module_data_files()])

    def test_the_data_is_valid_and_has_three_to_five_chapters_and_one_branch(self):
        self.assertEqual(schema_errors(json.loads(DATA.read_text())), [])
        chapters = self.chapters()
        self.assertTrue(3 <= len(chapters) <= 5, len(chapters))
        self.assertEqual(len([c for c in chapters if len(c.get(Field.EXITS, [])) >= 2]), 1)
        self.assertTrue(any(Field.IF in e for c in chapters for e in c.get(Field.EXITS, [])), "a branch tests a flag")
        self.assertTrue(all(c.get(Field.READ_ALOUD) for c in chapters), "every chapter has read-aloud text")
        self.assertTrue(any(c.get(Field.ENCOUNTERS) for c in chapters))

    def test_the_example_has_no_problems_and_every_reference_resolves(self):
        tables = {t["key"] for t in json.loads((ROOT / "data" / "loot" / "core.json").read_text())["tables"]}
        self.assertEqual(validate.campaign_problems(self.rows(), tables), [])
        self.assertEqual(validate.check_campaigns(), [])
        data_files = list(validate.collect_data_files())
        modules = list(validate.collect_module_data_files())
        self.assertEqual(validate.check_all_references(data_files, modules), [])

    def test_a_monster_that_does_not_exist_is_refused_by_the_reference_walk(self):
        document = json.loads(DATA.read_text())
        found = [c for c in (c for row in document[Field.CAMPAIGNS] for act in row[Field.ACTS] for c in act[Field.CHAPTERS]) if c.get(Field.ENCOUNTERS)]
        self.assertTrue(found, "the example has an encounter")
        found[0][Field.ENCOUNTERS][0][Field.FOES][0][Field.MONSTER] = "core:monster/no_such_monster"
        with tempfile.TemporaryDirectory() as tmp:
            copy_path = Path(tmp) / "campaign.json"
            copy_path.write_text(json.dumps(document))
            errors = validate.check_all_references(list(validate.collect_data_files()), [(copy_path, MODULE)], rel_base=ROOT.parent)
        self.assertTrue(any("core:monster/no_such_monster" in e for e in errors), errors)


if __name__ == "__main__":
    unittest.main()
