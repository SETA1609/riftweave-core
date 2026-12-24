#### BE_S42_02_resolve-armor-layers Resolve the enabled armor policy in the same commands
- Priority: medium
- Needs: GD_S42_01_split-armor-module
- Modified: 2026-12-24
- Delivery: Pass the command fixtures and saved result to `FE_S42_03_armor-slots-and-layers`.
- Do: Load the declared policy through the shared registry. Make split armor opt-in, including a fresh install with unspecified settings. Resolve combinations once for equip, session replay and arena. Return available choices, totals and conflict messages to all callers. Apply the specified missing-module save policy without discarding equipment.
- Keys: S41 contract, enabled module list, slot and layer choices [A]
- Files: ~14 (backend/internal/module/, backend/internal/data/, backend/core/, backend/contract/, frontend/src/api/, docs/backend/sessions.md)
- See: docs/modules/module-system.md, docs/backend/sessions.md
- Done when: Go passes both sets of vectors. Unspecified and explicitly disabled settings preserve S41. A valid enabled loadout replays, an illegal pair leaves state untouched and a missing module causes no silent save conversion.
