# M5 Release 1.0

Modified: 2026-12-23

Roadmap: [M5](../../ROADMAP.md#where-we-are). Format and rules: [README.md](README.md).

## M5 Release 1.0

**Goal:** the SRD is documented, gated, legally clean, and tagged.

**Spec:** `docs/core/` for kernel rules, `docs/modules/` for module rules.

**Done when:** items 3, 5, 6, 7, and 8 of the [definition of finished](../../ROADMAP.md#definition-of-finished) hold, and `v1.0.0` is tagged.

**Closed issues:**

- [x] `RW-1` Dev toolchain container and host devops CLI (#43, 2026-10-29)
- [x] `RW-2` In-repo changelog, issue tracker, archive, and roadmap (#45, 2026-11-01)
- [x] `RW-39` Adopt the workflow, PR rules, verification tags, and branch rebasing (#45, 2026-11-01)
- [x] `RW-40` Track issues in story files like project-new-world (#45, 2026-11-01)
- [x] `M5-01` Story-scoped issue IDs and a computed order (#46, 2026-11-02)
- [x] `RW-41` Use the shared devops-tools instead of local copies (#46, 2026-11-02)
- [x] `M5-02` Changelog fragments instead of CHANGELOG edits (#50, 2026-11-02)
- [x] `M5-10` Keep both sides of decision-log additions in the rebase (#53, 2026-11-02)
- [x] `M5-08` Integrity gates (#62, 2026-11-03)
- [x] `M5-07` Key stability and versioning policy (#56, 2026-11-04)
- [x] `M5-12` Put the reference backend in scope (#65, 2026-11-04)
- [x] `M5-13` Use devops-tools v0.3: regenerate the roadmap table on rebase (#68, 2026-11-04)
- [x] `M5-15` One file per decision (#75, 2026-11-04)
- [x] `M5-11` Gate post-1.0 modules on the 1.0 release (#69, 2026-11-06)
- [x] `M5-14` Work the backend alongside the rules (#72, 2026-11-06)
- [x] `M5-16` Move merged issues to done.md (#76, 2026-11-06)
- [x] `M5-17` Move merged issues to done.md and focus M3 (#78, 2026-11-06)
- [x] `M5-21` Move merged issues to done.md: M2, M3-01, M4-03, M5-17, APP-02 (#94, 2026-11-08)
- [x] `M5-03` Move the container runner and agent image to devops-tools (#96, 2026-11-09)
- [x] `M5-06` Entry docs and review archive sync (#102, 2026-11-09)
- [x] `M5-23` Drop the old material columns (#103, 2026-11-09)
- [x] `M5-22` Move fetch-docs to devops-tools (#106, 2026-11-10)
- [x] `M5-25` Game state is a snapshot and a log (#109, 2026-11-10)
- [x] `M5-24` Define the data model (#110, 2026-11-10)
- [x] `M5-26` References are typed by category (#111, 2026-11-10)
- [x] `M5-27` One way to compose a row (#112, 2026-11-10)
- [x] `M5-28` Monsters and players share one actor shape (#113, 2026-11-10)
- [x] `M5-29` The key is the only row identity (#114, 2026-11-10)
- [x] `M5-30` Remove numeric row ids (#115, 2026-11-10)
- [x] `M5-31` File the data model review (#117, 2026-11-10)
- [x] `M5-32` Modifier targets are rows (#118, 2026-11-10)
- [x] `M5-38` The stored actor has a schema (#122, 2026-11-11)
- [x] `M5-20` Wuxing becomes a module, the reference for cross-cutting modules (#123, 2026-11-11)
- [x] `M5-04` Reference playthrough vector chain (#124, 2026-11-11)
- [x] `M5-42` One file per issue, closed when its pull request merges (#126, 2026-11-11)
- [x] `M5-34` Retire the legacy combat table (#127, 2026-11-11)
- [x] `M5-05` Player and GM guide (#130, 2026-11-11)
- [x] `M5-33` Percentages are `mul`, and distances are units (#131, 2026-11-11)
- [x] `M5-36` Composition bases are typed references (#132, 2026-11-11)
- [x] `M5-39` Core docs match the data (#133, 2026-11-11)
- [x] `M5-43` A one-page design document (#134, 2026-11-11)
- [x] `M5-45` Move merged issues to done (#137, 2026-11-11)
- [x] `M5-41` A base with no changes is its own row (#139, 2026-11-11)
- [x] `M5-44` Weight has a neutral unit (#143, 2026-11-12)
- [x] `M5-48` Balance checks for potions, magic, and scrolls (#152, 2026-11-12)
- [x] `M5-35` A feature's bonus is written once (#160, 2026-11-12)
- [x] `M5-49` Core skills for a lighter tabletop sheet (#162, 2026-11-12)
- [x] `M5-46` Spell out op and the formula tree's short names (#161, #164, 2026-11-14)
- [x] `M5-54` Theory: string keys, hashing, and interning (#186, 2026-11-15)
- [x] `M5-55` Move merged issues to done, second pass (#187, 2026-11-15)
- [x] `M5-51` One JSON format, checked in CI (#188, 2026-11-15)
- [x] `M5-37` One word per concept (#193, 2026-11-15)
- [x] `M5-57` Data model diagrams in Mermaid, generated from the schemas (#195, 2026-11-15)
- [x] `M5-56` A monster's effects, and the shields skill (#194, 2026-11-16)
- [x] `M5-47` Suggested builds: the frame, and the melee path (#207, 2026-11-17)
- [x] `M5-68` File the melee and defense perk issues (#212, 2026-11-17)
- [x] `M5-69` File the normal-form issues, with the theory page (#213, 2026-11-17)
- [x] `M5-76` A development branch takes every merge, and main takes only development (#217, 2026-11-17)
- [x] `M5-73` Third normal form: an override lists only what differs (#225, 2026-11-17)
- [x] `M5-60` Suggested builds: the magic path, and the magic swordsman (#222, 2026-11-18)
- [x] `M5-62` One project version, and a release that tags it (#223, 2026-11-18)
- [x] `M5-63` Perk ladders and formula trees drawn as Mermaid flowcharts (#224, 2026-11-18)
- [x] `M5-67` Original perk names: rename the ones taken from other games (#229, 2026-11-18)
- [x] `M5-64` Composition drawn as class diagrams: bases, templates, and kinds (#231, 2026-11-18)
- [x] `M5-72` A domain written once: enums and their tables (#232, 2026-11-18)
- [x] `M5-61` Suggested builds: the ranged path, the arcane archer, and the ranger (#237, 2026-11-18)
- [x] `M5-70` First normal form: one kind of value per field (#238, 2026-11-18)
- [x] `M5-77` Issue id prefixes that say what an issue is about (dropped, 2026-11-18)
