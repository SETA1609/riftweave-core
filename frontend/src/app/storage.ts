// See storage.md.
import { Service, signal } from '@angular/core';

/** What went wrong with a write, said so the person can act on it. */
export const STORAGE_FAILURE = { Quota: 'quota', Unavailable: 'unavailable', Aborted: 'aborted' } as const;
export type StorageFailure = (typeof STORAGE_FAILURE)[keyof typeof STORAGE_FAILURE];

/** The failure a DOMException's name means; anything else is storage that is not there. */
const FAILURE_BY_NAME: Readonly<Record<string, StorageFailure>> = {
  QuotaExceededError: STORAGE_FAILURE.Quota,
  AbortError: STORAGE_FAILURE.Aborted,
  InvalidStateError: STORAGE_FAILURE.Unavailable,
  SecurityError: STORAGE_FAILURE.Unavailable,
  UnknownError: STORAGE_FAILURE.Unavailable,
  NotFoundError: STORAGE_FAILURE.Unavailable,
};

export function failureOf(error: unknown): StorageFailure {
  const name = error instanceof DOMException || error instanceof Error ? error.name : '';
  return FAILURE_BY_NAME[name] ?? STORAGE_FAILURE.Unavailable;
}

/** How much this site stores, from `navigator.storage.estimate()`. */
export interface Usage {
  readonly usage: number;
  readonly quota: number;
}

@Service()
export class StorageStatus {
  /** Another tab opened a newer version: this tab's connections closed. */
  readonly updatedElsewhere = signal(false);
  /** An open waits for another tab to close its connection. */
  readonly blocked = signal(false);
  /** The last write that failed; the page keeps the data in memory. */
  readonly failure = signal<StorageFailure | null>(null);
  /** Whether the browser keeps this site's storage; null before it is known. */
  readonly persisted = signal<boolean | null>(null);
  readonly usage = signal<Usage | null>(null);
  private asked = false;

  /** Ask once for persistent storage, from the first save. */
  async persist(): Promise<void> {
    if (this.asked) return;
    this.asked = true;
    try {
      this.persisted.set((await navigator.storage?.persist?.()) ?? false);
    } catch {
      this.persisted.set(false);
    }
  }

  /** Read whether storage is persistent and how much is used, for the settings page. */
  async refresh(): Promise<void> {
    try {
      if (this.persisted() === null) this.persisted.set((await navigator.storage?.persisted?.()) ?? false);
      const estimate = await navigator.storage?.estimate?.();
      if (estimate) this.usage.set({ usage: estimate.usage ?? 0, quota: estimate.quota ?? 0 });
    } catch {
      this.usage.set(null);
    }
  }

  report(error: unknown): void {
    this.failure.set(failureOf(error));
  }
}

/** What an open tells the page about other tabs. */
export type OpenStatus = Pick<StorageStatus, 'updatedElsewhere' | 'blocked'>;

/** Where a store opens its database, and what it tells the page about other tabs. */
export interface OpenOptions {
  readonly factory?: IDBFactory;
  readonly status?: OpenStatus;
}

/** One upgrade step's work: the database, the version it starts from, and the upgrade's own
 * transaction, through which a step reads and moves records. */
export type Upgrade = (database: IDBDatabase, oldVersion: number, transaction: IDBTransaction) => void;

/** Open a database at its version, running its upgrade, closing on another tab's newer version,
 * and saying when another tab blocks the open. */
export function openDatabase(factory: IDBFactory, name: string, version: number, upgrade: Upgrade, status: OpenStatus): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const open = factory.open(name, version);
    open.onupgradeneeded = (event) => upgrade(open.result, event.oldVersion, open.transaction as IDBTransaction);
    open.onblocked = () => status.blocked.set(true);
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const database = open.result;
      database.onversionchange = () => {
        database.close();
        status.updatedElsewhere.set(true);
      };
      status.blocked.set(false);
      resolve(database);
    };
  });
}

/** The three calls a store makes. */
export interface RecordStore<T> {
  all(): Promise<T[]>;
  put(record: T): Promise<void>;
  remove(key: string): Promise<void>;
}

/** A store that keeps working from memory: a write that fails is kept here and reported, and a
 * read that fails returns what memory holds. Memory wins over the database for the same key. */
export function withMemory<T>(store: RecordStore<T>, keyOf: (record: T) => string, status: Pick<StorageStatus, 'report'>): RecordStore<T> {
  const kept = new Map<string, T>();
  const removed = new Set<string>();
  return {
    async all() {
      let stored: T[] = [];
      try {
        stored = await store.all();
      } catch (error) {
        status.report(error);
      }
      const merged = new Map(stored.map((record) => [keyOf(record), record]));
      for (const key of removed) merged.delete(key);
      for (const [key, record] of kept) merged.set(key, record);
      return [...merged.values()];
    },
    async put(record) {
      const key = keyOf(record);
      removed.delete(key);
      try {
        await store.put(record);
        kept.delete(key);
      } catch (error) {
        kept.set(key, structuredClone(record));
        status.report(error);
      }
    },
    async remove(key) {
      kept.delete(key);
      try {
        await store.remove(key);
        removed.delete(key);
      } catch (error) {
        removed.add(key);
        status.report(error);
      }
    },
  };
}
