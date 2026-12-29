"""The format check covers every JSON file under ruleset/ (OPS_S00_02)."""
import json
import unittest

import format_json

RULESET = format_json.ROOT / "ruleset"
FIXTURES = RULESET / "tests" / "fixtures"
# Fixtures that hold a program's own output, byte for byte: the Go and Python tests own their layout.
OWN_LAYOUT = (FIXTURES / "author", FIXTURES / "files", FIXTURES / "settings")


def _formattable():
    return sorted(path for path in RULESET.rglob("*.json") if path.parent not in OWN_LAYOUT)


def _values(text):
    """A document's values with key order and number spelling kept."""
    return json.loads(text, object_pairs_hook=list, parse_int=str, parse_float=str)


class RulesetFormatTest(unittest.TestCase):
    def test_check_covers_every_json_file_but_the_program_output(self):
        covered = set(format_json._listed_files())
        self.assertEqual(set(_formattable()), covered)

    def test_every_covered_file_is_formatted_and_keeps_its_values(self):
        for path in _formattable():
            with self.subTest(file=str(path.relative_to(format_json.ROOT))):
                text = path.read_text(encoding="utf-8")
                formatted = format_json.format_text(text)
                self.assertEqual(_values(text), _values(formatted))
                self.assertTrue(text == formatted, "not in the one format")


if __name__ == "__main__":
    unittest.main()
