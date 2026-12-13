// The roster's filter, sort, and words (FE_S25_06): see roster.md.
import { SUMMARY_SORT, type SavedCharacter, type SummarySort } from './characters';

/** The roster's filter form: a name part, a race ref, a background ref, and level bounds (0 is no bound). */
export interface RosterFilter {
  name: string;
  race: string;
  background: string;
  levelMin: number;
  levelMax: number;
}

export const NO_ROSTER_FILTER: RosterFilter = { name: '', race: '', background: '', levelMin: 0, levelMax: 0 };

/** The stored fields a filter option list reads. */
export type RosterField = 'race' | 'background';

/** The ids are the last tie break, so the same list always reads in the same order. */
function byName(left: SavedCharacter, right: SavedCharacter): number {
  return left.character.name.toLowerCase().localeCompare(right.character.name.toLowerCase()) || left.character.id.localeCompare(right.character.id);
}

/** Each sort's order: name ascending, level descending then name, last change latest first then name. */
const ORDER: Record<SummarySort, (left: SavedCharacter, right: SavedCharacter) => number> = {
  [SUMMARY_SORT.Name]: byName,
  [SUMMARY_SORT.Level]: (left, right) => right.data.level - left.data.level || byName(left, right),
  [SUMMARY_SORT.ChangedAt]: (left, right) => right.character.changed_at.localeCompare(left.character.changed_at) || byName(left, right),
};

/** Whether one saved character passes the filter; the name part is already trimmed and lower-cased. */
function passes(saved: SavedCharacter, filter: RosterFilter, name: string): boolean {
  const { level, race, background } = saved.data;
  return (
    saved.character.name.toLowerCase().includes(name) &&
    (filter.race === '' || race === filter.race) &&
    (filter.background === '' || background === filter.background) &&
    (filter.levelMin === 0 || level >= filter.levelMin) &&
    (filter.levelMax === 0 || level <= filter.levelMax)
  );
}

/** The saved characters that pass the filter, in the sort's order. The list given is not changed. */
export function rosterRows(list: readonly SavedCharacter[], filter: RosterFilter, sort: SummarySort): SavedCharacter[] {
  const name = filter.name.trim().toLowerCase();
  return list.filter((saved) => passes(saved, filter, name)).sort(ORDER[sort]);
}

/** The distinct non-empty refs the characters have in one field, sorted. */
export function rosterOptions(list: readonly SavedCharacter[], field: RosterField): string[] {
  const refs = new Set<string>();
  for (const saved of list) {
    const ref = saved.data[field];
    if (ref) refs.add(ref);
  }
  return [...refs].sort();
}

/** A ref as a word: the part after the last '/', underscores as spaces, the first letter capitalised. */
export function refWord(ref: string): string {
  const text = ref.slice(ref.lastIndexOf('/') + 1).replaceAll('_', ' ');
  return text.charAt(0).toUpperCase() + text.slice(1);
}
