# portrait.ts

Modified: 2026-12-13

A character's portrait made in the browser (FE_S08_20, [files.md](../../../docs/backend/files.md#the-portrait)).

- `portraitFrom` takes any image the browser decodes, crops its centre square, and scales it to
  256×256 WebP on an `OffscreenCanvas`. The stored portrait is then always the same size and well
  under the file's 256 KiB cap; a browser that cannot write WebP is told so, and nothing is stored.
- `portraitSource` gives the `data:` URL an `<img>` reads.
- `base64` encodes in chunks: `String.fromCharCode(...bytes)` on a whole image would pass too many
  arguments at once.

The store (`Characters.setPortrait`) raises the revision: a new portrait is a change, as the sync
rule counts it, and a different portrait at the same revision is a divergence.
