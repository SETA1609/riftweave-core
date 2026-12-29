# PO_S00_66_release-v0-0-1 Release v0.0.1

Date: 2026-12-28
Modified: 2026-12-28

- **Decision (owner):** releases track the stories. `v0.0.1` now, then `v0.N.0` when story `SN` is checked, and `v1.0.0` at `S21`.
- **Decision:** `VERSION` goes down from `0.1.0` to `0.0.1`. `0.1.0` was never tagged. [V 2026-12-28, `git tag` is empty]
- **Risk:** a save made before this records rules `0.1.0`, so importing it warns that the rules differ. It still imports. [V 2026-12-28, `file-import.ts`]
