# FE_S27_06_record-names-the-save-it-writes A step is recorded into the save it came from, never into whichever save is current (frontend)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `record(id, session)`, refused when `id` is not the current save (and when there is no current save). Callers read the id before the first await. A caller with no current save skips the record, as before. A refusal surfaces through the page's existing error handling. Playthrough: a `running` signal, a disabled button, and a stop on destroy. [A]
- **Answer to the review's open question** (may a step land in another save, for example the encounter tracker's `picked`?): not today; every caller records into the save it started in. [A]
- **Why:** review R-013, silent permanent loss of a saved game's log. [V 2026-12-16] The Playwright spec reproduces it: with each step delayed, resuming a save with no steps mid-run gave it 12 steps of the playthrough on the old code, and none on the new. Vitest 49 of 50 files (585 tests; `api.spec.ts` needs the wasm build and the server), `ng build`, `e2e/save-log.spec.ts` 3/3 on chromium.
- **Test change:** my first e2e passed on the old code (the run finished before the resume, and the other save held identical steps); it was rewritten to delay the step and use an empty other save, and shown red on the old code. [V]
- **Open:** the other pages' refusals are not each covered by a spec; the five callers are covered by the type (a one-argument call no longer compiles) [U]. The wasm Playwright project does not delay a step, so its run of this spec proves less [U].
