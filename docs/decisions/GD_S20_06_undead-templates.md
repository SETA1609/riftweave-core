# GD_S20_06_undead-templates Undead templates: lich and vampire

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** `lich` and `vampire` are `nature` templates of the `undeath` family, with the numbers in `docs/core/templates.md#the-undead`. A new gate check, `template_power` (`balance/core.json`, `balance_report.template_power_findings`), applies each template to a baseline character at levels 5, 10, and 20 and fails a template that takes HP, MP, or SP to twice what it was. [V 2026-12-12, `run_tests.py` 52 of 52; `validate.py` 58 of 58; `go vet`, `go test ./...`; the lich is at 1.9 times the mana at level 5, the closest]
- **What changes a sheet now:** attributes, the MP, HP, and SP modifiers, and the skill bonus. The drain, the regeneration, the phylactery's return, the cold and necrotic resistance, and the radiant vulnerability sit on pending modifier targets (no engine reads them). Their sizes (50 per cent resistance, 25 vulnerability, 2 HP a turn) are placeholders. [A]
- **Differences from the issue:** the vampire has no skill bonus; the issue named none. The sunlight weakness is the condition `sunlight_weakness` (-10 on attack rolls) plus the `sunlight_sensitive` flag; nothing applies the condition by itself yet. The granted perks use the `trained` origin because `test_perks.py` requires it of every perk.
- **Made with the test-first flow:** Sonnet wrote the tests and vectors with hand-computed sheet numbers; two Haiku workers passed the gate, and the one using the existing `attack_roll` target was kept. Two older tests changed: a character-template vector used `lich` as its undefined template (now `werewolf_of_nowhere`), and `test_character_templates.py` pinned the core families to two rows.
- **Open:** whether a template should cost XP or a perk pick (GD_S20_05). [U]
