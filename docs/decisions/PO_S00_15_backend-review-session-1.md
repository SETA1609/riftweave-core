# PO_S00_15_backend-review-session-1 Backend code review, session 1: the findings

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** the findings go in first, alone, in `docs/reviews/backend.md`; the reviewer's claims are not yet checked by a run, and no fix or issue is part of this change. The file's findings are tagged [V], [A], or [U] by the reviewer; the owner decides which become issues. [A]
- **Method:** the `fable-code-review` skill: a Fable subagent, read-only except its review file, stopped at about 70% of its session and left a resume point (`internal/data/data.go` near line 1510). The read-only check passed. [V 2026-12-16]
- **Spot check by the orchestrator:** R-001's two `json.Unmarshal` sites (`core/session.go:702`, `:748`) read as the finding says; the panic itself was not run. [V, partly]
- **Not done:** issues for the findings; session 2 (the rest of `combat/`, `data/`, `attack/`, and the unstarted packages).
