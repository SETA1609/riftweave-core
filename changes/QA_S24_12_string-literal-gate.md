### QA_S24_12_string-literal-gate A gate on string literals used as meanings in Go
- Added: `backend/tools/literals`, run by `go test ./...`: a non-test Go function may not compare, switch on, or look up a string literal unless `allow.txt` lists it, and that list (83 functions on 2026-11-30) only shrinks.
