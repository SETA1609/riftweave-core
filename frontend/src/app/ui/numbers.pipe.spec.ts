// The numbers of a record go to the stat grid, the rest stays in the key-value list (FE_S25_09).
import { describe, expect, it } from 'vitest';
import { NotNumbersPipe, NumbersPipe } from './numbers.pipe';

const SHEET = { hp: 30, mp: 5, ap: 3, role: 'brute', skills: { blades: 30 }, maneuvers: [], ready: true };

describe('the numbers pipes', () => {
  it('keep the numbers of a record, in order', () => {
    expect(new NumbersPipe().transform(SHEET)).toEqual({ hp: 30, mp: 5, ap: 3 });
  });

  it('keep the text, the flags, and the nested values of a record', () => {
    expect(new NotNumbersPipe().transform(SHEET)).toEqual({ role: 'brute', skills: { blades: 30 }, maneuvers: [], ready: true });
  });
});
