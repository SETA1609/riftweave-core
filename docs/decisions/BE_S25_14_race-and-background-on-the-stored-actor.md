# BE_S25_14_race-and-background-on-the-stored-actor A stored actor keeps its race and its background

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** `stored_actor` gains optional `race` and `background` (typed refs). `creation` finish writes them from the draft, and `build` apply carries them because its actor is the finished one. A character made before has neither; Go leaves them out (`omitempty`) and the reference passes the actor through unchanged. [V 2026-12-12, `run_tests.py` 52 of 52; `validate.py` 58 of 58; `go vet`, `go test ./...`, the literals check]
- **Made with the test-first flow:** Sonnet wrote the tests (vectors, `test_actor_profile.py`, `profile_test.go`, and two hidden tests); two Haiku workers implemented against them, one at a time, and both passed the gate. The one with gofmt-clean code was kept.
- **Not here:** `frontend/src/api/openapi.d.ts` is generated from a running server, so FE_S25_15 regenerates it. The character summary itself is frontend code (FE_S27_04); FE_S25_06 reads these fields. [A]
- **Also:** `gofmt` of `internal/monster/compose.go`, left unformatted by BE_S20_12.
