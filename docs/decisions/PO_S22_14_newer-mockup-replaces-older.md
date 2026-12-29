# PO_S22_14 A newer mockup replaces the older one of the same screen

Date: 2026-12-11
Modified: 2026-12-13

- **Decision (owner, 2026-12-11):** when the owner adds a mockup for a screen or element that already has one, the newer one wins everywhere. The older one is deleted in the same change, so no one builds against it again (FE_S08_20 nearly did, and opened monster cards in place). [V 2026-12-11, `docs/design/README.md`]
- **Decision:** deleting beats moving the file to a `deprecated/` folder: a picture in the repo gets read and followed, and git history already keeps the old one. [A]
- **Decision (owner, 2026-12-11):** the bestiary's stat block is a modal at every width, as in `monster-overview-*.html`. This settles FE_S22_08's open question about the 1280px layout. [V 2026-12-11, FE_S22_08 rewritten]
- **Done issues are not edited:** FE_S28_05, FE_S28_06 and FE_S28_07 cite the older mockup as the history of what they built; only the live code notes (`attack-panels.md`, `combat-support.md`, `gm-world.md`) say it has been replaced.
- **Open:** the older mockup also showed the attack resolver and the two-pane GM tools layout, which the newer mockups do not cover. Those pages keep their layout until a mockup replaces it [U].
