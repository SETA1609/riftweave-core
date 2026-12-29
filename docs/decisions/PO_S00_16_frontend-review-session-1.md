# PO_S00_16_frontend-review-session-1 Frontend code review, session 1: the findings

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** the findings go in first, alone, in `docs/reviews/frontend.md`; the reviewer's claims are not yet confirmed by a run or by the owner, and no fix, rebalance, or issue is part of this change. Each finding is tagged [V], [A], or [U] by the reviewer; the owner decides which become issues. [A]
- **Method:** the `fable-code-review` skill: a Fable subagent, read-only except its review file, stopped before its session budget ended and left a resume point. The read-only check passed. [V 2026-12-16]
- **Spot check by the orchestrator:** `R-013` cites `saves.ts:549`, but the file has 478 lines and `record` is at line 400, so line numbers in the file may be off; the described behaviour matches the code. [V, partly]
- **Resume:** at `bestiary/` and `compendium/`, new ids from R-021.
- **Not done:** issues for the findings, and session 2.
