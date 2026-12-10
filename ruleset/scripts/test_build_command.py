"""Every core build, applied at levels 1, 5, and 10 to a human scout with athletics as the fourth
tag skill, reaches its level with no stop, in the Python reference (BE_S07_05); the Go twin is
backend/core/build_test.go. The numbers are the prototype's, computed from the rules."""

import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

from kernel_reference import run_vector  # noqa: E402

LEVELS = (1, 5, 10)
EVERY_CORE_BUILD = {
    "shield_bearer": ((75, 106, 126), (0, 0, 0), (4, 8, 10)),
    "two_handed": ((75, 121, 156), (0, 0, 0), (4, 7, 11)),
    "fencer": ((67, 83, 118), (0, 0, 0), (4, 8, 13)),
    "blaster": ((67, 98, 118), (0, 0, 0), (4, 7, 10)),
    "summoner": ((67, 98, 118), (0, 0, 0), (4, 6, 10)),
    "support": ((51, 97, 117), (0, 0, 0), (4, 6, 11)),
    "magic_swordsman": ((67, 98, 118), (0, 0, 0), (4, 7, 11)),
    "archer": ((59, 75, 95), (0, 0, 0), (4, 8, 13)),
    "arbalist": ((75, 121, 141), (0, 0, 0), (4, 7, 11)),
    "gunslinger": ((59, 75, 95), (0, 0, 0), (4, 8, 13)),
    "arcane_trickster": ((51, 67, 87), (0, 0, 1), (4, 6, 11)),
    "ranger": ((67, 98, 148), (0, 0, 0), (4, 8, 11)),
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
