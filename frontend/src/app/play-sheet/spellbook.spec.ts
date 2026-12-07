// The spellbook (FE_S28_04): the steps it emits for casting, learning, researching, and crafting,
// with the skill value read from the core.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API, type SessionStep } from '../api';
import { Spellbook } from './spellbook';

const actor = { attributes: { int: 5, lck: 5 }, level: 1, skills: {}, spells: ['fire_bolt'], known_effects: ['damage_fire'], flags: ['prone'], perks: { quick: 1 }, inventory: [{ id: 1, base: 'core:gear/ash', added_effects: [], quantity: 1 }] };

describe('the spellbook', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [{ provide: API, useValue: {
        catalog: async ({ collection }: { collection: string }) => ({ rows: collection === 'spells'
          ? [{ ref: 'core:spell/fire_bolt', row: { label: 'Fire Bolt', color: 'red' } }, { ref: 'core:spell/mend_wounds', row: { label: 'Mend Wounds', color: 'green' } }]
          : [{ ref: 'core:effect/damage_fire', row: { label: 'Damage Fire', color: 'red' } }, { ref: 'core:effect/damage_frost', row: { label: 'Damage Frost', color: 'blue' } }] }),
        readSkill: async (_actor: unknown, key: string) => (key === 'red_magic' ? 15 : 12),
      } }],
    });
  });

  async function opened() {
    const fixture = TestBed.createComponent(Spellbook);
    fixture.componentRef.setInput('actor', actor);
    const steps: SessionStep[] = [];
    fixture.componentInstance.act.subscribe((step) => steps.push(step));
    await fixture.componentInstance.ready;
    fixture.detectChanges();
    return { book: fixture.componentInstance, steps };
  }

  it('offers the known spells to cast and the others to learn', async () => {
    const { book } = await opened();
    expect(book.known().map((option) => option.value)).toEqual(['fire_bolt']);
    expect(book.unknown().map((option) => option.value)).toEqual(['mend_wounds']);
  });

  it('casts with the typed roll, the core\'s skill value, and what the actor holds', async () => {
    const { book, steps } = await opened();
    book.roll.set(7);
    await book.cast();
    expect(steps).toEqual([{ command: 'casting', input: { spell: 'fire_bolt', roll: 7, caster: { skills: { red_magic: 15 }, flags: ['prone'], perks: ['core:feature/quick'], reagents: ['core:gear/ash'], armor: 'none', shield: 'none' } } }]);
  });

  it('learns a spell, researches an effect, and checks a crafted one', async () => {
    const { book, steps } = await opened();
    book.learn();
    book.effect.set('core:effect/damage_frost');
    book.roll.set(20);
    await book.research();
    book.effect.set('core:effect/damage_fire');
    book.magnitude.set(8);
    book.add();
    await book.craft();
    expect(steps.map((step) => step.input)).toEqual([
      { operation: 'learn', spell: 'mend_wounds', caster: {} },
      { operation: 'research', effect: 'core:effect/damage_frost', roll: 20, caster: { known: ['core:effect/damage_fire'], skills: { blue_magic: 12 }, attributes: actor.attributes } },
      { operation: 'craft', spell: { color: 'red', effects: [{ effect: 'core:effect/damage_fire', magnitude: 8, target: 'ranged' }] }, caster: { known: ['core:effect/damage_fire'], skills: { red_magic: 15 }, attributes: actor.attributes } },
    ]);
  });
});
