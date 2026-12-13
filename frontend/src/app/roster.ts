// The roster's filter, sort, and words (FE_S25_06): see roster.md.
import { type SavedCharacter, type SummarySort } from './characters';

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

export function rosterRows(_list: readonly SavedCharacter[], _filter: RosterFilter, _sort: SummarySort): SavedCharacter[] {
  throw new Error('not implemented');
}

export function rosterOptions(_list: readonly SavedCharacter[], _field: RosterField): string[] {
  throw new Error('not implemented');
}

export function refWord(_ref: string): string {
  throw new Error('not implemented');
}
