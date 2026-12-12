# resource-meter.ts

Modified: 2026-12-11

`rw-resource-meter` (FE_S22_04): a label, a bar, and the exact fraction (`48 / 52`) in mono with `tabular-nums`, as the character sheet mockup shows a pool. `value` is a `model`, so a [stepper](stepper.md) beside it changes it with `[(value)]`; `max` is optional (an unknown maximum fills nothing); `tone` is health, mana, or action ([pool-bar.md](pool-bar.md)'s tones). The bar is `role="meter"` with its value, so a screen reader reads the pool. It computes nothing: both numbers come from a response.

References: [design guide](../../../../docs/design/README.md#components).
