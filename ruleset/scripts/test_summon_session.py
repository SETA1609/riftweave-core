"""The summon record in the session (DE_S06_07, docs/core/casting.md#the-summon-record).

`ruleset/tests/fixtures/summon_session.json` holds a session with two summons and a minion, and
the records that must be refused. The Go side runs the same file (backend/core/session_summons_test.go).
"""

import copy
import functools
import json
import sys
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

from test_contract import CONTRACT_DIR, load_store, validator  # noqa: E402
from validate import summon_record_errors  # noqa: E402

FIXTURE = _SCRIPTS.parent / "tests" / "fixtures" / "summon_session.json"


class Field(StrEnum):
    SUMMONS = "summons"
    OWNER = "owner"
    KIND = "kind"
    SESSION = "session"
    REFUSED = "refused"
    NAME = "name"
    ERROR = "error"


class Kind(StrEnum):
    SUMMON = "summon"
    MINION = "minion"


def fixture():
    return json.loads(FIXTURE.read_text())


@functools.cache
def session_validator():
    path = CONTRACT_DIR / "session.json"  # its input schema refers to the session definition
    return validator(json.loads(path.read_text())["input_schema"], path, load_store())


def call(session):
    """The session command's input that carries a session, which the contract validates."""
    return {"operation": "log", "session": session}


class TestTheSessionHoldsSummons(unittest.TestCase):
    def test_the_session_with_two_summons_and_a_minion_validates_against_the_contract(self):
        session = fixture()[Field.SESSION]
        kinds = [record[Field.KIND] for record in session[Field.SUMMONS]]
        self.assertEqual(sorted(kinds), [Kind.MINION, Kind.SUMMON, Kind.SUMMON])
        self.assertEqual(list(session_validator().iter_errors(call(session))), [])

    def test_a_record_without_an_owner_or_with_an_unknown_kind_is_refused_by_the_schema(self):
        validator = session_validator()
        session = fixture()[Field.SESSION]
        without_owner = copy.deepcopy(session)
        del without_owner[Field.SUMMONS][0][Field.OWNER]
        self.assertFalse(validator.is_valid(call(without_owner)))
        wrong_kind = copy.deepcopy(session)
        wrong_kind[Field.SUMMONS][0][Field.KIND] = "pet"
        self.assertFalse(validator.is_valid(call(wrong_kind)))

    def test_an_arena_fighter_may_name_its_owner_and_kind(self):
        schema = json.loads((CONTRACT_DIR / "common.json").read_text())["definitions"]["arena_combatant"]["properties"]
        self.assertIn(Field.OWNER, schema)
        self.assertIn(Field.KIND, schema)

    def test_the_stored_actor_is_unchanged_so_a_session_still_holds_one_actor(self):
        session = fixture()[Field.SESSION]
        self.assertNotIn(Field.SUMMONS, session["actor"])


class TestTheRecordsAreChecked(unittest.TestCase):
    def test_the_session_in_the_fixture_has_no_errors(self):
        self.assertEqual(summon_record_errors(fixture()[Field.SESSION]), [])

    def test_each_refused_case_fails_with_its_words(self):
        for case in fixture()[Field.REFUSED]:
            with self.subTest(case=case[Field.NAME]):
                session = copy.deepcopy(fixture()[Field.SESSION])
                session[Field.SUMMONS] = case[Field.SUMMONS]
                self.assertEqual(summon_record_errors(session), [case[Field.ERROR]])

    def test_a_group_given_by_the_caller_replaces_the_data(self):
        session = fixture()[Field.SESSION]
        errors = summon_record_errors(session, groups={"core:summon/elemental": ["core:monster/fire_elemental"]})
        self.assertEqual(len(errors), 2)  # the familiar and the undead are not defined in these groups
        self.assertIn('group "core:summon/familiar" is not defined', errors[0])


if __name__ == "__main__":
    unittest.main()
