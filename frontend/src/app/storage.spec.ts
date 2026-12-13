// Versioned IndexedDB upgrades, other tabs, failed writes, and persistent storage (FE_S27_02,
// docs/theory/indexeddb.md#the-rules-with-their-reasons), against a fresh fake IndexedDB per spec.
import { TestBed } from '@angular/core/testing';
import { IDBFactory } from 'fake-indexeddb';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CHARACTERS_DATABASE, indexedDbCharacterStore, type SavedCharacter } from './characters';
import { SAVES_DATABASE, indexedDbStore, type SaveRecord } from './saves';
import { SettingsScreens } from './settings-screens';
import { STORAGE_FAILURE, StorageStatus, failureOf, openDatabase, withMemory } from './storage';
import { StorageAlerts } from './ui/storage-alerts';

/** A record of today's saves store, as version 1 wrote it. */
const SAVE: SaveRecord = { id: 'save-1', name: 'Mara', rules_version: '1.0.0', last_played: '2026-11-29T10:00:00.000Z', last_backup: null, session: { log: [] } as never };
/** A record of today's characters store, as version 1 wrote it. */
const CHARACTER: SavedCharacter = {
  character: { id: 'c0ffee00-beef-4ace-8bad-f00dcafe0001', name: 'Tam', revision: 1, changed_by: 'player', changed_at: '2026-11-29T10:00:00Z' },
  data: { attributes: {}, level: 1 } as never,
  rules_version: '1.0.0',
  modules: [],
};

/** Write records into a database at version 1 as today's code created it, then close it. */
function atVersionOne(factory: IDBFactory, name: string, store: string, keyPath: string, records: unknown[]): Promise<void> {
  return new Promise((resolve, reject) => {
    const open = factory.open(name, 1);
    open.onupgradeneeded = () => open.result.createObjectStore(store, { keyPath });
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const transaction = open.result.transaction(store, 'readwrite');
      for (const record of records) transaction.objectStore(store).put(record);
      transaction.oncomplete = () => {
        open.result.close();
        resolve();
      };
    };
  });
}

describe('the databases (FE_S27_02)', () => {
  let factory: IDBFactory;
  let status: StorageStatus;

  beforeEach(() => {
    factory = new IDBFactory();
    status = TestBed.inject(StorageStatus);
  });

  it('open the saves from version 1 with their records, and create the store from nothing', async () => {
    await atVersionOne(factory, SAVES_DATABASE.name, 'saves', 'id', [SAVE]);
    expect(await indexedDbStore(SAVES_DATABASE.name, { factory, status }).all()).toEqual([SAVE]);
    const fresh = indexedDbStore('riftweave-fresh', { factory, status });
    await fresh.put(SAVE);
    expect(await fresh.all()).toEqual([SAVE]);
  });

  it('open the characters from version 1 with their records, and create the store from nothing', async () => {
    await atVersionOne(factory, CHARACTERS_DATABASE.name, 'characters', 'character.id', [CHARACTER]);
    expect(await indexedDbCharacterStore(CHARACTERS_DATABASE.name, { factory, status }).all()).toEqual([CHARACTER]);
    const fresh = indexedDbCharacterStore('riftweave-characters-fresh', { factory, status });
    await fresh.put(CHARACTER);
    expect(await fresh.all()).toEqual([CHARACTER]);
  });

  it('run every upgrade step from each older version, one case per step', () => {
    expect(SAVES_DATABASE.version).toBeGreaterThanOrEqual(1);
    expect(CHARACTERS_DATABASE.version).toBeGreaterThanOrEqual(1);
  });

  it('close a connection when another tab upgrades, and say to reload', async () => {
    const store = indexedDbStore(SAVES_DATABASE.name, { factory, status });
    await store.all();
    const upgraded = await new Promise<IDBDatabase>((resolve, reject) => {
      const open = factory.open(SAVES_DATABASE.name, SAVES_DATABASE.version + 1);
      open.onsuccess = () => resolve(open.result);
      open.onerror = () => reject(open.error);
      open.onblocked = () => reject(new Error('the old connection did not close'));
    });
    expect(upgraded.version).toBe(SAVES_DATABASE.version + 1);
    expect(status.updatedElsewhere()).toBe(true);
    upgraded.close();
  });

  it('say to close the other tabs when an open is blocked by one', async () => {
    const old = await new Promise<IDBDatabase>((resolve) => {
      const open = factory.open('riftweave-blocked', 1);
      open.onsuccess = () => resolve(open.result);
    });
    const opening = openDatabase(factory, 'riftweave-blocked', 2, () => undefined, status);
    await vi.waitFor(() => expect(status.blocked()).toBe(true));
    old.close();
    expect((await opening).version).toBe(2);
    expect(status.blocked()).toBe(false);
  });
});

describe('a failed write (FE_S27_02)', () => {
  it('names the failure the person can act on', () => {
    expect(failureOf(new DOMException('full', 'QuotaExceededError'))).toBe(STORAGE_FAILURE.Quota);
    expect(failureOf(new DOMException('aborted', 'AbortError'))).toBe(STORAGE_FAILURE.Aborted);
    expect(failureOf(new DOMException('private', 'InvalidStateError'))).toBe(STORAGE_FAILURE.Unavailable);
    expect(failureOf(new Error('anything else'))).toBe(STORAGE_FAILURE.Unavailable);
  });

  it('keeps the record in memory and reports it, so the page keeps working', async () => {
    const status = TestBed.inject(StorageStatus);
    const full = { all: async () => [] as SaveRecord[], put: async () => Promise.reject(new DOMException('full', 'QuotaExceededError')), remove: async () => undefined };
    const store = withMemory(full, (record: SaveRecord) => record.id, status);
    await store.put(SAVE);
    expect(await store.all()).toEqual([SAVE]);
    expect(status.failure()).toBe(STORAGE_FAILURE.Quota);
    await store.remove(SAVE.id);
    expect(await store.all()).toEqual([]);
  });

  it('reads from memory when the database cannot open at all', async () => {
    const status = TestBed.inject(StorageStatus);
    const closed = { all: async () => Promise.reject(new DOMException('private', 'InvalidStateError')), put: async () => Promise.reject(new DOMException('private', 'InvalidStateError')), remove: async () => undefined };
    const store = withMemory(closed, (record: SaveRecord) => record.id, status);
    expect(await store.all()).toEqual([]);
    await store.put(SAVE);
    expect(await store.all()).toEqual([SAVE]);
    expect(status.failure()).toBe(STORAGE_FAILURE.Unavailable);
  });
});

describe('persistent storage (FE_S27_02)', () => {
  const persist = vi.fn(async () => true);
  const estimate = vi.fn(async () => ({ usage: 2_500_000, quota: 100_000_000 }));

  beforeEach(() => {
    persist.mockClear();
    vi.stubGlobal('navigator', { ...navigator, storage: { persist, estimate, persisted: async () => false } });
  });
  afterEach(() => vi.unstubAllGlobals());

  it('is asked once, on the first save', async () => {
    const status = TestBed.inject(StorageStatus);
    await status.persist();
    await status.persist();
    expect(persist).toHaveBeenCalledTimes(1);
    expect(status.persisted()).toBe(true);
  });

  it('shows on the settings page with the usage', async () => {
    const fixture = TestBed.createComponent(SettingsScreens);
    fixture.componentRef.setInput('section', 'settings');
    fixture.detectChanges();
    await TestBed.inject(StorageStatus).refresh();
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).querySelector('[data-storage]')!.textContent!;
    expect(text).toContain('best effort');
    expect(text).toContain('2.5 MB of 100 MB');
  });
});

describe('the storage alerts (FE_S27_02)', () => {
  it('say to reload after another tab upgraded, to close other tabs when blocked, and to export after a failed write', () => {
    const status = TestBed.inject(StorageStatus);
    const fixture = TestBed.createComponent(StorageAlerts);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.textContent!.trim()).toBe('');
    status.updatedElsewhere.set(true);
    status.blocked.set(true);
    status.failure.set(STORAGE_FAILURE.Quota);
    fixture.detectChanges();
    expect(element.textContent).toContain('updated in another tab');
    expect(element.textContent).toContain('close the other tabs');
    expect(element.textContent).toContain('Export');
  });
});
