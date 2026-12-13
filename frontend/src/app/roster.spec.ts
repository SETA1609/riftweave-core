// The roster's filter, sort, and words (FE_S25_06), as pure functions over saved characters.
import { describe, expect, it } from 'vitest';
import { SUMMARY_SORT, type SavedCharacter } from './characters';
import { NO_ROSTER_FILTER, refWord, rosterOptions, rosterRows, type RosterFilter } from './roster';

function saved(id: string, name: string, level: number, race?: string, background?: string, changed = '2026-12-01T10:00:00Z'): SavedCharacter {
  return {
    character: { id, name, revision: 1, changed_by: 'player', changed_at: changed },
    data: { level, ...(race ? { race } : {}), ...(background ? { background } : {}), attributes: {}, skills: {} } as never,
    rules_version: '1',
    modules: [],
  };
}

const MIRA = saved('a1', 'Mira Vell', 3, 'core:race/elf', 'core:background/scholar', '2026-12-03T10:00:00Z');
const BRAN = saved('b2', 'bran', 7, 'core:race/dwarf', 'core:background/smith', '2026-12-01T10:00:00Z');
const KAEL = saved('c3', 'Kaelen', 5, 'core:race/elf', 'core:background/smith', '2026-12-02T10:00:00Z');
const OLD = saved('d4', 'Old Record', 2);
const ALL = [MIRA, BRAN, KAEL, OLD];

const names = (rows: SavedCharacter[]) => rows.map((row) => row.character.name);
const where = (change: Partial<RosterFilter>): RosterFilter => ({ ...NO_ROSTER_FILTER, ...change });

describe('the roster sorted', () => {
  it('by name, ignoring case', () => {
    expect(names(rosterRows(ALL, NO_ROSTER_FILTER, SUMMARY_SORT.Name))).toEqual(['bran', 'Kaelen', 'Mira Vell', 'Old Record']);
  });

  it('by level, the highest first, equal levels by name', () => {
    const tied = [...ALL, saved('e5', 'Aldo', 5)];
    expect(names(rosterRows(tied, NO_ROSTER_FILTER, SUMMARY_SORT.Level))).toEqual(['bran', 'Aldo', 'Kaelen', 'Mira Vell', 'Old Record']);
  });

  it('by last change, the latest first, equal times by name', () => {
    const tied = [...ALL, saved('e5', 'Aldo', 1, undefined, undefined, '2026-12-03T10:00:00Z')];
    expect(names(rosterRows(tied, NO_ROSTER_FILTER, SUMMARY_SORT.ChangedAt))).toEqual(['Aldo', 'Mira Vell', 'Kaelen', 'bran', 'Old Record']);
  });

  it('without changing the list it was given', () => {
    const copy = [...ALL];
    rosterRows(ALL, NO_ROSTER_FILTER, SUMMARY_SORT.Level);
    expect(ALL).toEqual(copy);
  });

  it('an empty list is an empty roster', () => {
    expect(rosterRows([], NO_ROSTER_FILTER, SUMMARY_SORT.Name)).toEqual([]);
  });
});

describe('the roster filtered', () => {
  it('by a part of the name, any case, trimmed', () => {
    expect(names(rosterRows(ALL, where({ name: ' EL ' }), SUMMARY_SORT.Name))).toEqual(['Kaelen', 'Mira Vell']);
  });

  it('by race, exactly', () => {
    expect(names(rosterRows(ALL, where({ race: 'core:race/elf' }), SUMMARY_SORT.Name))).toEqual(['Kaelen', 'Mira Vell']);
  });

  it('by race leaves out a character with no race', () => {
    expect(names(rosterRows(ALL, where({ race: 'core:race/dwarf' }), SUMMARY_SORT.Name))).toEqual(['bran']);
  });

  it('by background', () => {
    expect(names(rosterRows(ALL, where({ background: 'core:background/smith' }), SUMMARY_SORT.Name))).toEqual(['bran', 'Kaelen']);
  });

  it('by level, both bounds inclusive', () => {
    expect(names(rosterRows(ALL, where({ levelMin: 3, levelMax: 5 }), SUMMARY_SORT.Name))).toEqual(['Kaelen', 'Mira Vell']);
  });

  it('by a minimum alone, and by a maximum alone (0 is no bound)', () => {
    expect(names(rosterRows(ALL, where({ levelMin: 5 }), SUMMARY_SORT.Name))).toEqual(['bran', 'Kaelen']);
    expect(names(rosterRows(ALL, where({ levelMax: 3 }), SUMMARY_SORT.Name))).toEqual(['Mira Vell', 'Old Record']);
  });

  it('by all of them at once', () => {
    expect(names(rosterRows(ALL, where({ name: 'k', race: 'core:race/elf', background: 'core:background/smith', levelMin: 4, levelMax: 6 }), SUMMARY_SORT.Name))).toEqual(['Kaelen']);
  });

  it('to nothing when no character matches', () => {
    expect(rosterRows(ALL, where({ race: 'core:race/orc' }), SUMMARY_SORT.Name)).toEqual([]);
  });

  it('and still sorted', () => {
    expect(names(rosterRows(ALL, where({ race: 'core:race/elf' }), SUMMARY_SORT.Level))).toEqual(['Kaelen', 'Mira Vell']);
  });
});

describe('the options of a filter', () => {
  it('are the races the characters have, once each, in order', () => {
    expect(rosterOptions(ALL, 'race')).toEqual(['core:race/dwarf', 'core:race/elf']);
  });

  it('are the backgrounds the characters have', () => {
    expect(rosterOptions(ALL, 'background')).toEqual(['core:background/scholar', 'core:background/smith']);
  });

  it('are none for characters without the field', () => {
    expect(rosterOptions([OLD], 'race')).toEqual([]);
    expect(rosterOptions([], 'background')).toEqual([]);
  });
});

describe('the word for a ref', () => {
  it('is the last part of the ref, spaced and capitalised', () => {
    expect(refWord('core:race/human')).toBe('Human');
    expect(refWord('core:background/town_watch')).toBe('Town watch');
    expect(refWord('module:homebrew/race/half_elf')).toBe('Half elf');
  });

  it('is empty for no ref, and the text itself when it is not a ref', () => {
    expect(refWord('')).toBe('');
    expect(refWord('nomad')).toBe('Nomad');
  });
});
