# FE_S28_09_pass-turn-and-status Pass turn and a changes summary on the play sheet

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** a Pass turn control in the status card (turns to pass, default 1) sends `consume` with `events: [{ turns }]` and no item; every step (pass, rest, item) fills a Changes card from the actor before and after. [V 2026-12-09, Vitest 381 passed; Playwright play-sheet.spec 9 passed at 1280 and 375px, including replay match]
- **Differences from the issue:**
  - The conditions' turns-left lines and `pending_ap` are not shown: the stored actor keeps a condition's key and stacks only, so the summary reports gained, gone, and stacks changed. The turns-left comparison needs the answer's `conditions`, which the session does not store. [U]
- **Open:** show the answer's `pending_ap` and condition turns in the Changes card. [U]
