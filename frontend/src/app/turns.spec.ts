// Turns only (FE_S25_11): the one helper that shows a time of seconds as turns, for every page.
import { describe, expect, it } from 'vitest';
import { INSTANT, inTurns, turnsOf } from './turns';

describe('turns, never seconds', () => {
  it('rounds seconds up to whole turns of seconds_per_turn (5)', () => {
    expect(turnsOf(12)).toBe(3);
    expect(turnsOf(5)).toBe(1);
    expect(turnsOf(6)).toBe(2);
  });

  it('shows an effect of 12 seconds as 3 turns, and an instant one as instant', () => {
    expect(inTurns({ effect: 'core:effect/pinned', magnitude: 2, duration: 12 })).toEqual({ effect: 'core:effect/pinned', magnitude: 2, turns: 3 });
    expect(inTurns({ effect: 'core:effect/damage_fire', duration: 1 })).toEqual({ effect: 'core:effect/damage_fire', duration: INSTANT });
  });

  it('shows a time left in turns, in a list or deep in an answer', () => {
    expect(inTurns({ ticks: [{ pool: 'hp', seconds_left: 12 }], hp: 3 })).toEqual({ ticks: [{ pool: 'hp', turns_left: 3 }], hp: 3 });
  });

  it('leaves a duration that is a word, and everything else, as it is', () => {
    expect(inTurns({ condition: 'poisoned', duration: 'turns', stacks: 2, tags: ['a'] })).toEqual({ condition: 'poisoned', duration: 'turns', stacks: 2, tags: ['a'] });
    expect(inTurns(null)).toBeNull();
    expect(inTurns('12')).toBe('12');
  });
});
