# OPS_S00_12_code-check-findings

Modified: 2026-12-13

- **Decision:** reword the three flagged sentences without changing what they say; the M3-15 note now states the dependency on APP-13 instead of a merge instruction. [V 2026-12-09]
- **Decision:** the storage spec's character id is `c0ffee00-beef-4ace-8bad-f00dcafe0001`, still a valid v4 UUID, used on one line only. [V 2026-12-09]
- **Decision:** remove `character-sheet-print.png` rather than redraw it. It is a screenshot of `character-sheet-print.html`; local OCR reads the empty bar boxes as long digit strings, and the HTML holds no number of that shape. The design README and FE_S22_09 link the HTML. [V 2026-12-09]
- **Why:** owner request, 2026-12-09: an external code check refused the upload over these five findings.
- **Open:** a new screenshot of the print sheet can come back when the print layout is built (FE_S22_09), checked the same way first. [A]
