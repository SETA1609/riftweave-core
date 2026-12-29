# GD_S17_09_crossbow-thrown-perk-ladders Crossbow and thrown-weapon perk ladders

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** thirteen perks on three lines (hand crossbow 3, heavy crossbow 4, thrown 6 new beside Thrown Mastery), the maneuver Knife Fan, two weapon families (`hand_crossbow`, `heavy_crossbow`) that the crossbow perks name instead of repeating a predicate, and 15 modifier targets. The thrown perks that need a thrown weapon in hand (Hand to Throw, Knife Fan, Skipping Edge) name `throwing_weapons` with `thrown`; the grenade perks name no weapon. [V 2026-12-09, `run_tests.py` 43 files, `go test ./...`, complexity and literal gates, `validate.py`]
  - **Read by the core:** Lobbing Arm (the `lobbing_arm` flag makes `throwing_weapons_damage` modifiers add to a grenade: a Fire Flask 5 becomes 7, and stays 5 without the flag) and Windlass Draw (`combat` takes `attacker.weapon_skill` and returns `dice_step` 1 for a weapon of the `heavy_crossbow` family with the flag, none for a hand crossbow; the family is read from its `weapon_families` row, not coded as a predicate, and `take_perk` and the step share one skill-and-properties test), in the Python reference and the Go core. Knife Fan runs through `attack_sequence` data alone (three targets, -20 each, three knives spent, a light thrown weapon in hand), refused without its perk.
  - **A grenade ignores the thrown-damage modifiers in its attack roll:** they were read as an attack bonus before (74 instead of 72); the grenade path now strips them.
- **Differences from the issue:**
  - The other perks' numbers (Lever Cock, Shield Rest, Bolt and Board, Quarrel Through Mail, Wide Burst, Magazine Drill including Pinning Fire's one bolt fewer, Hand to Throw, Skipping Edge's 2 units and -10, Short Fuse, Long Throw, and Lobbing Arm's grenade range x1.5) sit on `pending` modifier targets; no command reads them yet. [U]
  - Perk descriptions say no numbers the row does not hold (the integrity rule), so Windlass Draw's "1d8 to 1d10" lives in the weapon doc.
  - Knife Fan's "within 3 units of each other" is not enforced (as Split Nock's "close together"): the maneuver row has no spacing field. [U]
- **Open:** a thrown weapon's family: none is needed, as a thrown weapon's skill already names it. [A]
