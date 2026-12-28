import { TestBed } from '@angular/core/testing';
import { Router, UrlTree, provideRouter, type ActivatedRouteSnapshot, type RouterStateSnapshot } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from './api';
import { CHARACTER_STORE, Characters, memoryCharacterStore, type CharacterStore } from './characters';
import { PLAY, Play } from './play';
import { profileGuard } from './profile-guard';
import { SAVE_STORE, Saves, memoryStore } from './saves';

const actor = (level: number) => ({ level, attributes: { lck: 5 } });
const session = (start: unknown) => ({ rules_version: 'test', ruleset: { modules: [] }, start, log: [], actor: start });

describe('playing as the profile, hidden', () => {
  let store: CharacterStore;
  const started: unknown[] = [];

  beforeEach(() => {
    started.length = 0;
    store = memoryCharacterStore();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: CHARACTER_STORE, useValue: store },
        { provide: SAVE_STORE, useValue: memoryStore() },
        { provide: API, useValue: { startSession: async (start: unknown) => (started.push(start), session(start)) } },
      ],
    });
  });

  const play = () => TestBed.inject(Play);
  const saves = () => TestBed.inject(Saves);
  const characters = () => TestBed.inject(Characters);

  async function made(name: string, level = 1) {
    const character = await characters().create(name, actor(level) as never);
    await characters().select(character.id);
    return character;
  }

  async function revise(id: string) {
    const saved = (await store.get(id))!;
    await store.put({ ...saved, character: { ...saved.character, revision: saved.character.revision + 1 } });
  }

  const guard = () => TestBed.runInInjectionContext(() => profileGuard({} as ActivatedRouteSnapshot, { url: '/play/spellbook' } as RouterStateSnapshot)) as Promise<boolean | UrlTree>;

  it('resumes the latest of two linked games', async () => {
    const brunna = await made('Brunna');
    await play().open();
    await new Promise((done) => setTimeout(done, 5));
    const second = await saves().begin('Brunna again', session(actor(1)) as never, { link: { id: brunna.id, revision: 1 }, choose: false });
    await new Promise((done) => setTimeout(done, 5));
    await saves().begin('Loose', session(actor(9)) as never, { choose: false });
    await play().open();
    expect(saves().current()?.id).toBe(second.id);
    expect(started).toHaveLength(1);
  });

  it('never picks up another character\'s game', async () => {
    await made('Brunna');
    await play().open();
    const first = saves().current()!.id;
    await made('Mira', 3);
    await play().open();
    expect(saves().current()?.id).not.toBe(first);
    expect(saves().current()?.name).toBe('Mira');
    expect(started).toHaveLength(2);
  });

  it('starts one game when two parts of a page open at once', async () => {
    await made('Brunna');
    await Promise.all([play().open(), play().open()]);
    expect(started).toHaveLength(1);
  });

  it('treats a profile whose character is gone as none', async () => {
    await made('Brunna');
    await store.select({ character_id: 'gone', selected_at: '2026-01-01T00:00:00Z' });
    await characters().load();
    expect(await play().open()).toBe(PLAY.NoProfile);
    expect(await guard()).toBeInstanceOf(UrlTree);
    expect(play().returnTo).toBe('/play/spellbook');
  });
});
