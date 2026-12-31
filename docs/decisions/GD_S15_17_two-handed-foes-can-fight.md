# GD_S15_17_two-handed-foes-can-fight A foe with a two-handed weapon can take its turn

Date: 2026-12-31
Modified: 2026-12-31

- **Decision:** a two-handed weapon fills both hands: the builder writes `off: two_handed` beside `main: two_handed`, in Python and Go. The [build rules](../backend/sessions.md#building-the-fighters) say so for foes and for the party half (`BE_S15_16`), which is not built yet.
- **Why:** the builder always left a foe's off hand empty, and no attack sequence fits that. Go refused the foe's first turn and Python crashed. Seven of the 12 monsters with a carried weapon were affected: iron sentinel, salamander, radiant seraph, giant, storm giant youth, frost giant and goblin skirmisher. [V 2026-12-31]
- **Checked:** the skirmisher's whole fight is a vector, and Python and Go give the same one. A test asks every monster with a carried weapon for an attack it can afford. [V 2026-12-31]
- **Not changed:** monsters with natural weapons (`GD_S15_18`) and without an attack (`GD_S15_19`) are still refused.
