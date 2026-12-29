#### OPS_S43_11_diagrams-as-svg The Mermaid diagrams as SVG for print and the PDF
- Priority: low
- Needs: M5-63, M5-64
- Modified: 2026-12-29
- Was: OPS_S36_16_diagrams-as-svg, OPS_S35_15_diagrams-as-svg, OPS_S21_12_diagrams-as-svg, OPS_S03_02_diagrams-as-svg, M5-66
- Do: Owner request, 2026-11-16: GitHub renders Mermaid, but the printed rules and a PDF do not. A script renders every generated Mermaid block (M5-57, M5-63, M5-64, M5-65, APP-36) to SVG with `@mermaid-js/mermaid-cli` (a release at least two weeks old, pinned, run through `npx` in the toolchain container or CI, never installed in the ruleset) into a gitignored `cache/diagrams/`, for whatever builds the print or PDF edition [A]. Not committed: the Markdown stays the source. A CI job renders them on a release tag so a broken diagram fails before it ships. Mermaid's renderer needs a headless browser; the job uses the one Playwright already installs (APP-20) [A].
- Keys: `scripts/render-diagrams.sh`
- Files: ~4 (scripts/render-diagrams.sh, .github/workflows/release.yml, docs/core/data-model.md, .gitignore)
- See: docs/core/data-model-diagram.md, closed issue `M5-62`
- Done when: one command renders every generated diagram to SVG; a diagram that does not render fails the release job; nothing rendered is committed.
