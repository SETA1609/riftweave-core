// The play sheet (FE_S28_02): the pools of the game in play against the core's maxima, and rest and
// consume sent as session steps that are saved.
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { SAVE_STORE, Saves, memoryStore } from '../saves';
import { inTurns } from '../turns';
import { PlaySheet, consumeStep, restStep } from './play-sheet';

const actor = {
  attributes: { end: 6 }, level: 1, skills: {},
  resources: { hp: 20, mp: 10, sp: 3, ap: 0 },
  conditions: [{ key: 'poisoned', stacks: 1 }, { key: 'prone', stacks: 1 }],
  equipped: { main_hand: 1 }, inventory: [{ id: 1, base: 'core:weapon/shortsword', added_effects: [], quantity: 1 }],
};
const session = { rules_version: 'test', ruleset: { modules: [] }, start: actor, log: [], actor };

describe('the steps of the play sheet', () => {
  it('send a condition only when its duration is known, and a meal only when one is picked', () => {
    expect(restStep('long_rest', { poisoned: 'turns', prone: '' }, '')).toEqual({ command: 'rest', input: { occasion: 'long_rest', conditions: [{ key: 'poisoned', duration: 'turns' }] } });
    expect(restStep('short_rest', {}, 'bread')).toEqual({ command: 'rest', input: { occasion: 'short_rest', meal: 'bread' } });
  });

  it('use an item, then let the given turns pass', () => {
    expect(consumeStep('potion_minor_healing', 0)).toEqual({ command: 'consume', input: { events: [{ item: 'potion_minor_healing' }] } });
    expect(consumeStep('bread', 6)).toEqual({ command: 'consume', input: { events: [{ item: 'bread' }, { turns: 6 }] } });
  });
});

describe('turns only', () => {
  it('shows an effect\'s time left in turns, whatever its depth', () => {
    expect(inTurns({ ticks: [{ pool: 'hp', seconds_left: 12 }], modifiers: [{ seconds_left: 5 }], hp: 3 })).toEqual({ ticks: [{ pool: 'hp', turns_left: 3 }], modifiers: [{ turns_left: 1 }], hp: 3 });
  });
});

describe('the play sheet', () => {
  const sent: { command: string; input: unknown }[] = [];
  let refuse = '';
  const api = {
    catalog: async () => ({ rows: [{ ref: 'core:consumable/bread', row: { label: 'Bread', type: 'food' } }, { ref: 'core:consumable/potion_minor_healing', row: { label: 'Potion', type: 'potion' } }] }),
    step: async (before: typeof session, step: { command: string; input: unknown }) => {
      sent.push(step);
      if (refuse) throw new Error(refuse);
      const result = step.command === 'derived' ? { hp: 59, mp: 46, sp: 57, ap: 4 } : { hp: 59, mp: 46, stamina: 57, ap: 4 };
      return { session: { ...before, log: [...before.log, step] }, result };
    },
  };

  beforeEach(() => {
    sent.length = 0;
    refuse = '';
    TestBed.configureTestingModule({ providers: [provideRouter([]), { provide: API, useValue: api }, { provide: SAVE_STORE, useValue: memoryStore() }] });
  });

  async function opened() {
    const saves = TestBed.inject(Saves);
    await saves.begin('Mara', structuredClone(session) as never);
    const fixture = TestBed.createComponent(PlaySheet);
    await fixture.componentInstance.ready;
    await fixture.whenStable();
    return { fixture, saves, page: fixture.componentInstance, element: fixture.nativeElement as HTMLElement };
  }

  it('shows each pool against the core\'s maximum, without saving the derived step', async () => {
    const { element, saves } = await opened();
    expect(element.querySelector('[data-pool="hp"]')!.textContent).toContain('20 / 59');
    expect(element.querySelector('[data-pool="sp"]')).toBeNull();
    expect(element.querySelector('[data-pool="mp"]')!.textContent).toContain('10 / 46');
    expect(element.querySelector('[data-pool="hp"]')!.getAttribute('data-tone')).toBe('health');
    expect(saves.current()!.session.log).toHaveLength(0);
    expect(element.textContent).toContain('shortsword');
  });

  it('saves a rest as a step and offers only food as a meal', async () => {
    const { page, saves } = await opened();
    expect(page.meals().map((option) => option.value)).toEqual(['', 'bread']);
    await page.rest();
    expect(saves.current()!.session.log.map((step) => step.command)).toEqual(['rest']);
  });

  it('shows the core\'s refusal and saves nothing', async () => {
    const { page, saves, fixture, element } = await opened();
    refuse = 'no such item';
    await page.use();
    await fixture.whenStable();
    expect(element.textContent).toContain('no such item');
    expect(saves.current()!.session.log).toHaveLength(0);
  });

  it('shows the held templates and sends a remove as a character_template step that is saved', async () => {
    const saves = TestBed.inject(Saves);
    const held = { ...structuredClone(session), actor: { ...actor, templates: [{ template: 'core:template/revenant', how: 'outside_rules' }] } };
    await saves.begin('Mara', held as never);
    const fixture = TestBed.createComponent(PlaySheet);
    await fixture.componentInstance.ready;
    await fixture.whenStable();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.querySelector('rw-templates-panel li.held-template .template-name')!.textContent).toContain('Revenant');
    (element.querySelector('rw-templates-panel button.remove') as HTMLButtonElement).click();
    await fixture.whenStable();
    expect(sent.filter((step) => step.command === 'character_template')).toEqual([{ command: 'character_template', input: { operation: 'remove', template: 'core:template/revenant' } }]);
    expect(saves.current()!.session.log.map((step) => step.command)).toEqual(['character_template']);
  });

  it('points to character creation with no game in play', async () => {
    const fixture = TestBed.createComponent(PlaySheet);
    await fixture.componentInstance.ready;
    await fixture.whenStable();
    expect((fixture.nativeElement as HTMLElement).querySelector('a')!.getAttribute('href')).toBe('/play/character_creation');
  });
});
