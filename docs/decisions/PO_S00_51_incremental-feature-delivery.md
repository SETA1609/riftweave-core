# PO_S00_51_incremental-feature-delivery Plan playable core features and their optional overrides

Date: 2026-12-24
Modified: 2026-12-24

- **Decision:** Track one playable action through [four stages](../../ROADMAP.md#feature-delivery). Keep one role per issue. Existing groups retain their IDs and can cite a shared page, command or verification issue. Record the observed result before starting an override.
- **Issue status:** Keep the directory and story checklist as the only sources. The checklist preserves closure after the file is flushed. Delivery requirements and test results describe what to verify and what happened. They never add a manual status step.
- **Why:** The item preview depended on advanced crafting. S08 now owns a one-roll craft and its check. S15 can replace the rule after that check. Core advancement stays independent of crafting [A].
- **Armor:** S41 makes one item the whole set. S42 adds slots and layers after S41 verification and the existing post-1.0 module gate. The [current session spec](../backend/sessions.md) sums equipped pieces and separates the shield [V 2026-12-24]. The new issues cover migration and replay. No equipment behavior changes in this planning PR.
- **Release:** S01 already requires a human and agent pass. QA_S01_14 now uses the fixed encounters, tracker and spellbook so the tag can depend on that pass without waiting for post-release encounter budgets. The optional module checks remain outside the tag.
- **Open:** GD_S41_01 will specify the policy key, values and legacy save handling. GD_S08_45 will settle the cost of a failed craft. The recipe and armor fixtures are proposals [A].
- **Risk:** An unspecified module list enables every discovered module in [the Go registry](../../backend/internal/module/module.go) [V 2026-12-24]. BE_S42_02 must cover fresh installs as well as explicit choices. QA_S42_04 checks both configurations and a missing module on reload.
