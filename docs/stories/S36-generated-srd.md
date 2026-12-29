# S36 Generated SRD

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S36 Generated SRD

**Goal:** A System Reference Document as a PDF, like the D&D 5.1 SRD, built by code from `ruleset/data/` and the rules docs on every release and never kept by hand. Its numbers come from the same core the app runs, its prose from the rules docs without the builder's notes, and a check proves every entry is in it once.

**Type:** core

**Check it:**

1. **Rules:** `QA_S36_11_srd-coverage-check` passes: every entry once, no builder's notes.
2. **Backend:** A release tag's GitHub release carries `Riftweave_SRD_<version>.pdf`, built in CI.
3. **Page:** `./scripts/app.sh`, then `/rules` reads the SRD offline and downloads the release's PDF.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "catalog"}`; an entry `execute` returns matches the book's.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S21_01_file-srd-book-issues` | PO | File the generated SRD book issues | — | — |
| `GD_S36_06_srd-book-outline` | GD | The SRD book's outline, and which prose a player reads | GD_S35_05_srd-book-outline, GD_S21_02_srd-book-outline | — |
| `GD_S36_07_srd-entry-layouts` | GD | What a stat block, a spell, a perk, and an item show, once for the book and for print | GD_S35_06_srd-entry-layouts, GD_S21_03_srd-entry-layouts | — |
| `DE_S36_08_srd-generator` | DE | Generate the SRD's source from the outline and the data | DE_S35_07_srd-generator, DE_S21_04_srd-generator | GD_S36_06_srd-book-outline, GD_S36_07_srd-entry-layouts |
| `OPS_S36_09_srd-typesetting` | OPS | Typeset the SRD into a PDF | OPS_S35_08_srd-typesetting, OPS_S21_05_srd-typesetting | DE_S36_08_srd-generator |
| `OPS_S36_10_srd-release` | OPS | Build the SRD PDF in CI and attach it to each release | OPS_S35_09_srd-release, OPS_S21_06_srd-release | OPS_S36_09_srd-typesetting |
| `QA_S36_11_srd-coverage-check` | QA | Check the generated SRD holds every entry, once, and no builder's notes | QA_S35_10_srd-coverage-check, QA_S21_07_srd-coverage-check | DE_S36_08_srd-generator |
| `DE_S36_12_srd-web-export` | DE | The SRD as web chapters and a search index for the app | DE_S35_11_srd-web-export, DE_S21_08_srd-web-export | DE_S36_08_srd-generator |
| `FE_S36_13_rules-reader-page` | FE | Read the SRD in the app like a wiki | FE_S35_12_rules-reader-page, FE_S21_09_rules-reader-page | DE_S36_12_srd-web-export, FE_S08_12_back-on-every-screen |
| `OPS_S36_14_srd-pdf-in-app` | OPS | Download the SRD PDF from the app | OPS_S35_13_srd-pdf-in-app, OPS_S21_10_srd-pdf-in-app | OPS_S36_10_srd-release, FE_S36_13_rules-reader-page |
| `DE_S36_15_data-model-diagram-areas` | DE | The data model diagram, one area at a time | DE_S35_14_data-model-diagram-areas, DE_S21_11_data-model-diagram-areas, DE_S03_01_data-model-diagram-areas | — |
| `OPS_S36_16_diagrams-as-svg` | OPS | The Mermaid diagrams as SVG for print and the PDF | OPS_S35_15_diagrams-as-svg, OPS_S21_12_diagrams-as-svg, OPS_S03_02_diagrams-as-svg | M5-63, M5-64 |

**Done when:** every issue above is done; a release tag's GitHub release carries `Riftweave_SRD_<version>.pdf`, built in CI from that commit; no PDF is tracked in the repo; the coverage check passes; the app reads the same SRD offline as a wiki at `/rules`, and downloads the release's PDF.

**Closed issues:**

- [x] `PO_S21_01_file-srd-book-issues` File the generated SRD book issues (#424, 2026-11-20; closed by PO_S00_10)
