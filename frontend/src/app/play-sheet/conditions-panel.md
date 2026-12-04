# conditions-panel.ts

Modified: 2026-12-04

`rw-conditions-panel` (FE_S28_03), on the play sheet: apply and remove conditions, and print a condition's card. Laid out after the active status panel of the character sheet mockup.

- **Apply** is an effect landing on the character, since that is how a condition comes about ([modifier.md](../../../../docs/core/modifier.md#conditions)). The list is every effect a condition row of the catalog names in `applied_by`, with the conditions it applies beside it, because one effect may apply several.
- **Remove** sends a `remove` event with the condition's ref.
- **The step** is the parent's to run: the panel emits it, and the play sheet saves it and shows the `conditions`, `flags`, and `values` the core returns.
- **Print** asks `print` for the `condition` card of a held condition and opens the page.

References: [print.md](../../../../docs/backend/print.md).
