// The append-only save log (FE_S27_03, docs/theory/indexeddb.md): a save is a header with the step count and the
// current actor, and each step is one record keyed [save id, index]. Unit specs on a fresh fake IndexedDB.
import { TestBed } from '@angular/core/testing';
import { IDBDatabase, IDBFactory, IDBKeyRange, IDBObjectStore } from 'fake-indexeddb';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { API, type Session } from './api';
import { SAVES_BY_CHANGED_AT, SAVES_DATABASE, SAVE_STORE, STEPS_STORE, Saves, indexedDbStore, memoryStore, withMemorySaves, type SaveRecord, type SaveStore } from './saves';
import { StorageStatus } from './storage';

const status = { updatedElsewhere: { set: () => undefined }, blocked: { set: () => undefined } } as never;

/** A session in the key order the API writes it: the order a backup file keeps. */
function session(steps: number, mark = 0): Session {
  return {
    rules_version: '1.0.0',
    ruleset: { modules: [] },
    start: { xp: 0 },
    log: Array.from({ length: steps }, (_, index) => ({ command: 'rest', input: { n: index, mark } })),
    actor: { xp: steps * 10 + mark },
  } as unknown as Session;
}

function save(id: string, steps: number, played = '2026-12-01T10:00:00.000Z', mark = 0): SaveRecord {
  return { id, name: `Game ${id}`, rules_version: '1.0.0', last_played: played, last_backup: null, session: session(steps, mark) };
}

const header = (record: SaveRecord): SaveRecord => ({ ...record, session: { ...record.session, log: [] }, steps: record.session.log.length });

/** Everything a store of an open database holds, keys and values. */
function raw(factory: IDBFactory, store: string): Promise<{ key: unknown; value: unknown }[]> {
  return new Promise((resolve, reject) => {
    const open = factory.open(SAVES_DATABASE.name);
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const database = open.result;
      const rows: { key: unknown; value: unknown }[] = [];
      const cursor = database.transaction(store, 'readonly').objectStore(store).openCursor();
      cursor.onsuccess = () => {
        if (cursor.result) {
          rows.push({ key: cursor.result.key, value: cursor.result.value });
          cursor.result.continue();
        } else {
          database.close();
          resolve(rows);
        }
      };
      cursor.onerror = () => reject(cursor.error);
    };
  });
}

function indexNames(factory: IDBFactory, store: string): Promise<string[]> {
  return new Promise((resolve, reject) => {
    const open = factory.open(SAVES_DATABASE.name);
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const names = [...open.result.transaction(store, 'readonly').objectStore(store).indexNames];
      open.result.close();
      resolve(names);
    };
  });
}

/** Records in a saves database at version 1 as the old code wrote them: whole, log and all. */
function atVersionOne(factory: IDBFactory, records: SaveRecord[]): Promise<void> {
  return new Promise((resolve, reject) => {
    const open = factory.open(SAVES_DATABASE.name, 1);
    open.onupgradeneeded = () => open.result.createObjectStore('saves', { keyPath: 'id' });
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const transaction = open.result.transaction('saves', 'readwrite');
      for (const record of records) transaction.objectStore('saves').put(record);
      transaction.oncomplete = () => {
        open.result.close();
        resolve();
      };
    };
  });
}

let factory: IDBFactory;
const open = (): SaveStore => indexedDbStore(SAVES_DATABASE.name, { factory: factory as never, status });

beforeEach(() => {
  factory = new IDBFactory();
  vi.stubGlobal('IDBKeyRange', IDBKeyRange);
});
afterEach(() => vi.restoreAllMocks());

describe('the saves database', () => {
  it('is at version 2, with a steps store and an index of saves on changed_at', async () => {
    expect(SAVES_DATABASE.version).toBe(2);
    await open().put(save('a', 1));
    expect(await indexNames(factory, 'saves')).toContain(SAVES_BY_CHANGED_AT);
    expect(await raw(factory, STEPS_STORE)).toHaveLength(1);
  });

  it('keeps one record per step, keyed [save id, index], and a header with no log', async () => {
    await open().put(save('a', 3));
    expect((await raw(factory, STEPS_STORE)).map((row) => row.key)).toEqual([['a', 0], ['a', 1], ['a', 2]]);
    const [stored] = await raw(factory, 'saves');
    expect(JSON.stringify(stored.value)).not.toContain('"command"');
    expect((stored.value as { steps: number; changed_at: string }).steps).toBe(3);
    expect((stored.value as { changed_at: string }).changed_at).toBe('2026-12-01T10:00:00.000Z');
  });
});

describe('reading a save', () => {
  it('gives back the save as it was put, the steps joined into the log', async () => {
    const store = open();
    const record = save('a', 4);
    await store.put(record);
    expect(await store.get('a')).toEqual(record);
    expect(JSON.stringify((await store.get('a'))!.session)).toBe(JSON.stringify(record.session));
    expect(await store.get('nobody')).toBeUndefined();
    expect(await store.all()).toEqual([record]);
  });

  it('lists the saves without their steps, the latest change first', async () => {
    const store = open();
    const [old, middle, latest] = [save('a', 2, '2026-12-01T10:00:00.000Z'), save('b', 5, '2026-12-02T10:00:00.000Z'), save('c', 1, '2026-12-03T10:00:00.000Z')];
    for (const record of [middle, latest, old]) await store.put(record);
    expect(await store.list()).toEqual([header(latest), header(middle), header(old)]);
  });

  it('reads only the saves store to list them', async () => {
    const store = open();
    await store.put(save('a', 3));
    const touched: string[] = [];
    const original = IDBDatabase.prototype.transaction;
    vi.spyOn(IDBDatabase.prototype, 'transaction').mockImplementation(function (this: IDBDatabase, stores: string | Iterable<string>, ...rest: unknown[]) {
      touched.push(...(typeof stores === 'string' ? [stores] : [...stores]));
      return (original as (...args: unknown[]) => IDBTransaction).call(this, stores, ...rest);
    });
    await store.list();
    expect(touched).toEqual(['saves']);
  });

  it('keeps what the session holds besides its log', async () => {
    const store = open();
    const record = save('a', 2);
    (record.session as unknown as Record<string, unknown>)['party'] = [{ id: 'mara' }];
    (record.session as unknown as Record<string, unknown>)['encounter'] = { round: 3 };
    await store.put(record);
    expect(await store.get('a')).toEqual(record);
  });
});

describe('autosave', () => {
  it('writes one step record and one header each time, over 200 steps', async () => {
    const store = open();
    const writes: string[] = [];
    const original = IDBObjectStore.prototype.put;
    vi.spyOn(IDBObjectStore.prototype, 'put').mockImplementation(function (this: IDBObjectStore, ...args: unknown[]) {
      writes.push(this.name);
      return (original as (...a: unknown[]) => IDBRequest).apply(this, args);
    });
    for (let steps = 1; steps <= 200; steps++) {
      writes.length = 0;
      await store.put(save('a', steps));
      expect(writes.filter((name) => name === STEPS_STORE)).toHaveLength(1);
      expect(writes.filter((name) => name === 'saves')).toHaveLength(1);
    }
    expect(await raw(factory, STEPS_STORE)).toHaveLength(200);
    expect((await store.get('a'))!.session.log).toHaveLength(200);
  });

  it('writes no step when only the save changed', async () => {
    const store = open();
    await store.put(save('a', 3));
    const writes: string[] = [];
    const original = IDBObjectStore.prototype.put;
    vi.spyOn(IDBObjectStore.prototype, 'put').mockImplementation(function (this: IDBObjectStore, ...args: unknown[]) {
      writes.push(this.name);
      return (original as (...a: unknown[]) => IDBRequest).apply(this, args);
    });
    await store.put({ ...save('a', 3), last_backup: '2026-12-05T10:00:00.000Z' });
    expect(writes).toEqual(['saves']);
    expect((await store.get('a'))!.last_backup).toBe('2026-12-05T10:00:00.000Z');
  });

  it('is one transaction: a step that fails to write leaves the count where it was', async () => {
    const store = open();
    await store.put(save('a', 3));
    const original = IDBObjectStore.prototype.put;
    vi.spyOn(IDBObjectStore.prototype, 'put').mockImplementation(function (this: IDBObjectStore, ...args: unknown[]) {
      if (this.name === STEPS_STORE) throw new DOMException('full', 'QuotaExceededError');
      return (original as (...a: unknown[]) => IDBRequest).apply(this, args);
    });
    await expect(store.put(save('a', 4))).rejects.toThrow();
    vi.restoreAllMocks();
    expect((await store.get('a'))!.session.log).toHaveLength(3);
    expect((await store.list())[0].steps).toBe(3);
    expect(await raw(factory, STEPS_STORE)).toHaveLength(3);
  });

  it('drops the steps a shorter log no longer has', async () => {
    const store = open();
    await store.put(save('a', 5));
    await store.put(save('a', 2));
    expect((await store.get('a'))!.session.log).toHaveLength(2);
    expect(await raw(factory, STEPS_STORE)).toHaveLength(2);
  });
});

describe('removing a save', () => {
  it('deletes its header and its steps and no other save\'s', async () => {
    const store = open();
    await store.put(save('a', 3));
    await store.put(save('b', 2, '2026-12-02T10:00:00.000Z'));
    await store.remove('a');
    expect((await store.list()).map((entry) => entry.id)).toEqual(['b']);
    expect((await raw(factory, STEPS_STORE)).map((row) => row.key)).toEqual([['b', 0], ['b', 1]]);
    expect(await store.get('a')).toBeUndefined();
  });
});

describe('upgrading from version 1', () => {
  const [first, second] = [save('one', 3, '2026-11-01T10:00:00.000Z', 1), save('two', 5, '2026-11-02T10:00:00.000Z', 2)];

  it('splits every save\'s log into steps, and both saves replay to the same actor', async () => {
    await atVersionOne(factory, [first, second]);
    const store = open();
    expect((await store.list()).map((entry) => [entry.id, entry.steps])).toEqual([['two', 5], ['one', 3]]);
    expect(await raw(factory, STEPS_STORE)).toHaveLength(8);
    expect((await store.get('one'))!.session.actor).toEqual(first.session.actor);
    expect((await store.get('two'))!.session.actor).toEqual(second.session.actor);
    expect((await store.get('two'))!.session.log).toEqual(second.session.log);
  });

  it('rewrites each save without its log', async () => {
    await atVersionOne(factory, [first, second]);
    await open().list();
    for (const row of await raw(factory, 'saves')) {
      expect(JSON.stringify(row.value)).not.toContain('"command"');
      expect((row.value as { changed_at: string }).changed_at).toBeDefined();
    }
  });

  it('gives back each save exactly as version 1 held it', async () => {
    await atVersionOne(factory, [first, second]);
    const all = await open().all();
    expect(all.map((record) => JSON.stringify(record)).sort()).toEqual([first, second].map((record) => JSON.stringify(record)).sort());
  });

  it('does not split again when it opens again', async () => {
    await atVersionOne(factory, [first, second]);
    await open().list();
    await open().list();
    expect(await raw(factory, STEPS_STORE)).toHaveLength(8);
  });
});

describe('the saves service over the log', () => {
  const api = { replay: async (saved: Session) => ({ session: saved, matches: true }) };

  function service(store: SaveStore): Saves {
    TestBed.configureTestingModule({ providers: [{ provide: API, useValue: api }, { provide: SAVE_STORE, useValue: store }] });
    return TestBed.inject(Saves);
  }

  it('lists saves without their log and resumes the latest in full', async () => {
    const store = memoryStore();
    await store.put(save('a', 2, '2026-12-01T10:00:00.000Z'));
    await store.put(save('b', 4, '2026-12-02T10:00:00.000Z'));
    const saves = service(store);
    await saves.load();
    expect(saves.list().map((entry) => [entry.id, entry.steps, entry.session.log.length])).toEqual([['b', 4, 0], ['a', 2, 0]]);
    expect(saves.current()!.id).toBe('b');
    expect(saves.current()!.session.log).toHaveLength(4);
  });

  it('gives a listed save\'s session in full', async () => {
    const store = memoryStore();
    await store.put(save('a', 3));
    const saves = service(store);
    await saves.load();
    expect((await saves.session('a')).log).toHaveLength(3);
    await expect(saves.session('nobody')).rejects.toThrow();
  });

  it('resumes another save in full', async () => {
    const store = memoryStore();
    await store.put(save('a', 2, '2026-12-01T10:00:00.000Z'));
    await store.put(save('b', 4, '2026-12-02T10:00:00.000Z'));
    const saves = service(store);
    await saves.load();
    await saves.resume('a');
    expect(saves.current()!.id).toBe('a');
    expect(saves.current()!.session.log).toHaveLength(2);
  });

  it('plays 200 steps over IndexedDB, writes one step each, and resumes them after a reload', async () => {
    const store = open();
    const saves = service(store);
    await saves.begin('Mara', session(0));
    for (let steps = 1; steps <= 200; steps++) await saves.record(saves.current()!.id, session(steps));
    expect(await raw(factory, STEPS_STORE)).toHaveLength(200);
    TestBed.resetTestingModule();
    const reloaded = service(open());
    await reloaded.load();
    expect(reloaded.current()!.session.log).toHaveLength(200);
    expect(reloaded.list()[0].steps).toBe(200);
    expect(reloaded.list()[0].session.log).toHaveLength(0);
  });

  it('exports an upgraded version 1 save byte for byte as version 1 exported it', async () => {
    const original = save('one', 4, '2026-11-01T10:00:00.000Z', 7);
    await atVersionOne(factory, [original]);
    const saves = service(open());
    await saves.load();
    const file = await saves.backup('one');
    expect(file.text).toBe(`${JSON.stringify(original.session, null, 2)}\n`);
  });
});

describe('a store that cannot write', () => {
  function failing(): SaveStore & { broken: boolean } {
    const inner = memoryStore();
    const store = {
      broken: true,
      all: () => inner.all(),
      list: async () => {
        if (store.broken) throw new DOMException('no storage', 'InvalidStateError');
        return inner.list();
      },
      get: async (id: string) => {
        if (store.broken) throw new DOMException('no storage', 'InvalidStateError');
        return inner.get(id);
      },
      put: async (record: SaveRecord) => {
        if (store.broken) throw new DOMException('full', 'QuotaExceededError');
        return inner.put(record);
      },
      remove: async (id: string) => inner.remove(id),
    };
    return store;
  }

  it('keeps the save in memory, says so, and serves it from list and get', async () => {
    const reported: unknown[] = [];
    const store = withMemorySaves(failing(), { report: (error) => reported.push(error) });
    await store.put(save('a', 3));
    expect(reported).toHaveLength(1);
    expect((await store.get('a'))!.session.log).toHaveLength(3);
    expect(await store.list()).toEqual([header(save('a', 3))]);
  });

  it('writes it through once storage works again', async () => {
    const inner = failing();
    const store = withMemorySaves(inner, { report: () => undefined });
    await store.put(save('a', 3));
    inner.broken = false;
    await store.put(save('a', 4));
    expect((await inner.get('a'))!.session.log).toHaveLength(4);
    expect((await store.get('a'))!.session.log).toHaveLength(4);
  });

  it('forgets a save that was removed even when its delete failed', async () => {
    const reported: unknown[] = [];
    const inner = memoryStore();
    await inner.put(save('a', 1));
    const store = withMemorySaves({ ...inner, remove: async () => { throw new DOMException('no', 'InvalidStateError'); } }, { report: (error) => reported.push(error) });
    await store.remove('a');
    expect(reported).toHaveLength(1);
    expect(await store.list()).toEqual([]);
    expect(await store.get('a')).toBeUndefined();
  });
});

describe('the status of the real token', () => {
  it('builds the injection token\'s store without throwing', () => {
    TestBed.configureTestingModule({ providers: [{ provide: API, useValue: {} }] });
    expect(() => TestBed.inject(StorageStatus)).not.toThrow();
    expect(typeof TestBed.inject(SAVE_STORE).list).toBe('function');
  });
});
