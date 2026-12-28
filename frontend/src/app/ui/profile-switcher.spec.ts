// The header's current-character switcher (FE_S25_07): every saved character with its level, the
// profile selected, and choosing another makes it the profile. The store is the memory store.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { CHARACTER_STORE, Characters, memoryCharacterStore, type CharacterStore } from '../characters';
import { AppContext } from '../context';
import { ProfileSwitcher } from './profile-switcher';

let store: CharacterStore;
let characters: Characters;

beforeEach(() => {
  store = memoryCharacterStore();
  TestBed.configureTestingModule({ providers: [{ provide: API, useValue: {} }, { provide: CHARACTER_STORE, useValue: store }] });
  characters = TestBed.inject(Characters);
});

const make = (name: string, level: number) => characters.create(name, { level, attributes: {}, skills: {}, tags: [] } as never);

async function settle(fixture: { detectChanges(): void; whenStable(): Promise<unknown> }): Promise<void> {
  for (let round = 0; round < 3; round++) {
    fixture.detectChanges();
    await fixture.whenStable();
  }
}

async function page() {
  const fixture = TestBed.createComponent(ProfileSwitcher);
  await settle(fixture);
  return { fixture, element: fixture.nativeElement as HTMLElement };
}

const select = (element: HTMLElement) => element.querySelector('select') as HTMLSelectElement;
const words = (element: HTMLElement) => [...select(element).options].map((option) => option.textContent!.trim());
const chosen = (element: HTMLElement) => select(element).selectedOptions[0]?.textContent?.trim();

async function choose(fixture: Parameters<typeof settle>[0], element: HTMLElement, text: string): Promise<void> {
  const control = select(element);
  const option = [...control.options].find((candidate) => candidate.textContent!.trim() === text)!;
  control.value = option.value;
  control.dispatchEvent(new Event('change'));
  await settle(fixture);
}

describe('the profile switcher', () => {
  it('shows nothing when no character is saved', async () => {
    const { element } = await page();
    expect(element.querySelector('select')).toBeNull();
  });

  it('asks for a character while none is selected, and lists each with its level', async () => {
    await make('Mira Vell', 3);
    await make('Bran', 7);
    const { element } = await page();
    expect(chosen(element)).toBe('Pick a character');
    expect(words(element)).toEqual(['Pick a character', 'Bran · level 7', 'Mira Vell · level 3']);
    expect(element.querySelector('.form-label')!.textContent!.trim()).toBe('Character');
  });

  it('shows the profile and drops the asking entry', async () => {
    const mira = await make('Mira Vell', 3);
    await make('Bran', 7);
    await characters.select(mira.id);
    const { element } = await page();
    expect(chosen(element)).toBe('Mira Vell · level 3');
    expect(words(element)).toEqual(['Bran · level 7', 'Mira Vell · level 3']);
  });

  it('makes the chosen character the profile', async () => {
    const mira = await make('Mira Vell', 3);
    const bran = await make('Bran', 7);
    await characters.select(mira.id);
    const { fixture, element } = await page();
    await choose(fixture, element, 'Bran · level 7');
    expect((await store.profile())?.character_id).toBe(bran.id);
    expect(characters.current()?.character_id).toBe(bran.id);
    expect(chosen(element)).toBe('Bran · level 7');
  });
});

describe('the profile switcher, later changes', () => {
  it('asks again when the profile character is deleted', async () => {
    const mira = await make('Mira Vell', 3);
    await make('Bran', 7);
    await characters.select(mira.id);
    const { fixture, element } = await page();
    await characters.remove(mira.id);
    await settle(fixture);
    expect(chosen(element)).toBe('Pick a character');
    expect(words(element)).toEqual(['Pick a character', 'Bran · level 7']);
  });

  it('lists a character saved after the header was drawn', async () => {
    const { fixture, element } = await page();
    await make('Kaelen', 5);
    await settle(fixture);
    expect(words(element)).toEqual(['Pick a character', 'Kaelen · level 5']);
  });

  it('keeps the profile when the asking entry is chosen', async () => {
    await make('Bran', 7);
    const { fixture, element } = await page();
    await choose(fixture, element, 'Pick a character');
    expect(await store.profile()).toBeUndefined();
  });

  it('follows the language', async () => {
    await make('Bran', 7);
    const { fixture, element } = await page();
    TestBed.inject(AppContext).locale.set('de');
    await settle(fixture);
    expect(words(element)).toEqual(['Charakter wählen', 'Bran · Stufe 7']);
    expect(element.querySelector('.form-label')!.textContent!.trim()).toBe('Charakter');
  });
});
