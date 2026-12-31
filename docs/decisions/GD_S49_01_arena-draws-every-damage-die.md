# GD_S49_01_arena-draws-every-damage-die The arena counts every damage die it rolls

Date: 2026-12-31
Modified: 2026-12-31

- **Decision:** a strike uses one attack roll and one roll per damage die, and `draws` goes up by all of them. The rule was already written so ([the arena](../backend/sessions.md#the-arena)) and Go already did it. The Python reference always added 2 and now follows.
- **Why:** after a `2d6` strike the reference reused the second damage die as the next attack roll, so Python and Go fought different fights from the same seed. The greatsword and the blunderbuss roll `2d6`. [V 2026-12-31]
- **Why nobody saw it:** every arena vector had a weapon with one damage die. Two vectors now have `2d6`: one strike, and the strike after it. Their rolls were worked out from the written rule, apart from both implementations. [V 2026-12-31]
- **Risk:** none for saved fights in the app, which runs the Go core.
