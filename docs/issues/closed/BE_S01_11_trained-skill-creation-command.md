#### BE_S01_11_trained-skill-creation-command Take the trained skill in the creation command (backend)
- Dropped: superseded by PO_S01_17_file-flat-background-issues: backgrounds give flat bonuses to at least three skills with no trained-skill choice, so there is no choice to take (owner, 2026-12-11).
- Priority: medium-high
- Needs: GD_S01_10_background-trained-skill
- Modified: 2026-12-11
- Do: The backend half of `GD_S01_10_background-trained-skill`: the `creation` command takes the trained skill as a choice of the background step, rejects a skill the background does not list, and adds +20 to its start; `monster_sheet` adds +20 to a monster's main attack skill. The contract, the API guide, and the MCP tool follow.
- Keys: the trained skill in `creation`'s input and the stored actor
- Files: ~7 (backend/contract/creation.json, backend/core/ (creation, monster sheet), backend/core/creation_session_test.go, docs/backend/creation.md, docs/backend/api-guide.yml, frontend/src/api/openapi.d.ts, docs/decisions/BE_S01_11_trained-skill-creation-command.md)
- See: docs/modules/character-creation.md, docs/modules/backgrounds.md, docs/backend/creation.md
- Done when: a creation with a trained skill gives that skill +20, one the background does not list is an error, the trained starts `test_trained_skill.py` pins (GD_S01_10) are vectors that pass in Python and Go, and `go test ./...` passes.
