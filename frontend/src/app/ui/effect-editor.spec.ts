// The shared spell parts (FE_S28_11): rw-effect-editor, rw-cost-card, and rw-spell-row, used by the
// spellbook page, the play sheet's spell list, and the spell editor alike.
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { CostCard, costOf } from './cost-card';
import { EFFECT_FIELD, EffectEditor, effectTurns, newEffect, withTurns, type AppliedEffect } from './effect-editor';
import { SpellRow } from './spell-row';

/** The input or select of a labelled field, by the words of its label. */
export function fieldOf(root: HTMLElement, label: string): HTMLInputElement | HTMLSelectElement {
  const found = Array.from(root.querySelectorAll('label.field')).find((one) => one.querySelector('.form-label')?.textContent?.trim() === label);
  if (!found) throw new Error(`no field labelled ${label}`);
  return found.querySelector('input, select') as HTMLInputElement | HTMLSelectElement;
}

const FIRE: AppliedEffect = { effect: 'core:effect/damage_fire', magnitude: 2, duration: 12, target: 'ranged', save: { ability: 'agi' } };

function editor(effect: AppliedEffect = FIRE, number = 1) {
  const fixture = TestBed.createComponent(EffectEditor);
  fixture.componentRef.setInput('number', number);
  fixture.componentRef.setInput('effect', effect);
  const changes: AppliedEffect[] = [];
  let removed = 0;
  fixture.componentInstance.effect.subscribe((next) => changes.push(next));
  fixture.componentInstance.remove.subscribe(() => removed++);
  fixture.detectChanges();
  return { fixture, editor: fixture.componentInstance, element: fixture.nativeElement as HTMLElement, changes, removed: () => removed };
}

@Component({
  imports: [SpellRow],
  template: `<rw-spell-row spell="fire_bolt" label="Fire Bolt" color="red" [mana]="mana"><button type="button" data-cast>Cast</button></rw-spell-row>`,
})
class RowHost {
  mana: number | null = 6;
}

describe('the shared spell parts (FE_S28_11)', () => {
  it('reads an effect\'s duration in turns, 0 when it has none', () => {
    expect(effectTurns(FIRE)).toBe(3);
    expect(effectTurns({ effect: 'core:effect/heal' })).toBe(0);
  });

  it('writes turns back as seconds and keeps every other field', () => {
    expect(withTurns(FIRE, 4)).toEqual({ ...FIRE, duration: 20 });
  });

  it('drops the duration for 0 turns', () => {
    expect('duration' in withTurns(FIRE, 0)).toBe(false);
  });

  it('makes a new effect from a pool ref', () => {
    expect(newEffect('core:effect/damage_fire')).toEqual({ effect: 'core:effect/damage_fire', magnitude: 1, target: 'ranged' });
  });

  it('shows one fieldset with the effect, magnitude, duration, target, radius, and a remove button', () => {
    const { element } = editor(FIRE, 2);
    expect(element.querySelectorAll('fieldset[data-effect-editor]').length).toBe(1);
    expect(Array.from(element.querySelectorAll('.form-label')).map((one) => one.textContent!.trim())).toEqual(['effect 2', 'magnitude', 'duration (turns)', 'target', 'radius']);
    expect(fieldOf(element, 'effect 2').value).toBe('core:effect/damage_fire');
    expect(fieldOf(element, 'duration (turns)').value).toBe('3');
    expect(element.querySelector('[data-remove-effect]')!.textContent).toContain('Remove effect');
  });

  it('sets one field to a new object and keeps the rest', () => {
    const given = { ...FIRE };
    const { editor: part, changes } = editor(given);
    part.set(EFFECT_FIELD.Magnitude, 8);
    expect(changes.at(-1)).toEqual({ ...FIRE, magnitude: 8 });
    expect(changes.at(-1)).not.toBe(given);
    expect(given.magnitude).toBe(2);
  });

  it('sets the duration from turns, by call and by typing', () => {
    const { fixture, editor: part, element, changes } = editor();
    part.setTurns(3);
    expect(changes.at(-1)!.duration).toBe(15);
    fixture.detectChanges();
    const duration = fieldOf(element, 'duration (turns)') as HTMLInputElement;
    duration.value = '4';
    duration.dispatchEvent(new Event('input'));
    expect(changes.at(-1)!.duration).toBe(20);
  });

  it('asks to be removed once per click', () => {
    const { element, removed } = editor();
    element.querySelector<HTMLButtonElement>('[data-remove-effect]')!.click();
    expect(removed()).toBe(1);
  });

  it('keeps only the three numbers of a cost', () => {
    expect(costOf({ mana: 6, cast_threshold: 40, craft_threshold: 30, valid: true, rejected: [] })).toEqual({ mana: 6, cast_threshold: 40, craft_threshold: 30 });
  });

  it('has no cost for no answer, a missing mana, or not an object', () => {
    expect(costOf(null)).toBeNull();
    expect(costOf({ mana: null, cast_threshold: 40, craft_threshold: 30 })).toBeNull();
    expect(costOf('x')).toBeNull();
  });

  it('shows a cost as a record, and says so when there is none', () => {
    const fixture = TestBed.createComponent(CostCard);
    fixture.componentRef.setInput('cost', { mana: 6, cast_threshold: 40, craft_threshold: 30 });
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.querySelector('rw-card')!.textContent).toContain('Cost');
    expect(element.querySelector('rw-record')!.textContent).toContain('6');
    expect(element.querySelector('[data-no-cost]')).toBeNull();
    fixture.componentRef.setInput('cost', null);
    fixture.detectChanges();
    expect(element.querySelector('rw-record')).toBeNull();
    expect(element.querySelector('[data-no-cost]')!.textContent).toContain('No cost');
  });

  it('shows a spell row with its label, color, mana, and the action given to it', () => {
    const fixture = TestBed.createComponent(RowHost);
    fixture.detectChanges();
    const row = (fixture.nativeElement as HTMLElement).querySelector('rw-spell-row[data-spell-row][role="listitem"][data-spell="fire_bolt"]')!;
    expect(row.querySelector('.label')!.textContent!.trim()).toBe('Fire Bolt');
    expect(row.querySelector('[data-color="red"]')).not.toBeNull();
    expect(row.querySelector('[data-mana]')!.textContent!.replace(/\s+/g, ' ').trim()).toBe('6 MP');
    expect(row.querySelector('button[data-cast]')!.textContent).toBe('Cast');
  });
});
