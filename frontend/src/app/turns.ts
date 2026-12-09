// See turns.md.
import actions from '../../../ruleset/data/actions/core.json';

export const INSTANT = 'instant';
const INSTANT_SECONDS = 1;
const FIELD = { Duration: 'duration', Turns: 'turns', SecondsLeft: 'seconds_left', TurnsLeft: 'turns_left' } as const;

/** A time of seconds as whole turns. */
export function turnsOf(seconds: number): number {
  return Math.ceil(seconds / actions.seconds_per_turn);
}

/** Whole turns as the seconds the core counts. */
export function secondsOf(turns: number): number {
  return turns * actions.seconds_per_turn;
}

/** Whether a duration in seconds is an instant effect. */
export function isInstant(seconds: number | undefined): boolean {
  return seconds === undefined || seconds <= INSTANT_SECONDS;
}

function timed(key: string, value: unknown): [string, unknown] | null {
  if (typeof value !== 'number') return null;
  if (key === FIELD.SecondsLeft) return [FIELD.TurnsLeft, turnsOf(value)];
  if (key !== FIELD.Duration) return null;
  return isInstant(value) ? [FIELD.Duration, INSTANT] : [FIELD.Turns, turnsOf(value)];
}

/** What a table sees of an answer or a row: every time in seconds shown in turns, the rest as it is. */
export function inTurns(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(inTurns);
  if (typeof value !== 'object' || value === null) return value;
  return Object.fromEntries(Object.entries(value).map(([key, inner]) => timed(key, inner) ?? [key, inTurns(inner)]));
}
