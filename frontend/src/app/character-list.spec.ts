// The roster (FE_S25_06): the character list with race and background on its cards, the filters
// and the sort, the profile mark, and a delete that asks first. The core is a stand-in; the store is the memory store.
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from './api';
import { CHARACTER_STORE, Characters, memoryCharacterStore, type CharacterStore } from './characters';
import { CharacterList } from './character-list';

const derived = { hp: 30, mp: 8, ap: 4, initiative: 3 };
const api = { derived: async () => derived, print: async () => ({ html: '' }) };

const MIRA = { name: 'Mira Vell', level: 3, race: 'core:race/elf', background: 'core:background/scholar' };
const BRAN = { name: 'Bran', level: 7, race: 'core:race/dwarf', background: 'core:background/smith' };
const KAEL = { name: 'Kaelen', level: 5, race: 'core:race/elf', background: 'core:background/smith' };

let store: CharacterStore;
let characters: Characters;

async function seed(...rows: (typeof MIRA)[]): Promise<void> {
  for (const row of rows) {
    await characters.create(row.name, { level: row.level, race: row.race, background: row.background, attributes: { str: 5, end: 5, agi: 5, int: 5 }, skills: {}, tags: [] } as never);
  }
}

async function page() {
  const fixture = TestBed.createComponent(CharacterList);
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
  return { fixture, element: fixture.nativeElement as HTMLElement, list: fixture.componentInstance };
}

async function settle(fixture: { detectChanges(): void; whenStable(): Promise<unknown> }): Promise<void> {
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
}

const cards = (element: HTMLElement) => [...element.querySelectorAll('rw-entity-card')] as HTMLElement[];
const cardNames = (element: HTMLElement) => cards(element).map((card) => card.querySelector('button.toggle')!.textContent!.trim());
const button = (root: ParentNode, label: RegExp) => [...root.querySelectorAll('button')].find((candidate) => label.test(candidate.textContent ?? '')) as HTMLButtonElement | undefined;

/** The input or select of the field with this label. */
function field(element: HTMLElement, label: string): HTMLInputElement | HTMLSelectElement {
  const found = [...element.querySelectorAll('label.field')].find((candidate) => candidate.querySelector('.form-label')?.textContent?.trim() === label);
  if (!found) throw new Error(`no field labelled ${label}`);
  return found.querySelector('input, select') as HTMLInputElement | HTMLSelectElement;
}

function type(control: HTMLInputElement, value: string): void {
  control.value = value;
  control.dispatchEvent(new Event('input'));
}

function choose(control: HTMLSelectElement, label: string): void {
  const option = [...control.options].find((candidate) => candidate.textContent?.trim() === label);
  if (!option) throw new Error(`no option ${label} in ${[...control.options].map((o) => o.textContent).join(', ')}`);
  control.value = option.value;
  control.dispatchEvent(new Event('change'));
}

beforeEach(() => {
  store = memoryCharacterStore();
  TestBed.configureTestingModule({ providers: [provideRouter([]), { provide: API, useValue: api }, { provide: CHARACTER_STORE, useValue: store }] });
  characters = TestBed.inject(Characters);
});

describe('the roster cards', () => {
  it('show the name, the level, the race and the background of each saved character', async () => {
    await seed(MIRA, BRAN);
    const { element } = await page();
    const mira = cards(element).find((card) => card.textContent!.includes('Mira Vell'))!;
    expect(mira.textContent).toContain('Elf');
    expect(mira.textContent).toContain('Scholar');
    expect(mira.querySelector('.race')!.textContent!.trim()).toBe('Elf');
    expect(mira.querySelector('.background')!.textContent!.trim()).toBe('Scholar');
    expect(cardNames(element)).toEqual(['Bran', 'Mira Vell']);
  });

  it('say how many show of how many are saved', async () => {
    await seed(MIRA, BRAN, KAEL);
    const { element } = await page();
    expect(element.querySelector('.count')!.textContent).toContain('Showing 3 of 3');
  });

  it('link to the creation flow as "New character", with characters or without', async () => {
    const empty = await page();
    const link = empty.element.querySelector('a.new-character') as HTMLAnchorElement;
    expect(link.textContent!.trim()).toBe('New character');
    expect(link.getAttribute('href')).toBe('/play/character_creation');
    expect(cards(empty.element)).toEqual([]);
    expect(empty.element.textContent).toContain('No characters yet');
  });
});

describe('the roster filters', () => {
  beforeEach(async () => seed(MIRA, BRAN, KAEL));

  it('narrow the cards by a part of the name', async () => {
    const { fixture, element } = await page();
    type(field(element, 'Name') as HTMLInputElement, 'EL');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Kaelen', 'Mira Vell']);
    expect(element.querySelector('.count')!.textContent).toContain('Showing 2 of 3');
  });

  it('narrow the cards by race, and "Any" brings them back', async () => {
    const { fixture, element } = await page();
    const race = field(element, 'Race') as HTMLSelectElement;
    expect([...race.options].map((option) => option.textContent!.trim())).toEqual(['Any', 'Dwarf', 'Elf']);
    choose(race, 'Elf');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Kaelen', 'Mira Vell']);
    choose(field(element, 'Race') as HTMLSelectElement, 'Any');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Bran', 'Kaelen', 'Mira Vell']);
  });

  it('narrow the cards by background', async () => {
    const { fixture, element } = await page();
    choose(field(element, 'Background') as HTMLSelectElement, 'Smith');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Bran', 'Kaelen']);
  });

  it('narrow the cards by level, both bounds inclusive', async () => {
    const { fixture, element } = await page();
    type(field(element, 'Level from') as HTMLInputElement, '3');
    type(field(element, 'Level to') as HTMLInputElement, '5');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Kaelen', 'Mira Vell']);
  });

  it('say so when no character matches, and keep the count', async () => {
    const { fixture, element } = await page();
    type(field(element, 'Name') as HTMLInputElement, 'zzz');
    await settle(fixture);
    expect(cards(element)).toEqual([]);
    expect(element.querySelector('.no-match')!.textContent).toContain('No character matches');
    expect(element.querySelector('.count')!.textContent).toContain('Showing 0 of 3');
  });
});

describe('the roster sort', () => {
  beforeEach(async () => seed(MIRA, BRAN, KAEL));

  it('starts by name, and sorts by level with the highest first', async () => {
    const { fixture, element } = await page();
    const sort = field(element, 'Sort by') as HTMLSelectElement;
    expect([...sort.options].map((option) => option.textContent!.trim())).toEqual(['Name', 'Level', 'Last change']);
    expect(cardNames(element)).toEqual(['Bran', 'Kaelen', 'Mira Vell']);
    choose(sort, 'Level');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Bran', 'Kaelen', 'Mira Vell']);
    type(field(element, 'Level to') as HTMLInputElement, '5');
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Kaelen', 'Mira Vell']);
  });

  it('sorts by last change with the latest first', async () => {
    const { fixture, element } = await page();
    const mira = (await store.all()).find((saved) => saved.character.name === 'Mira Vell')!;
    await store.put({ ...mira, character: { ...mira.character, changed_at: '2099-01-01T00:00:00Z' } });
    await characters.load();
    await settle(fixture);
    choose(field(element, 'Sort by') as HTMLSelectElement, 'Last change');
    await settle(fixture);
    expect(cardNames(element)[0]).toBe('Mira Vell');
  });
});

describe('the profile mark', () => {
  beforeEach(async () => seed(MIRA, BRAN));

  it('is on no card until one is selected', async () => {
    const { element } = await page();
    expect(element.querySelectorAll('.current-mark').length).toBe(0);
    expect(cards(element).every((card) => button(card, /Select as profile/) !== undefined)).toBe(true);
  });

  it('goes on the selected card, which then offers no select button, and the other keeps it', async () => {
    const { fixture, element } = await page();
    const mira = () => cards(element).find((card) => card.textContent!.includes('Mira Vell'))!;
    button(mira(), /Select as profile/)!.click();
    await settle(fixture);
    expect(mira().querySelector('.current-mark')!.textContent).toContain('Current character');
    expect(button(mira(), /Select as profile/)).toBeUndefined();
    const bran = cards(element).find((card) => card.textContent!.includes('Bran'))!;
    expect(bran.querySelector('.current-mark')).toBeNull();
    expect(button(bran, /Select as profile/)).toBeDefined();
    expect(characters.current()?.character_id).toBe(characters.list().find((saved) => saved.character.name === 'Mira Vell')!.character.id);
  });

  it('moves to another card when that one is selected', async () => {
    const { fixture, element } = await page();
    button(cards(element)[0], /Select as profile/)!.click();
    await settle(fixture);
    button(cards(element)[1], /Select as profile/)!.click();
    await settle(fixture);
    expect(element.querySelectorAll('.current-mark').length).toBe(1);
    expect(cards(element)[1].querySelector('.current-mark')).not.toBeNull();
  });

  it('is there when the page opens on a profile already written', async () => {
    const id = characters.list()[0]?.character.id ?? (await store.all())[0].character.id;
    await store.select({ character_id: id, selected_at: '2026-12-13T00:00:00Z' });
    const { element } = await page();
    expect(element.querySelectorAll('.current-mark').length).toBe(1);
  });
});

describe('deleting a character', () => {
  beforeEach(async () => seed(MIRA, BRAN));

  it('asks first, and "Cancel" keeps the character', async () => {
    const { fixture, element } = await page();
    const mira = () => cards(element).find((card) => card.textContent!.includes('Mira Vell'))!;
    button(mira(), /^Delete$/)!.click();
    await settle(fixture);
    expect(mira().querySelector('.confirm')!.textContent).toContain('Delete Mira Vell?');
    expect(cardNames(element)).toEqual(['Bran', 'Mira Vell']);
    button(mira(), /^Cancel$/)!.click();
    await settle(fixture);
    expect(mira().querySelector('.confirm')).toBeNull();
    expect(cardNames(element)).toEqual(['Bran', 'Mira Vell']);
  });

  it('removes the character once it is confirmed', async () => {
    const { fixture, element } = await page();
    const mira = () => cards(element).find((card) => card.textContent!.includes('Mira Vell'))!;
    button(mira(), /^Delete$/)!.click();
    await settle(fixture);
    button(mira(), /Yes, delete/)!.click();
    await settle(fixture);
    expect(cardNames(element)).toEqual(['Bran']);
    expect((await store.all()).map((saved) => saved.character.name)).toEqual(['Bran']);
  });

  it('clears the profile when the profile\'s character is deleted', async () => {
    const { fixture, element } = await page();
    const mira = () => cards(element).find((card) => card.textContent!.includes('Mira Vell'))!;
    button(mira(), /Select as profile/)!.click();
    await settle(fixture);
    expect(characters.current()).toBeDefined();
    button(mira(), /^Delete$/)!.click();
    await settle(fixture);
    button(mira(), /Yes, delete/)!.click();
    await settle(fixture);
    expect(characters.current()).toBeUndefined();
    expect(await store.profile()).toBeUndefined();
    expect(element.querySelectorAll('.current-mark').length).toBe(0);
  });

  it('asks about one character at a time', async () => {
    const { fixture, element } = await page();
    button(cards(element)[0], /^Delete$/)!.click();
    await settle(fixture);
    button(cards(element)[1], /^Delete$/)!.click();
    await settle(fixture);
    expect(element.querySelectorAll('.confirm').length).toBe(1);
  });
});
