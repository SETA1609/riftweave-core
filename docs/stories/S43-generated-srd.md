# S43 Generated SRD

Modified: 2026-12-29

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S43 Generated SRD

**Goal:** A System Reference Document as a PDF, like the D&D 5.1 SRD, built by code from `ruleset/data/` and the rules docs on every release and never kept by hand. It comes as the rulebook of the full game and a short starter booklet of the beginner game. Its numbers come from the same core the app runs, its prose from the rules docs without the builder's notes, and a check proves every entry is in it once.

**Type:** core

**Check it:**

1. **Rules:** `QA_S43_06_srd-coverage-check` passes: every entry once, no builder's notes.
2. **Backend:** A release tag's GitHub release carries `Riftweave_SRD_<version>.pdf`, built in CI.
3. **Page:** `./scripts/app.sh`, then `/rules` reads the SRD offline and downloads the release's PDF.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "catalog"}`; an entry `execute` returns matches the book's.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S21_01_file-srd-book-issues` | PO | File the generated SRD book issues | — | — |
| `GD_S43_01_srd-book-outline` | GD | The SRD book's outline, and which prose a player reads | GD_S36_06_srd-book-outline | — |
| `GD_S43_02_srd-entry-layouts` | GD | What a stat block, a spell, a perk, and an item show, once for the book and for print | GD_S36_07_srd-entry-layouts | — |
| `DE_S43_03_srd-generator` | DE | Generate the SRD's source from the outline and the data | DE_S36_08_srd-generator | GD_S43_01_srd-book-outline, GD_S43_02_srd-entry-layouts |
| `OPS_S43_04_srd-typesetting` | OPS | Typeset the SRD into a PDF | OPS_S36_09_srd-typesetting | DE_S43_03_srd-generator |
| `OPS_S43_05_srd-release` | OPS | Build the SRD PDF in CI and attach it to each release | OPS_S36_10_srd-release | OPS_S43_04_srd-typesetting |
| `QA_S43_06_srd-coverage-check` | QA | Check the generated SRD holds every entry, once, and no builder's notes | QA_S36_11_srd-coverage-check | DE_S43_03_srd-generator |
| `DE_S43_07_srd-web-export` | DE | The SRD as web chapters and a search index for the app | DE_S36_12_srd-web-export | DE_S43_03_srd-generator |
| `FE_S43_08_rules-reader-page` | FE | Read the SRD in the app like a wiki | FE_S36_13_rules-reader-page | DE_S43_07_srd-web-export, FE_S08_12_back-on-every-screen |
| `OPS_S43_09_srd-pdf-in-app` | OPS | Download the SRD PDF from the app | OPS_S36_14_srd-pdf-in-app | OPS_S43_05_srd-release, FE_S43_08_rules-reader-page |
| `DE_S43_10_data-model-diagram-areas` | DE | The data model diagram, one area at a time | DE_S36_15_data-model-diagram-areas | — |
| `OPS_S43_11_diagrams-as-svg` | OPS | The Mermaid diagrams as SVG for print and the PDF | OPS_S36_16_diagrams-as-svg | M5-63, M5-64 |
| `GD_S43_12_starter-booklet-content` | GD | Write the starter booklet's characters and one-night adventure | — | GD_S43_01_srd-book-outline |
| `DE_S43_13_starter-booklet` | DE | Generate the starter booklet from the data with no modules | — | GD_S43_12_starter-booklet-content, DE_S43_03_srd-generator |

**Done when:** every issue above is done; a release tag's GitHub release carries `Riftweave_SRD_<version>.pdf`, built in CI from that commit; no PDF is tracked in the repo; the coverage check passes; the app reads the same SRD offline as a wiki at `/rules`, and downloads the release's PDF.

**Closed issues:**

- [x] `PO_S21_01_file-srd-book-issues` File the generated SRD book issues (#424, 2026-11-20; closed by PO_S00_10)
