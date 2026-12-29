# M1 Kernel closed

Modified: 2026-12-23

Roadmap: [M1](../../ROADMAP.md#where-we-are). Format and rules: [README.md](README.md).

## M1 Kernel closed

**Goal:** every kernel function has a vector, combat and progression are data, and CI enforces it. Content written before this milestone must be rechecked after it.

**Spec:** `docs/core/` for kernel rules, `docs/modules/` for module rules.

**Done when:** items 1 and 2 of the [definition of finished](../../ROADMAP.md#definition-of-finished) hold.

**Closed issues:**

- [x] `SET-6` Kernel contract: actor, modifier, event (#18, 2026-10-04)
- [x] `SET-13` Unify damage types and keep equipment ids unique (#19, 2026-10-04)
- [x] `SET-7` Derived stats are functions, not stored truth (#20, 2026-10-04)
- [x] `SET-8` One d100 resolution function (#21, 2026-10-08)
- [x] `SET-9` Action budget replaces Action, Bonus, and Reaction (#34, 2026-10-08)
- [x] `SET-10` Conditions are modifier bundles (#23, 2026-10-11)
- [x] `SET-11` Modules may add effect and condition rows (#24, 2026-10-11)
- [x] `SET-12` Armor core is slot and DR; layering is a module (#25, 2026-10-12)
- [x] `SET-14` Level-up does not require alchemy (#26, 2026-10-12)
- [x] `SET-15` Vertical loop on existing rows (#27, 2026-10-12)
- [x] `SET-19` Material identity is separate from form (#28, 2026-10-18)
- [x] `SET-16` Magic emits a roll request and an effect list (#30, 2026-10-18)
- [x] `SET-17` Alchemy is a crafting profile (#31, 2026-10-18)
- [x] `SET-18` Wuxing is a tag reader, not a core dependency (#32, 2026-10-18)
- [x] `SET-21` One modifier schema (#35, 2026-10-18)
- [x] `SET-22` Golden vectors (#36, 2026-10-18)
- [x] `SET-20` Formula AST (#37, 2026-10-18)
- [x] `SET-25` Module overrides (#39, 2026-10-18)
- [x] `M1-07` One test runs every vector file (#48, 2026-11-02)
- [x] `M1-06` Resolve the traits vs features fork (#52, 2026-11-02)
- [x] `M1-03` Progression as data: XP, skill points, perk cadence (#57, 2026-11-02)
- [x] `M1-08` CI runs unit tests and vectors (#61, 2026-11-03)
- [x] `M1-04` Rest and recovery rules as data (#54, 2026-11-04)
- [x] `M1-02` Combat pipeline as data, formulas, and vectors (#60, 2026-11-04)
- [x] `M1-01` Reconcile docs/modules/combat.md with the kernel (#70, 2026-11-04)
- [x] `M1-05` Modifier stacking and condition vectors (#73, 2026-11-06)
