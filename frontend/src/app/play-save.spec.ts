// Playing as the profile (docs/backend/sessions.md#playing-as-the-profile): which game a play page
// opens, and the guard that asks for a character first.
import { TestBed } from '@angular/core/testing';
import { Router, UrlTree, provideRouter, type ActivatedRouteSnapshot, type RouterStateSnapshot } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from './api';
import { CHARACTER_STORE, Characters, WRITE_BACK, memoryCharacterStore, type CharacterStore } from './characters';
import { PLAY, Play } from './play';
import { PlayGame } from './play-game';
import { profileGuard } from './profile-guard';
import { SAVE_STORE, Saves, memoryStore } from './saves';

const actor = (level: number) => ({ level, attributes: { lck: 5 } });
const session = (start: unknown) => ({ rules_version: 'test', ruleset: { modules: [] }, start, log: [], actor: start });

describe('saving, hidden', () => {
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

  async function played() {
    const record = saves().current()!;
    await saves().record(record.id, { ...record.session, actor: { ...record.session.actor, conditions: [{ key: 'blinded', stacks: 1 }] } as never });
  }

  it('keeps the name and the portrait, and a second save writes nothing', async () => {
    const brunna = await made('Brunna');
    await characters().setPortrait(brunna.id, { media_type: 'image/png', data: 'aGk=' });
    await play().open();
    await played();
    await play().save();
    await play().save();
    const stored = (await store.get(brunna.id))!;
    expect(stored.character).toMatchObject({ name: 'Brunna', revision: 3, portrait: { data: 'aGk=' } });
    expect(play().written()?.outcome).toBe(WRITE_BACK.Unchanged);
  });

  it('drops the outcome when a new game starts, and saves the new one', async () => {
    const brunna = await made('Brunna');
    await play().open();
    await played();
    await play().save();
    await play().newGame();
    expect(play().written()).toBeNull();
    expect(saves().current()?.character).toEqual({ id: brunna.id, revision: 2 });
  });

  it('refuses an older revision straight at the list, changing nothing', async () => {
    const brunna = await made('Brunna');
    await revise(brunna.id);
    const answer = await characters().writeBack(brunna.id, 1, { level: 9 } as never);
    expect(answer.outcome).toBe(WRITE_BACK.Changed);
    expect((await store.get(brunna.id))!.data).toEqual(actor(1));
  });
});
