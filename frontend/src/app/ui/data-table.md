# data-table.ts

Modified: 2026-11-29

`rw-data-table` (FE_S08_11): a table of rows by columns, which sorts, filters, and opens a row. The compendium uses it; the item lookup and the bestiary are meant to.

- **Inputs:** `columns` (`{ field, label }`, the field a dotted path into a row, as the `catalog` command names its columns), `rows` (any objects), and `caption`, the table's accessible name. **Output:** `open`, the row a click, Enter, or Space opened.
- **Cells** (`cellText`): a ref shows its key (`core:skill/blades` is `blades`), a list its items joined, an object its pairs (`agi 6, level 8`), a flag yes or no.
- **Sort:** a header's button sorts by its column, ascending, then descending; `aria-sort` says which. A row without the field sorts last either way (`sortRows`).
- **The filter row** (`filterRows`): words found in any column or the row's `description`, in any case. Per column (`columnKind`): numbers get a range (from, to); a column of at most 40 values, or a list of them, gets a choice (an item of a list matches); objects and the rest filter by words only.
- **Starting over:** the sort and the filter are `linkedSignal`s of `columns`, so another collection's table starts unsorted and unfiltered, and a choice of one table never hides the rows of the next.
- Its words are the `table` area (`src/locales/table/`), which it registers itself ([i18n.md](../i18n.md)).
- The look is Bootstrap's table in our own CSS, on the design tokens; it scrolls sideways on a phone instead of the page.
