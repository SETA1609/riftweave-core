// See character-block.md.
// The contract only; the implementation is the next commit (FE_S07_10).

/** The images a portrait may be (backend/cmd/riftweave/files, PortraitMediaTypes). */
export const PORTRAIT_MEDIA_TYPES = ['image/webp', 'image/png', 'image/jpeg'] as const;

/** The largest portrait, decoded: 256 KiB (backend/cmd/riftweave/files, MaxPortraitBytes). */
export const MAX_PORTRAIT_BYTES = 256 * 1024;

/** What every refusal of a character block starts with, as the CLI words it. */
export const CHARACTER_PROBLEM = "the character's sync fields do not match the contract: ";

/** What every refusal of a module entry starts with. */
export const MODULE_PROBLEM = 'the module entries do not match the contract: ';

/** Null when the file's `character` block is valid, else the one sentence that names every field at fault. */
export function checkCharacter(value: unknown): string | null {
  throw new Error(`not implemented: ${typeof value}`);
}

/** Null when the file's `modules` are valid, else the one sentence that names every entry's field at fault. */
export function checkModules(value: unknown): string | null {
  throw new Error(`not implemented: ${typeof value}`);
}
