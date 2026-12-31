#### GD_S49_03_creation-build-bestiary-in-core The rules of creation, builds and the bestiary are in docs/core
- Priority: medium
- Needs: none
- Modified: 2026-12-31
- Do: The order of the creation steps, what makes a step wrong, how a build is replayed level by level, and what players know of a monster are rules of the `creation`, `build` and `bestiary` functions, but only docs/backend/creation.md, builds.md and bestiary.md hold them. Move them to `docs/core/`. The backend pages keep the command, the files and the pages, and link to the rules.
- Keys: `creation`; `build`; `bestiary`
- Files: ~10 (docs/core/, docs/backend/creation.md, docs/backend/builds.md, docs/backend/bestiary.md, comments that name the old place, the decision, the changelog fragment)
- See: docs/backend/creation.md#the-flow, docs/backend/builds.md#the-replay, docs/backend/bestiary.md#knowledge
- Done when: every rule the `creation`, `build` and `bestiary` vectors check can be found in `docs/core/`; links resolve.
