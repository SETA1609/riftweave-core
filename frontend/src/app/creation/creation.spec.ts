// The creation flow (FE_S25_05, creation.md): the core's flow and check drive the page.
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { CHARACTER_STORE, memoryCharacterStore, type CharacterStore } from '../characters';
import { SAVE_STORE, memoryStore } from '../saves';
import { ask } from '../unsaved-work-guard';
import { Creation } from './creation';

const FLOW = [
  { step: 'name', group: 'who', fields: ['name'] },
  { step: 'sex', group: 'who', fields: ['sex'] },
  { step: 'race', group: 'origin', fields: ['race'] },
  { step: 'review', group: 'review', fields: [] },
];

type Draft = { name?: string; sex?: string; race?: string; points?: Record<string, number> };

/** A core that wants a name, a sex, and a race. */
function check(draft: Draft) {
  const done: Record<string, boolean> = { name: !!draft.name, sex: !!draft.sex, race: !!draft.race };
  done['review'] = done['name'] && done['sex'] && done['race'];
  const steps = FLOW.map(({ step }) => ({ step, status: done[step] ? 'done' : 'todo', messages: done[step] || step === 'review' ? [] : [`${step} is needed`] }));
  return { complete: done['review'], problems: [], steps, next: steps.find((one) => one.status !== 'done')?.step ?? null, points_left: 10, attributes: { str: 6 + (draft.points?.['str'] ?? 0) }, skills: {}, derived: { hp: 20, sp: 5, toxicity_limit: 40 } };
}

const RULES = {
  creation: { attribute_start: 4, attribute_min: 1, attribute_max: 10, attribute_points: 10, creation_perks_max: 2, tag_skills: 3, starting_perks: 0, sexes: [{ key: 'female', label: 'Female' }] },
  flow: FLOW, abilities: ['str'], races: [], backgrounds: [], creation_perks: [], skills: [],
};

describe('the creation flow', () => {
  let store: CharacterStore;

  beforeEach(() => {
    store = memoryCharacterStore();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: CHARACTER_STORE, useValue: store },
        { provide: SAVE_STORE, useValue: memoryStore() },
        { provide: API, useValue: {
          creation: async (input: { operation: string; draft?: Draft }) =>
            input.operation === 'rules' ? RULES : input.operation === 'check' ? check(input.draft!) : { name: input.draft!.name, actor: { level: 1 } },
          catalog: async () => ({ rows: [] }),
          startSession: async (actor: unknown) => ({ ruleset: { modules: [] }, start: actor, log: [], actor }),
        } },
      ],
    });
  });

  async function opened() {
    const fixture = TestBed.createComponent(Creation);
    await fixture.componentInstance.ready;
    return fixture.componentInstance;
  }

  it('opens the first step and holds Next while a shown step has problems', async () => {
    const page = await opened();
    expect(page.open()).toBe('name');
    expect(page.canNext()).toBe(false);
    await page.change({ name: 'Brunna' });
    await page.change({ sex: 'female' });
    expect(page.canNext()).toBe(true);
    page.next();
    expect(page.open()).toBe('race');
    page.previous();
    expect(page.open()).not.toBe('race');
  });

  it('keeps the draft and the open step, so a new page resumes them', async () => {
    const page = await opened();
    await page.change({ name: 'Brunna' });
    await page.change({ sex: 'female' });
    page.next();
    await page.saved;
    const again = await opened();
    expect([again.draft().name, again.open()]).toEqual(['Brunna', 'race']);
  });

  it('saves the finished character to the list and drops the draft', async () => {
    const page = await opened();
    for (const change of [{ name: 'Brunna' }, { sex: 'female' }, { race: 'core:race/hill_dwarf' }]) await page.change(change);
    await page.finish();
    expect((await store.all()).map((saved) => saved.character.name)).toEqual(['Brunna']);
    expect(await store.draft()).toBeUndefined();
    expect(page.finished()?.name).toBe('Brunna');
  });

  it('asks before dropping the draft', async () => {
    const page = await opened();
    await page.change({ name: 'Brunna' });
    ask.confirm = () => false;
    await page.discard();
    expect(page.draft().name).toBe('Brunna');
    ask.confirm = () => true;
    await page.discard();
    expect([page.draft().name, await store.draft()]).toEqual([undefined, undefined]);
  });

  it('shows an attribute as the sheet has it, with the race and traits, while the limits read the base', async () => {
    const page = await opened();
    await page.spend('str', 2);
    expect(page.base('str')).toBe(6);
    expect(page.total('str')).toBe(8);
  });

  it('draws a tab per group on a wide screen and one per step on a phone', async () => {
    const page = await opened();
    page.wide.set(true);
    expect(page.progress().map((one) => one.key)).toEqual(['name', 'race', 'review']);
    await page.change({ name: 'Brunna' });
    await page.change({ sex: 'female' });
    expect(page.progress()[0].status).toBe('done');
    expect(page.railOpen()).toBe('name');
    page.wide.set(false);
    expect(page.progress().map((one) => one.key)).toEqual(['name', 'sex', 'race', 'review']);
  });

  it('shows the derived stats a table plays, under their abbreviations and without stamina', async () => {
    const page = await opened();
    expect(Object.keys(page.derivedLabels())).toEqual(['HP', 'tox limit']);
  });

  it('makes the new character the profile when the player plays as it (FE_S25_07)', async () => {
    const page = await opened();
    await page.change({ name: 'Brunna' });
    await page.change({ sex: 'female' });
    await page.change({ race: 'core:race/human' });
    await page.finish();
    await page.play();
    expect((await store.profile())?.character_id).toBe(page.finished()!.character.id);
  });
});
