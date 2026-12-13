"""Every core build, applied at levels 1, 5, and 10 to a human scout with athletics as the fourth
tag skill, reaches its level with no stop, in the Python reference (BE_S07_05); the Go twin is
backend/core/build_test.go. The numbers are the prototype's; the pools read each attribute after its own modifiers
(docs/core/derived.md)."""

import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

from kernel_reference import run_vector  # noqa: E402

LEVELS = (1, 5, 10)
EVERY_CORE_BUILD = {
    "shield_bearer": ((83, 114, 134), (0, 0, 0), (4, 8, 10)),
    "two_handed": ((83, 129, 164), (0, 0, 0), (4, 7, 11)),
    "fencer": ((75, 91, 126), (0, 0, 0), (4, 8, 13)),
    "blaster": ((75, 106, 126), (0, 0, 0), (4, 7, 10)),
    "summoner": ((75, 106, 126), (0, 0, 0), (4, 6, 10)),
    "support": ((59, 105, 125), (0, 0, 0), (4, 6, 11)),
    "magic_swordsman": ((75, 106, 126), (0, 0, 0), (4, 7, 11)),
    "archer": ((67, 83, 103), (0, 0, 0), (4, 8, 13)),
    "arbalist": ((83, 129, 149), (0, 0, 0), (4, 7, 11)),
    "gunslinger": ((67, 83, 103), (0, 0, 0), (4, 8, 13)),
    "arcane_trickster": ((59, 75, 95), (0, 0, 1), (4, 6, 11)),
    "ranger": ((83, 114, 164), (0, 0, 0), (4, 8, 11)),
}


def applied(key, level):
    return run_vector("build", {
        "operation": "apply", "build": key, "level": level,
        "draft": {"name": "T", "sex": "male", "race": "core:race/human", "background": "core:background/scout", "tag_skills": ["core:skill/athletics"]},
    })


class EveryCoreBuildAtOneFiveTen(unittest.TestCase):
    def test_every_core_build_reaches_one_five_and_ten(self):
        for key, (hit_points, unspent, perks) in EVERY_CORE_BUILD.items():
            for at, level in enumerate(LEVELS):
                with self.subTest(build=key, level=level):
                    result = applied(key, level)
                    self.assertNotIn("error", result)
                    self.assertIsNone(result["stopped"])
                    self.assertEqual(result["actor"]["level"], level)
                    self.assertEqual(result["actor"]["build_key"], key)
                    self.assertEqual(result["actor"]["resources"]["hp"], hit_points[at])
                    self.assertEqual(result["unspent_points"], unspent[at])
                    self.assertEqual(len(result["actor"]["perks"]), perks[at])


if __name__ == "__main__":
    unittest.main()
