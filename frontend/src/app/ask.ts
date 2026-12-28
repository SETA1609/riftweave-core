// See ask.md.

/** The question asked before leaving; a test replaces it. */
export const ask = { confirm: (message: string): boolean => globalThis.confirm?.(message) ?? true };
