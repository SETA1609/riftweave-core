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

describe('playing as the profile', () => {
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

  it('asks for a character when there is no profile', async () => {
    expect(await play().open()).toBe(PLAY.NoProfile);
    expect(started).toHaveLength(0);
  });

  it('starts a game from the profile, linked at its revision', async () => {
    const brunna = await made('Brunna', 2);
    expect(await play().open()).toBe(PLAY.Ready);
    expect(started).toEqual([actor(2)]);
    expect(saves().current()?.name).toBe('Brunna');
    expect(saves().current()?.character).toEqual({ id: brunna.id, revision: 1 });
    expect(play().character()?.character.name).toBe('Brunna');
  });

  it('resumes the linked game while the character is unchanged', async () => {
    await made('Brunna');
    await play().open();
    const first = saves().current()!.id;
    await saves().begin('Loose', session(actor(9)) as never, { choose: false });
    expect(await play().open()).toBe(PLAY.Ready);
    expect(saves().current()?.id).toBe(first);
    expect(started).toHaveLength(1);
  });

  it('asks when the character changed, and starts nothing until answered', async () => {
    const brunna = await made('Brunna');
    await play().open();
    await revise(brunna.id);
    expect(await play().open()).toBe(PLAY.Ask);
    expect(play().question()?.character.character.revision).toBe(2);
    expect(play().question()?.game.character?.revision).toBe(1);
    expect(started).toHaveLength(1);
  });

  it('starts a new game beside the old one', async () => {
    const brunna = await made('Brunna');
    await play().open();
    const first = saves().current()!.id;
    await revise(brunna.id);
    await play().open();
    await play().newGame();
    expect(play().state()).toBe(PLAY.Ready);
    expect(play().question()).toBeNull();
    expect(saves().current()?.id).not.toBe(first);
    expect(saves().current()?.character).toEqual({ id: brunna.id, revision: 2 });
    expect(saves().list().map((save) => save.id)).toContain(first);
  });

  it('resumes the old game and moves its link to the character\'s revision', async () => {
    const brunna = await made('Brunna');
    await play().open();
    const first = saves().current()!.id;
    await revise(brunna.id);
    await play().open();
    await play().resumeGame();
    expect(play().state()).toBe(PLAY.Ready);
    expect(saves().current()?.id).toBe(first);
    expect(saves().current()?.character).toEqual({ id: brunna.id, revision: 2 });
    expect(await play().open()).toBe(PLAY.Ready);
    expect(started).toHaveLength(1);
  });

  it('keeps a game the player resumed by hand, until the profile changes', async () => {
    await made('Brunna');
    const loose = await saves().begin('Loose', session(actor(9)) as never, { choose: false });
    await play().open();
    await saves().resume(loose.id);
    expect(await play().open()).toBe(PLAY.Ready);
    expect(saves().current()?.id).toBe(loose.id);
    await made('Mira', 3);
    await play().open();
    expect(saves().current()?.name).toBe('Mira');
  });

  describe('saving to the character', () => {
    /** The game in play after a step that changed the actor. */
    async function played(change: Record<string, unknown> = { conditions: [{ key: 'blinded', stacks: 1 }] }) {
      const record = saves().current()!;
      await saves().record(record.id, { ...record.session, actor: { ...record.session.actor, ...change } as never });
    }

    it('writes the actor to the character at the next revision and moves the link', async () => {
      const brunna = await made('Brunna');
      await play().open();
      await played();
      await play().save();
      const stored = (await store.get(brunna.id))!;
      expect(stored.character).toMatchObject({ name: 'Brunna', revision: 2, changed_by: 'player' });
      expect((stored.data as unknown as { conditions: unknown[] }).conditions).toHaveLength(1);
      expect(saves().current()?.character).toEqual({ id: brunna.id, revision: 2 });
      expect(play().written()?.outcome).toBe(WRITE_BACK.Written);
      expect(await play().open()).toBe(PLAY.Ready);
      expect(started).toHaveLength(1);
    });

    it('writes nothing when the actor is the stored one, whatever the order of its keys', async () => {
      const brunna = await made('Brunna');
      await play().open();
      await played({ level: undefined });
      await played({ level: 1 });
      await play().save();
      expect((await store.get(brunna.id))!.character.revision).toBe(1);
      expect(play().written()?.outcome).toBe(WRITE_BACK.Unchanged);
    });

    it('refuses when the character changed elsewhere, and keeps the game', async () => {
      const brunna = await made('Brunna');
      await play().open();
      await played();
      await revise(brunna.id);
      await play().save();
      const stored = (await store.get(brunna.id))!;
      expect(stored.character.revision).toBe(2);
      expect(stored.data).toEqual(actor(1));
      expect(play().written()).toMatchObject({ outcome: WRITE_BACK.Changed, character: { revision: 2, changed_by: 'player' } });
      expect(saves().current()?.character).toEqual({ id: brunna.id, revision: 1 });
    });

    it('says a deleted character is gone and makes no new one', async () => {
      const brunna = await made('Brunna');
      await play().open();
      await played();
      await characters().remove(brunna.id);
      await play().save();
      expect(play().written()?.outcome).toBe(WRITE_BACK.Gone);
      expect(await store.all()).toHaveLength(0);
    });

    it('writes nothing for a game with no character', async () => {
      const brunna = await made('Brunna');
      const loose = await saves().begin('Loose', session(actor(9)) as never, { choose: false });
      await saves().resume(loose.id);
      await play().open();
      await play().save();
      expect((await store.get(brunna.id))!.character.revision).toBe(1);
      expect(play().written()).toBeNull();
    });

    it('does not name the profile on a game that is not its character\'s', async () => {
      await made('Brunna');
      const loose = await saves().begin('Loose', session(actor(9)) as never, { choose: false });
      await saves().resume(loose.id);
      const fixture = TestBed.createComponent(PlayGame);
      await play().open();
      await fixture.whenStable();
      fixture.detectChanges();
      const text = (fixture.nativeElement as HTMLElement).textContent!;
      expect(text).not.toContain('Playing as');
      expect(text).not.toContain('Save to character');
    });
  });

  describe('the guard', () => {
    const guard = () => TestBed.runInInjectionContext(() => profileGuard({} as ActivatedRouteSnapshot, { url: '/play/attack' } as RouterStateSnapshot)) as Promise<boolean | UrlTree>;

    it('sends a player with no character to pick one, and remembers the page', async () => {
      const answer = await guard();
      expect(answer).toBeInstanceOf(UrlTree);
      expect(TestBed.inject(Router).serializeUrl(answer as UrlTree)).toBe('/play/pick_character');
      expect(play().returnTo).toBe('/play/attack');
    });

    it('lets a player with a profile through', async () => {
      await made('Brunna');
      expect(await guard()).toBe(true);
    });

    it('lets a game the player started by hand through', async () => {
      await saves().begin('Quick', session(actor(1)) as never);
      expect(await guard()).toBe(true);
    });
  });
});
