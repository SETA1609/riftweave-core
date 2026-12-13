// The character page and the monster page (FE_S08_21): the URL's key is the entity, and what is not
// there is "Not found".
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { API } from './api';
import { paramOf, refOf } from './bestiary/bestiary';
import { MonsterPage } from './bestiary/monster-page';
import { CharacterPage, sheetOf } from './character-page';
import { CHARACTER_STORE, Characters, memoryCharacterStore } from './characters';

describe('a monster\'s URL', () => {
  it('reads core.skeleton as core:monster/skeleton, and a full ref as itself', () => {
    expect(refOf('core.skeleton')).toBe('core:monster/skeleton');
    expect(refOf('core:monster/skeleton')).toBe('core:monster/skeleton');
    expect(refOf('module:mine/monster/ember')).toBe('module:mine/monster/ember');
    expect(paramOf('core:monster/skeleton')).toBe('core.skeleton');
  });
});

describe('the character sheet', () => {
  it('shows the skills, perks, spells, and equipment a stored actor holds, and leaves out the rest', () => {
    expect(sheetOf({ level: 3, skills: { blades: 40 }, perks: { small_frame: 1 }, resources: { hp: 1 } })).toEqual({ skills: { blades: 40 }, perks: { small_frame: 1 } });
  });
});

describe('an entity page with nothing behind its id', () => {
  beforeEach(() => localStorage.clear());

  function pageOf<T>(type: new () => T, name: string, value: string, api: unknown) {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: CHARACTER_STORE, useValue: memoryCharacterStore() },
        { provide: API, useValue: api },
        { provide: ActivatedRoute, useValue: { snapshot: { paramMap: convertToParamMap({ [name]: value }) }, paramMap: { subscribe: () => ({ unsubscribe() {} }) } } },
      ],
    });
    return TestBed.createComponent(type);
  }

  it('says Not found for a character id none of the saved characters has', async () => {
    const fixture = pageOf(CharacterPage, 'id', '00000000-0000-0000-0000-000000000000', {});
    expect(TestBed.inject(Characters)).toBeTruthy();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect((fixture.nativeElement as HTMLElement).textContent).toContain('Not found');
    });
    expect((fixture.nativeElement as HTMLElement).querySelector('a')!.getAttribute('href')).toBe('/characters');
  });

  it('says Not found for a monster the catalog does not have', async () => {
    const fixture = pageOf(MonsterPage, 'monster', 'core.no_such_monster', { catalog: async () => ({}), bestiary: async () => ({ entries: [] }) });
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect((fixture.nativeElement as HTMLElement).textContent).toContain('Not found');
    });
    expect((fixture.nativeElement as HTMLElement).querySelector('a')!.getAttribute('href')).toBe('/play/bestiary');
  });
});
