// The play sheet's spell list (FE_S28_11): one row per known spell with the core's mana cost and a
// Cast button, one roll and one armor and shield for all of them, and a link to the spellbook page.
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API, type SessionStep, type StoredActor } from '../api';
import { routes } from '../app.routes';
import { SAVE_STORE, Saves, memoryStore } from '../saves';
import { Spellbook, casterSkills, manaByKey } from './spellbook';
import { SpellbookPage } from './spellbook-page';

const SPELLS = [
  { ref: 'core:spell/fire_bolt', row: { key: 'fire_bolt', label: 'Fire Bolt', color: 'red' } },
  { ref: 'core:spell/mend_wounds', row: { key: 'mend_wounds', label: 'Mend Wounds', color: 'green' } },
  { ref: 'core:spell/ice_lance', row: { key: 'ice_lance', label: 'Ice Lance', color: 'blue' } },
];
const EFFECTS = [
  { ref: 'core:effect/damage_fire', row: { key: 'damage_fire', label: 'Damage Fire', color: 'red' } },
  { ref: 'core:effect/damage_frost', row: { key: 'damage_frost', label: 'Damage Frost', color: 'blue' } },
];
const MANA: Record<string, number> = { fire_bolt: 6, mend_wounds: 9, ice_lance: 4 };

export const ACTOR = {
  attributes: { int: 5, lck: 5 }, level: 1, skills: {}, spells: ['fire_bolt', 'mend_wounds', 'ice_lance'], known_effects: ['damage_fire'],
  flags: ['prone'], perks: { quick: 1 }, inventory: [{ id: 1, base: 'core:gear/ash', added_effects: [], quantity: 1 }],
};

export const calls: { method: string; input: unknown }[] = [];
export let failSkill = false;
export const setFailSkill = (fail: boolean) => (failSkill = fail);

export const fakeApi = {
  catalog: async (input: { collection: string }) => {
    calls.push({ method: 'catalog', input });
    return { rows: input.collection === 'spells' ? SPELLS : EFFECTS };
  },
  author: async (input: { spells?: { key: string }[] }) => {
    calls.push({ method: 'author', input });
    return { spells: (input.spells ?? []).map((spell) => ({ key: spell.key, row: spell, problems: [], warnings: [], cost: { mana: MANA[spell.key], cast_threshold: 40, craft_threshold: 30 } })) };
  },
  readSkill: async (_actor: unknown, key: string) => {
    if (failSkill) throw new Error('the core is not answering');
    return key === 'red_magic' ? 15 : 12;
  },
};

describe('the play sheet\'s spell list (FE_S28_11)', () => {
  beforeEach(() => {
    calls.length = 0;
    failSkill = false;
    TestBed.configureTestingModule({ providers: [provideRouter(routes), { provide: API, useValue: fakeApi }] });
  });

  async function opened(actor: unknown = ACTOR, linked = true) {
    const fixture = TestBed.createComponent(Spellbook);
    fixture.componentRef.setInput('actor', actor);
    fixture.componentRef.setInput('linked', linked);
    const steps: SessionStep[] = [];
    fixture.componentInstance.act.subscribe((step) => steps.push(step));
    await fixture.componentInstance.ready;
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, book: fixture.componentInstance, element: fixture.nativeElement as HTMLElement, steps };
  }

  it('reads each spell\'s mana from an author check, null when it has none', () => {
    expect(manaByKey({ spells: [{ key: 'fire_bolt', cost: { mana: 6 } }, { key: 'ice_lance', cost: null }] } as never)).toEqual({ fire_bolt: 6, ice_lance: null });
    expect(manaByKey(null)).toEqual({});
  });

  it('adds the color\'s magic skill from the core to the written skills', async () => {
    const actor = { ...ACTOR, skills: { blades: 30 } } as unknown as StoredActor;
    expect(await casterSkills(fakeApi as never, actor, 'red')).toEqual({ blades: 30, red_magic: 15 });
    expect(await casterSkills(fakeApi as never, actor, '')).toEqual({ blades: 30 });
  });

  it('shows one row per known spell with its label, color, the core\'s mana, and a Cast button', async () => {
    const { element, book } = await opened();
    expect(calls.filter((call) => call.method === 'author').length).toBe(1);
    expect(book.rows().map((row) => [row.key, row.mana])).toEqual([['fire_bolt', 6], ['mend_wounds', 9], ['ice_lance', 4]]);
    const rows = Array.from(element.querySelectorAll('rw-spell-row'));
    expect(rows.map((row) => row.getAttribute('data-spell'))).toEqual(['fire_bolt', 'mend_wounds', 'ice_lance']);
    expect(rows[0].querySelector('.label')!.textContent!.trim()).toBe('Fire Bolt');
    expect(rows[2].querySelector('[data-color="blue"]')).not.toBeNull();
    expect(rows[1].querySelector('[data-mana]')!.textContent).toContain('9');
    for (const row of rows) expect(row.querySelector('button[data-cast]')!.textContent!.trim()).toBe('Cast');
  });

  it('casts a row\'s spell with the one roll, the armor and shield, the core\'s skill, and what the actor holds', async () => {
    const { fixture, book, element, steps } = await opened();
    book.roll.set(7);
    element.querySelector<HTMLButtonElement>('rw-spell-row[data-spell="fire_bolt"] button[data-cast]')!.click();
    await fixture.whenStable();
    expect(steps.at(-1)).toEqual({ command: 'casting', input: { spell: 'fire_bolt', roll: 7, caster: {
      skills: { red_magic: 15 }, flags: ['prone'], perks: ['core:feature/quick'], reagents: ['core:gear/ash'], armor: 'none', shield: 'none' } } });
    book.armor.set('light');
    book.shield.set('buckler');
    await book.cast('ice_lance');
    expect(steps.at(-1)!.input).toMatchObject({ spell: 'ice_lance', caster: { skills: { blue_magic: 12 }, armor: 'light', shield: 'buckler' } });
  });

  it('holds one d100 field and no learn, research, or craft control', async () => {
    const { element } = await opened();
    expect(element.querySelectorAll('rw-spell-row').length).toBe(3);
    const labels = Array.from(element.querySelectorAll('.form-label')).map((one) => one.textContent!.trim());
    expect(labels.filter((label) => label === 'd100').length).toBe(1);
    expect(labels).not.toContain('spell to learn');
    const buttons = Array.from(element.querySelectorAll('button')).map((one) => one.textContent!.trim());
    for (const word of ['Learn', 'Research', 'Check the spell']) expect(buttons).not.toContain(word);
  });

  it('says so when the character knows no spell', async () => {
    const { element } = await opened({ ...ACTOR, spells: [] });
    expect(element.querySelector('[data-no-spells]')!.textContent).toContain('No spell known yet.');
    expect(element.querySelectorAll('rw-spell-row').length).toBe(0);
  });

  it('links to the spellbook page, unless told not to', async () => {
    const { element } = await opened();
    const link = element.querySelector<HTMLAnchorElement>('a[data-spellbook-link]')!;
    expect(link.getAttribute('href')).toContain('/play/spellbook');
    expect(link.textContent).toContain('Open the spellbook');
    const unlinked = await opened(ACTOR, false);
    expect(unlinked.element.querySelector('a[data-spellbook-link]')).toBeNull();
  });
});

describe('the spellbook page (FE_S28_11)', () => {
  const sent: { session: unknown; step: SessionStep }[] = [];
  let refuse = false;
  const pageApi = {
    ...fakeApi,
    step: async (session: unknown, step: SessionStep) => {
      sent.push({ session, step });
      if (refuse) throw new Error('the spell is not known');
      return { session: { ...(session as object), log: [step] }, result: { outcome: 'learned', mana: 6, cast_threshold: 40, craft_threshold: 30, duration: 12 } };
    },
  };

  beforeEach(() => {
    sent.length = 0;
    refuse = false;
    calls.length = 0;
    TestBed.configureTestingModule({ providers: [provideRouter(routes), { provide: API, useValue: pageApi }, { provide: SAVE_STORE, useValue: memoryStore() }] });
  });

  async function page(withGame = true, actor: unknown = { ...ACTOR, spells: ['fire_bolt'] }) {
    if (withGame) {
      const saves = TestBed.inject(Saves);
      saves.current.set(await saves.begin('Mara', { rules_version: 'test', ruleset: { modules: [] }, start: {}, log: [], actor } as never));
    }
    const fixture = TestBed.createComponent(SpellbookPage);
    fixture.detectChanges();
    await fixture.componentInstance.ready;
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, book: fixture.componentInstance, element: fixture.nativeElement as HTMLElement };
  }

  it('points to character creation with no game, and shows no spellbook', async () => {
    const { element } = await page(false);
    expect(element.textContent).toContain('No game in play yet.');
    expect(element.querySelector('a[href*="/play/character_creation"]')).not.toBeNull();
    expect(element.querySelector('rw-spellbook')).toBeNull();
  });

  it('offers the spells not known to learn, learns one as a session step, and saves it', async () => {
    const { fixture, book, element } = await page();
    expect(book.unknown().map((option) => option.value)).toEqual(['mend_wounds', 'ice_lance']);
    expect(book.pickedNew()).toBe('mend_wounds');
    await book.learn();
    fixture.detectChanges();
    expect(sent.at(-1)!.step).toEqual({ command: 'spellcraft', input: { operation: 'learn', spell: 'mend_wounds', caster: {} } });
    expect((TestBed.inject(Saves).current()!.session as { log: unknown[] }).log).toEqual([sent.at(-1)!.step]);
    expect(book.result()).toMatchObject({ outcome: 'learned' });
    expect(element.textContent).toContain('learned');
  });

  it('researches an effect with the roll, the known effects, and the color\'s skill', async () => {
    const { book } = await page();
    book.effect.set('core:effect/damage_frost');
    book.roll.set(20);
    await book.research();
    expect(sent.at(-1)!.step).toEqual({ command: 'spellcraft', input: { operation: 'research', effect: 'core:effect/damage_frost', roll: 20,
      caster: { known: ['core:effect/damage_fire'], skills: { blue_magic: 12 }, attributes: ACTOR.attributes } } });
  });

  it('crafts a recipe with every field of its effects kept', async () => {
    const { book } = await page();
    book.picked.set('core:effect/damage_fire');
    book.addEffect();
    book.setEffect(0, { effect: 'core:effect/damage_fire', magnitude: 8, target: 'ranged', duration: 10, radius: 2 });
    await book.craft();
    expect(sent.at(-1)!.step).toEqual({ command: 'spellcraft', input: { operation: 'craft',
      spell: { color: 'red', effects: [{ effect: 'core:effect/damage_fire', magnitude: 8, target: 'ranged', duration: 10, radius: 2 }] },
      caster: { known: ['core:effect/damage_fire'], skills: { red_magic: 15 }, attributes: ACTOR.attributes } } });
  });

  it('shows the craft\'s cost, and clears it with the recipe', async () => {
    const { fixture, book, element } = await page();
    book.picked.set('core:effect/damage_fire');
    book.addEffect();
    await book.craft();
    fixture.detectChanges();
    expect(book.cost()).toEqual({ mana: 6, cast_threshold: 40, craft_threshold: 30 });
    expect(element.querySelector('rw-cost-card rw-record')).not.toBeNull();
    book.clear();
    fixture.detectChanges();
    expect(book.recipe()).toEqual([]);
    expect(book.cost()).toBeNull();
    expect(element.querySelector('rw-cost-card [data-no-cost]')).not.toBeNull();
  });

  it('shows one effect editor per recipe entry, and its remove button removes it', async () => {
    const { fixture, book, element } = await page();
    book.picked.set('core:effect/damage_fire');
    book.addEffect();
    book.picked.set('core:effect/damage_frost');
    book.addEffect();
    fixture.detectChanges();
    expect(element.querySelectorAll('rw-effect-editor').length).toBe(2);
    element.querySelectorAll<HTMLButtonElement>('rw-effect-editor [data-remove-effect]')[0].click();
    fixture.detectChanges();
    expect(book.recipe().map((effect) => effect.effect)).toEqual(['core:effect/damage_frost']);
    expect(element.querySelectorAll('rw-effect-editor').length).toBe(1);
  });
});
