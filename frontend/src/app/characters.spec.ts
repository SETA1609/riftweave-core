// The character list in the browser (FE_S07_04, docs/backend/files.md#the-character-list): the sync
// rule and its words are the Go CLI's (backend/cmd/riftweave/characters), and a character file the
// page exports is the fixture the Go tests import, byte for byte.
import { TestBed } from '@angular/core/testing';
import { IDBDatabase, IDBFactory, IDBKeyRange, IDBObjectStore } from 'fake-indexeddb';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import synced from '../../../ruleset/tests/fixtures/files/character-synced.riftweave.json';
import plain from '../../../ruleset/tests/fixtures/files/character.riftweave.json';
import session from '../../../ruleset/tests/fixtures/files/session.riftweave.json';
import { API } from './api';
import {
  CHARACTERS_DATABASE,
  CHARACTER_STORE,
  Characters,
  PROFILE_KEY,
  SUMMARY_SORT,
  characterFileName,
  indexedDbCharacterStore,
  memoryCharacterStore,
  summaryOf,
  type CharacterStore,
  type SavedCharacter,
} from './characters';
import { CHARACTER_PROBLEM, MAX_PORTRAIT_BYTES, MODULE_PROBLEM } from './character-block';
import { StorageStatus } from './storage';
import { encodeFile, type RiftweaveFile } from './files';

const text = (value: unknown): string => encodeFile(value as RiftweaveFile);
/** Standard base64 of `bytes` zero-bytes, padding included, so the decoded length is `bytes`. */
const base64 = (bytes: number): string => {
  const head = 'A'.repeat(Math.floor(bytes / 3) * 4);
  switch (bytes % 3) {
    case 0:
      return head;
    case 1:
      return `${head}AA==`;
    default:
      return `${head}AAA=`;
  }
};
/** The synced fixture with its sync fields changed. */
function edited(change: Record<string, unknown>, data?: Record<string, unknown>): string {
  const file = structuredClone(synced) as Record<string, unknown> & { character: Record<string, unknown>; data: Record<string, unknown> };
  Object.assign(file.character, change);
  if (data) Object.assign(file.data, data);
  return text(file);
}

describe('the character list', () => {
  let characters: Characters;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        { provide: CHARACTER_STORE, useValue: memoryCharacterStore() },
        { provide: API, useValue: { checkActor: async () => ({}) } },
      ],
    });
    characters = TestBed.inject(Characters);
  });

  it('adds a character file with sync fields and exports it back byte for byte', async () => {
    const report = await characters.import(text(synced));
    expect(report.outcome).toBe('added');
    expect(characters.list().map((entry) => [entry.character.name, entry.character.revision])).toEqual([['Mira Vell', 3]]);
    const exported = await characters.export(synced.character.id);
    expect(exported.name).toBe('mira-vell-5f0c7a52.riftweave.json');
    expect(exported.text).toBe(text(synced));
  });

  it('replaces the saved character with a higher revision', async () => {
    await characters.import(text(synced));
    const report = await characters.import(edited({ revision: 4, changed_by: 'gm' }, { xp: 999 }));
    expect(report.outcome).toBe('replaced');
    expect(characters.list()[0].character.revision).toBe(4);
  });

  it('refuses a lower revision, in the CLI words, and changes nothing', async () => {
    await characters.import(text(synced));
    const report = await characters.import(edited({ revision: 2 }, { xp: 999 }));
    expect(report).toMatchObject({ outcome: 'refused', note: 'revision 2 is older than the saved revision 3; nothing changed' });
    expect((await characters.export(synced.character.id)).text).toBe(text(synced));
  });

  it('leaves the same revision with the same content unchanged; who and when are not content', async () => {
    await characters.import(text(synced));
    expect((await characters.import(edited({ changed_by: 'gm', changed_at: '2026-11-21T09:00:00Z' }))).outcome).toBe('unchanged');
  });

  it('asks on a divergence, shows both sides, and keeps the one picked', async () => {
    await characters.import(text(synced));
    const other = edited({ name: 'Mira the Bold' });
    const report = await characters.import(other);
    expect(report).toMatchObject({ outcome: 'diverged', note: 'both sides changed revision 3; keep the saved or the incoming one' });
    expect(report.saved?.character.name).toBe('Mira Vell');
    expect(report.incoming?.character.name).toBe('Mira the Bold');
    expect(characters.list()[0].character.name).toBe('Mira Vell');
    expect((await characters.import(other, { keep: 'saved' })).outcome).toBe('kept');
    expect((await characters.import(other, { keep: 'incoming' })).outcome).toBe('replaced');
    expect(characters.list()[0].character.name).toBe('Mira the Bold');
  });

  it('imports a character file with no sync fields as a new character, revision 1', async () => {
    const report = await characters.import(text(plain));
    expect(report.outcome).toBe('added');
    expect(report.character).toMatchObject({ name: 'Unnamed character', revision: 1, changed_by: 'player' });
    const named = await characters.import(text(plain), { name: 'Tam', changedBy: 'gm' });
    expect(named.character).toMatchObject({ name: 'Tam', revision: 1, changed_by: 'gm' });
    expect(named.character.id).not.toBe(report.character.id);
  });

  it('refuses a file that is not a character', async () => {
    await expect(characters.import(text(session))).rejects.toThrow('a session file is not a character');
  });

  it('duplicates as a new character and deletes', async () => {
    await characters.import(text(synced));
    const copy = await characters.duplicate(synced.character.id);
    expect(copy).toMatchObject({ name: 'Mira Vell (copy)', revision: 1, changed_by: 'player' });
    expect(copy.id).not.toBe(synced.character.id);
    await characters.remove(synced.character.id);
    expect(characters.list().map((entry) => entry.character.name)).toEqual(['Mira Vell (copy)']);
  });

  it('names a file as the CLI does: the name in lowercase words and the start of the id', () => {
    expect(characterFileName({ ...synced.character, changed_by: 'player' })).toBe('mira-vell-5f0c7a52.riftweave.json');
    expect(characterFileName({ ...synced.character, changed_by: 'player', name: '???' })).toBe('character-5f0c7a52.riftweave.json');
  });
});

/** A saved character with a race and a level, as the stored actor will hold them (characters.md#reads). */
function made(index: number, race: string, level: number): SavedCharacter {
  const id = `00000000-0000-4000-8000-${String(index).padStart(12, '0')}`;
  return {
    character: { id, name: `Hero ${index}`, revision: 1, changed_by: 'player', changed_at: `2026-11-${String(1 + (index % 28)).padStart(2, '0')}T10:00:00Z` },
    data: { attributes: {}, level, race, background: 'core:background/scout', sex: 'female' } as never,
    rules_version: '1.0.0',
    modules: [],
  };
}

const RACES = ['core:race/human', 'core:race/hill_dwarf', 'core:race/green_elf'];

/** Every object store a database transaction is opened on, while the spy runs. */
function storesOpened(): { names: string[]; stop: () => void } {
  const names: string[] = [];
  const original = IDBDatabase.prototype.transaction;
  const spy = vi.spyOn(IDBDatabase.prototype, 'transaction').mockImplementation(function (this: IDBDatabase, stores: string | Iterable<string>, ...rest: unknown[]) {
    names.push(...(typeof stores === 'string' ? [stores] : [...stores]));
    return (original as (...args: unknown[]) => IDBTransaction).call(this, stores, ...rest);
  });
  return { names, stop: () => spy.mockRestore() };
}

/** Open a database at a version with a plain upgrade, run a change in one transaction, and close it. */
function withDatabase(factory: IDBFactory, version: number, upgrade: (database: IDBDatabase) => void, stores: string[], change: (transaction: IDBTransaction) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const open = factory.open(CHARACTERS_DATABASE.name, version);
    open.onupgradeneeded = () => upgrade(open.result as IDBDatabase);
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const transaction = open.result.transaction(stores, 'readwrite');
      change(transaction);
      transaction.oncomplete = () => {
        open.result.close();
        resolve();
      };
      transaction.onerror = () => reject(transaction.error);
    };
  });
}

describe('a character file with a bad sync block (FE_S07_10)', () => {
  let characters: Characters;
  let checked: number;

  beforeEach(() => {
    checked = 0;
    TestBed.configureTestingModule({
      providers: [
        { provide: CHARACTER_STORE, useValue: memoryCharacterStore() },
        { provide: API, useValue: { checkActor: async () => { checked++; return {}; } } },
      ],
    });
    characters = TestBed.inject(Characters);
  });

  const without = (field: string): string => {
    const file = structuredClone(synced) as { character: Record<string, unknown> };
    delete file.character[field];
    return text(file);
  };
  const withModules = (modules: unknown): string => text({ ...structuredClone(synced), modules });

  it.each([
    ['no id', without('id'), CHARACTER_PROBLEM + 'id "" is not a lowercase UUID'],
    ['a text revision', edited({ revision: 'three' }), CHARACTER_PROBLEM + 'revision "three" is not a whole number'],
    ['a name that is a number', edited({ name: 7 }), CHARACTER_PROBLEM + 'name 7 is not a string'],
    ['an oversized portrait', edited({ portrait: { media_type: 'image/webp', data: base64(MAX_PORTRAIT_BYTES + 3) } }),
      CHARACTER_PROBLEM + `portrait.data is ${MAX_PORTRAIT_BYTES + 3} bytes, over the ${MAX_PORTRAIT_BYTES} a portrait may be`],
    ['a module with no version', withModules([{ id: 'wuxing' }]), MODULE_PROBLEM + 'modules[0].version undefined is not a string'],
  ])('refuses %s with the field named, before the core or the store is touched', async (_, file, message) => {
    await characters.load();
    await expect(characters.import(file)).rejects.toThrow(message);
    expect(checked).toBe(0);
    expect(characters.list()).toEqual([]);
  });

  it('leaves what is saved as it was', async () => {
    await characters.import(text(synced));
    await expect(characters.import(edited({ revision: 'four' }))).rejects.toThrow('revision "four" is not a whole number');
    expect(characters.list().map((entry) => entry.character.revision)).toEqual([3]);
    expect((await characters.export(synced.character.id)).text).toBe(text(synced));
  });

  it('still adds a good file after a refused one', async () => {
    await expect(characters.import(without('id'))).rejects.toThrow();
    expect((await characters.import(text(synced))).outcome).toBe('added');
  });

  it('still adds a file with no character block as a new character', async () => {
    const report = await characters.import(text(plain));
    expect(report.outcome).toBe('added');
  });
});

describe('the summary store (FE_S27_04)', () => {
  let factory: IDBFactory;
  let store: CharacterStore;

  beforeEach(() => {
    vi.stubGlobal('IDBKeyRange', IDBKeyRange); // a browser has it; the spec's environment does not
    factory = new IDBFactory();
    store = indexedDbCharacterStore(CHARACTERS_DATABASE.name, { factory: factory as never, status: TestBed.inject(StorageStatus) });
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('saves 500 characters and filters by race and a level range through the index, reading no full actor', async () => {
    const saved = Array.from({ length: 500 }, (_, index) => made(index, RACES[index % 3], 1 + (index % 30)));
    for (const character of saved) await store.put(character);
    const opened = storesOpened();
    const page = await store.summaries({ race: 'core:race/human', levels: { min: 5, max: 10 }, sort: SUMMARY_SORT.Level });
    opened.stop();
    const expected = saved.filter((_, index) => index % 3 === 0).map(summaryOf).filter((summary) => summary.level >= 5 && summary.level <= 10);
    expect(page.count).toBe(expected.length);
    expect(page.summaries.map((summary) => summary.id).sort()).toEqual(expected.map((summary) => summary.id).sort());
    expect(page.summaries.map((summary) => summary.level)).toEqual([...page.summaries.map((summary) => summary.level)].sort((a, b) => a - b));
    expect(opened.names).toEqual(['character_summaries']);
    expect(await store.summaries({ race: 'core:race/human', levels: { min: 5, max: 10 }, limit: 3 })).toMatchObject({ count: expected.length, summaries: expect.any(Array) });
    expect((await store.summaries({ race: 'core:race/human', limit: 3 })).summaries).toHaveLength(3);
  });

  it('keeps a summary of what a list shows, with the name lowercased', () => {
    expect(summaryOf(made(7, 'core:race/human', 4))).toEqual({
      id: '00000000-0000-4000-8000-000000000007', name: 'Hero 7', name_lower: 'hero 7', sex: 'female', race: 'core:race/human',
      background: 'core:background/scout', level: 4, revision: 1, changed_at: '2026-11-08T10:00:00Z',
    });
  });

  it('filters by a name prefix, and sorts by name, level, or last change', async () => {
    for (const character of [made(1, RACES[0], 9), made(2, RACES[1], 3), made(12, RACES[2], 5)]) await store.put(character);
    expect((await store.summaries({ name: 'HERO 1' })).summaries.map((summary) => summary.name)).toEqual(['Hero 1', 'Hero 12']);
    expect((await store.summaries({ sort: SUMMARY_SORT.Level })).summaries.map((summary) => summary.level)).toEqual([3, 5, 9]);
    expect((await store.summaries({ sort: SUMMARY_SORT.ChangedAt })).summaries.map((summary) => summary.name)).toEqual(['Hero 1', 'Hero 2', 'Hero 12']);
    expect((await store.summaries({})).summaries.map((summary) => summary.name)).toEqual(['Hero 1', 'Hero 12', 'Hero 2']);
    expect(await store.get(made(2, RACES[1], 3).character.id)).toEqual(made(2, RACES[1], 3));
  });

  it('builds a summary for every saved character on the upgrade from version 1', async () => {
    const old = [made(1, RACES[0], 2), made(2, RACES[1], 6)];
    await withDatabase(factory, 1, (database) => database.createObjectStore('characters', { keyPath: 'character.id' }), ['characters'], (transaction) => {
      for (const character of old) transaction.objectStore('characters').put(character);
    });
    expect(CHARACTERS_DATABASE.version).toBe(2);
    expect((await store.summaries({ sort: SUMMARY_SORT.Level })).summaries).toEqual(old.map(summaryOf));
    expect(await store.all()).toEqual(old);
  });

  it('leaves neither store changed when a write fails in one of them', async () => {
    const first = made(1, RACES[0], 2);
    await store.put(first);
    const original = IDBObjectStore.prototype.put;
    vi.spyOn(IDBObjectStore.prototype, 'put').mockImplementation(function (this: IDBObjectStore, ...args: unknown[]) {
      if (this.name === 'character_summaries') throw new DOMException('full', 'QuotaExceededError');
      return (original as (...rest: unknown[]) => IDBRequest).apply(this, args);
    });
    const renamed: SavedCharacter = { ...first, character: { ...first.character, name: 'Renamed', revision: 2 } };
    await expect(store.put(renamed)).rejects.toThrow();
    await expect(store.put(made(2, RACES[1], 3))).rejects.toThrow();
    vi.restoreAllMocks();
    expect(await store.all()).toEqual([first]);
    expect((await store.summaries({})).summaries).toEqual([summaryOf(first)]);
  });

  it('clears the profile when its character is deleted, in the same transaction, and keeps it otherwise', async () => {
    const [kept, current] = [made(1, RACES[0], 2), made(2, RACES[1], 3)];
    await store.put(kept);
    await store.put(current);
    const profile = { character_id: current.character.id, selected_at: '2026-12-01T10:00:00Z' };
    await withDatabase(factory, CHARACTERS_DATABASE.version, () => undefined, ['profile'], (transaction) => transaction.objectStore('profile').put(profile, PROFILE_KEY));
    await store.remove(kept.character.id);
    expect(await store.profile()).toEqual(profile);
    await store.remove(current.character.id);
    expect(await store.profile()).toBeUndefined();
    expect((await store.summaries({})).summaries).toEqual([]);
  });

  it('answers the same queries from memory, for the unit specs', async () => {
    const memory = memoryCharacterStore();
    const saved = [made(1, RACES[0], 9), made(2, RACES[0], 3), made(3, RACES[1], 5)];
    for (const character of saved) await memory.put(character);
    expect(await memory.summaries({ race: RACES[0], levels: { min: 1, max: 5 } })).toEqual({ count: 1, summaries: [summaryOf(saved[1])] });
    expect((await memory.summaries({ sort: SUMMARY_SORT.Level })).summaries.map((summary) => summary.level)).toEqual([3, 5, 9]);
    expect(await memory.get(saved[2].character.id)).toEqual(saved[2]);
  });
});

// The current character, written (FE_S25_15): select, replace, unselect, and the delete that clears it,
// over the in-memory store and over IndexedDB alike.
describe.each([
  ['the in-memory store', () => memoryCharacterStore()],
  ['IndexedDB', () => indexedDbCharacterStore(CHARACTERS_DATABASE.name, { factory: new IDBFactory() as never, status: { updatedElsewhere: { set: () => undefined }, blocked: { set: () => undefined } } as never })],
])('the current character over %s (FE_S25_15)', (_name, open) => {
  let store: CharacterStore;
  let characters: Characters;
  const [first, second] = [made(1, RACES[0], 2), made(2, RACES[1], 3)];

  beforeEach(async () => {
    vi.stubGlobal('IDBKeyRange', IDBKeyRange);
    TestBed.configureTestingModule({ providers: [{ provide: API, useValue: { checkActor: async () => ({}) } }] });
    store = open();
    TestBed.overrideProvider(CHARACTER_STORE, { useValue: store });
    characters = TestBed.inject(Characters);
    await store.put(first);
    await store.put(second);
    await characters.load();
  });

  afterEach(() => vi.unstubAllGlobals());

  it('starts with no current character', async () => {
    expect(characters.current()).toBeUndefined();
    expect(await store.profile()).toBeUndefined();
  });

  it('selects a character and reads it back from the signal and the store', async () => {
    await characters.select(first.character.id);
    expect(characters.current()?.character_id).toBe(first.character.id);
    expect(await store.profile()).toEqual(characters.current());
    expect(characters.current()?.selected_at).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/);
  });

  it('replaces the first with a second: one profile, never two', async () => {
    await characters.select(first.character.id);
    await characters.select(second.character.id);
    expect(characters.current()?.character_id).toBe(second.character.id);
    expect((await store.profile())?.character_id).toBe(second.character.id);
  });

  it('unselects, and unselecting with none selected changes nothing', async () => {
    await characters.unselect();
    expect(characters.current()).toBeUndefined();
    await characters.select(first.character.id);
    await characters.unselect();
    expect(characters.current()).toBeUndefined();
    expect(await store.profile()).toBeUndefined();
  });

  it('clears the profile when the selected character is deleted, and keeps it when another is', async () => {
    await characters.select(second.character.id);
    await characters.remove(first.character.id);
    expect(characters.current()?.character_id).toBe(second.character.id);
    await characters.remove(second.character.id);
    expect(characters.current()).toBeUndefined();
    expect(await store.profile()).toBeUndefined();
  });

  it('refuses a character that is not saved, and keeps what was selected', async () => {
    await characters.select(first.character.id);
    await expect(characters.select('00000000-0000-4000-8000-0000000000ff')).rejects.toThrow('no saved character');
    expect(characters.current()?.character_id).toBe(first.character.id);
    expect((await store.profile())?.character_id).toBe(first.character.id);
  });

  it('reads the current character back when the list loads again, as after a reload', async () => {
    await characters.select(second.character.id);
    characters.current.set(undefined);
    await characters.load();
    expect(characters.current()?.character_id).toBe(second.character.id);
  });
});

describe.each([
  ['the in-memory store', () => memoryCharacterStore()],
])('removing the current character (FE_S25_06), over %s', (_name, make) => {
  it('clears the profile with it, so the roster shows no current character', async () => {
    const store = make();
    TestBed.configureTestingModule({ providers: [{ provide: CHARACTER_STORE, useValue: store }, { provide: API, useValue: {} }] });
    const characters = TestBed.inject(Characters);
    await characters.create('Mira', { level: 1, attributes: {}, skills: {} } as never);
    const [first] = characters.list();
    await characters.select(first.character.id);
    expect(characters.current()?.character_id).toBe(first.character.id);
    await characters.remove(first.character.id);
    expect(characters.current()).toBeUndefined();
    expect(await store.profile()).toBeUndefined();
  });
});
