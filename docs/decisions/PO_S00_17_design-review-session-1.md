# PO_S00_17_design-review-session-1 Game design review, session 1: the findings

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** the findings go in first, alone, in `docs/reviews/design.md`; the reviewer's claims are not yet confirmed by a run or by the owner, and no fix, rebalance, or issue is part of this change. Each finding is tagged [V], [A], or [U] by the reviewer; the owner decides which become issues. [A]
- **Method:** the `fable-code-review` skill: a Fable subagent, read-only except its review file, stopped before its session budget ended and left a resume point. The read-only check passed. [V 2026-12-16]
- **Spot check by the orchestrator:** `R-012` (Phylactery, Vampiric Bite, Fed Regeneration, Night Sight with an empty prerequisite) matches `features/core.json`. The balance claims were computed by the reviewer and not re-run. [V, partly]
- **Slip:** the reviewer wrote one temp file under `/tmp` and deleted it; nothing in the repo changed outside `docs/reviews/`. [V]
- **Resume:** at `ruleset/data/monsters/`, with owner questions on R-002, R-009, R-016, R-020, and R-024.
- **Not done:** issues for the findings, and session 2.
