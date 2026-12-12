# stepper.ts

Modified: 2026-12-11

`rw-stepper` (FE_S22_04): a value between − and + buttons, for the HP rows of the mockups. `value` is a `model`; `min`, `max`, and `step` are optional; `bigStep` adds the larger buttons (−5, +5). A button is at least 36×36px, 44px under 768px. The value is a `spinbutton` a keyboard reaches: the arrow keys move it by `step`, Page Up and Page Down by `bigStep`, Home and End to the limits, and a button at a limit is disabled. It differs from [point-stepper.md](point-stepper.md), which asks its page to add or remove a point and holds no value.

References: [design guide](../../../../docs/design/README.md#components).
