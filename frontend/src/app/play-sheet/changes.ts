// See play-sheet.md.

/** The pools the sheet shows, in the order it shows them; stamina is not among them. */
const SHOWN_POOLS = ['hp', 'mp', 'ap'] as const;

export const CHANGE = { Pool: 'pool', Gained: 'gained', Lost: 'lost', Stacks: 'stacks' } as const;

export type Change =
  | { kind: typeof CHANGE.Pool; pool: string; from: number; to: number }
  | { kind: typeof CHANGE.Gained; key: string; stacks: number }
  | { kind: typeof CHANGE.Lost; key: string }
  | { kind: typeof CHANGE.Stacks; key: string; from: number; to: number };

export type Sheet = { resources?: Record<string, number>; conditions?: readonly { key: string; stacks: number }[] } | null;

/** What a step changed: each shown pool that moved, then the conditions gained, gone, and restacked. */
export function changes(before: Sheet, after: Sheet): Change[] {
  if (!before || !after) return [];
  const found: Change[] = [];
  for (const pool of SHOWN_POOLS) {
    const from = before.resources?.[pool] ?? 0;
    const to = after.resources?.[pool] ?? 0;
    if (from !== to) found.push({ kind: CHANGE.Pool, pool, from, to });
  }
  const was = new Map((before.conditions ?? []).map((condition) => [condition.key, condition.stacks]));
  const is = new Map((after.conditions ?? []).map((condition) => [condition.key, condition.stacks]));
  for (const [key, stacks] of is) if (!was.has(key)) found.push({ kind: CHANGE.Gained, key, stacks });
  for (const key of was.keys()) if (!is.has(key)) found.push({ kind: CHANGE.Lost, key });
  for (const [key, to] of is) {
    const from = was.get(key);
    if (from !== undefined && from !== to) found.push({ kind: CHANGE.Stacks, key, from, to });
  }
  return found;
}
