// The spell editor counts an effect's time in turns (FE_S25_11); the row keeps seconds, as the core counts them.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { API } from './api';
import { Spells } from './spells';

function page() {
  TestBed.configureTestingModule({ providers: [{ provide: API, useValue: { author: async () => ({ spells: [] }) } }] });
  return TestBed.createComponent(Spells).componentInstance;
}

describe('the spell editor, in turns', () => {
  it('reads an effect of 12 seconds as 3 turns', () => {
    const spells = page();
    spells.draft.set({ key: 'x', label: 'X', description: '', color: 'red', level: 1, effects: [{ effect: 'core:effect/slow', duration: 12 }] });
    expect(spells.turnsOf(spells.draft().effects[0])).toBe(3);
  });

  it('keeps seconds in the row when the turns are typed', () => {
    const spells = page();
    spells.draft.set({ key: 'x', label: 'X', description: '', color: 'red', level: 1, effects: [{ effect: 'core:effect/slow', duration: 12 }] });
    spells.setEffectTurns(0, 4);
    expect(spells.draft().effects[0].duration).toBe(20);
    spells.setEffectTurns(0, 0);
    expect(spells.draft().effects[0].duration).toBeUndefined();
  });
});
