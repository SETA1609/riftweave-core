// What a step changed on the sheet (FE_S28_09): the pools that moved and the conditions that came or went,
// read from the actor before and after.
import { describe, expect, it } from 'vitest';
import { CHANGE, changes } from './changes';

const sheet = (resources: Record<string, number>, conditions: { key: string; stacks: number }[] = []) => ({ resources, conditions });

describe('the changes a step made', () => {
  it('lists a pool that moved, from and to', () => {
    expect(changes(sheet({ hp: 20, mp: 5, ap: 3 }), sheet({ hp: 30, mp: 5, ap: 3 }))).toEqual([{ kind: CHANGE.Pool, pool: 'hp', from: 20, to: 30 }]);
  });

  it('lists the pools in the order the sheet shows them', () => {
    const found = changes(sheet({ hp: 20, mp: 5, ap: 0 }), sheet({ hp: 21, mp: 6, ap: 4 }));
    expect(found.map((change) => (change.kind === CHANGE.Pool ? change.pool : ''))).toEqual(['hp', 'mp', 'ap']);
  });

  it('never lists stamina, which the web app does not show', () => {
    expect(changes(sheet({ hp: 20, sp: 10 }), sheet({ hp: 20, sp: 30 }))).toEqual([]);
  });

  it('lists a condition gained, one gone, and one whose stacks changed', () => {
    const before = sheet({}, [{ key: 'poisoned', stacks: 1 }, { key: 'blinded', stacks: 1 }]);
    const after = sheet({}, [{ key: 'blinded', stacks: 2 }, { key: 'invisible', stacks: 1 }]);
    expect(changes(before, after)).toEqual([
      { kind: CHANGE.Gained, key: 'invisible', stacks: 1 },
      { kind: CHANGE.Lost, key: 'poisoned' },
      { kind: CHANGE.Stacks, key: 'blinded', from: 1, to: 2 },
    ]);
  });

  it('lists nothing when nothing moved, or when there is no sheet to compare', () => {
    expect(changes(sheet({ hp: 20 }), sheet({ hp: 20 }))).toEqual([]);
    expect(changes(null, sheet({ hp: 20 }))).toEqual([]);
  });
});
