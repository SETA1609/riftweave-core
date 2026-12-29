# BE_S08_01_player-session-cli A player's own session, split by area

Date: 2026-12-04
Modified: 2026-12-13

- **This issue's done line is the split**, so the pull request is documents only and has no red test.
- **Three areas filed** as `BE_S08_24` to `BE_S08_26`: level-up options, held perks, and the spell list. **Crafting is not filed here:** its backend is `BE_S08_03`'s split, and its view is `FE_S08_04`'s [A].
- **Gaps behind them:** no command lists the open perks or the held perks' modifiers, and a session does not write `spellcraft research` [V 2026-12-04, `backend/contract/`, `backend/core/session.go`].
- **Dependents moved:** `FE_S08_02` needs the three; `BE_S07_05` needs `BE_S08_24` in place of this issue [A].
