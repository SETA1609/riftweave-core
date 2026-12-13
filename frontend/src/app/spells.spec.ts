// The spell editor (FE_S25_11, FE_S28_11): the shared effect editor and cost card, seconds kept in
// the row while the editor shows turns.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { API } from './api';
import { Spells } from './spells';
import { withTurns } from './ui/effect-editor';

function opened() {
  TestBed.configureTestingModule({ providers: [{ provide: API, useValue: { author: async () => ({ spells: [] }), catalog: async () => ({ rows: [] }) } }] });
  const fixture = TestBed.createComponent(Spells);
  fixture.detectChanges();
  return { fixture, spells: fixture.componentInstance, element: fixture.nativeElement as HTMLElement };
}

const SLOW = { effect: 'core:effect/slow', duration: 12 };

describe('the spell editor', () => {
  it('shows one shared effect editor per effect and the shared cost card', () => {
    const { fixture, spells, element } = opened();
    spells.draft.set({ key: 'x', label: 'X', description: '', color: 'red', level: 1, effects: [SLOW, { effect: 'core:effect/heal', magnitude: 2 }] });
    fixture.detectChanges();
    expect(element.querySelectorAll('rw-effect-editor').length).toBe(2);
    expect(element.querySelector('rw-cost-card')).not.toBeNull();
  });

  it('keeps seconds in the row when an effect is set in turns', () => {
    const { spells } = opened();
    spells.draft.set({ key: 'x', label: 'X', description: '', color: 'red', level: 1, effects: [SLOW] });
    spells.setEffect(0, withTurns(spells.draft().effects[0], 4));
    expect(spells.draft().effects[0].duration).toBe(20);
    spells.setEffect(0, withTurns(spells.draft().effects[0], 0));
    expect(spells.draft().effects[0].duration).toBeUndefined();
  });

  it('reads its cost through costOf, none without a check', () => {
    const { spells } = opened();
    expect(spells.cost()).toBeNull();
    spells.checked.set({ key: 'x', row: {}, problems: [], warnings: [], cost: { mana: 6, cast_threshold: 40, craft_threshold: 30, valid: true } } as never);
    expect(spells.cost()).toEqual({ mana: 6, cast_threshold: 40, craft_threshold: 30 });
  });
});
