// Saves in the browser (docs/backend/frontend.md#saves): every session step is written to IndexedDB
// before the next one runs, and a backup file is the session JSON itself, so it replays in the
// agent CLI (`riftweave session`, operation replay) and through the API. localStorage is not used:
// it is small, and it blocks the page.
import { InjectionToken, Service, inject, signal } from '@angular/core';
import { API, type Session } from './api';
import { StorageStatus, openDatabase, withMemory, type OpenOptions } from './storage';

/** One saved game: the session and what the list shows of it. Dates are ISO strings. */
export interface SaveRecord {
  id: string;
  name: string;
  rules_version: string;
  last_played: string;
  last_backup: string | null;
  session: Session;
  /** On a list entry only: how many steps the save holds; its `session.log` is then empty (FE_S27_03). */
  steps?: number;
}

/** Where saves live. IndexedDB in the browser; a map in the unit specs. */
export interface SaveStore {
  /** Every save in full, its steps joined back into the session's log. */
  all(): Promise<SaveRecord[]>;
  /** Every save without its steps, the latest change first: `session.log` is empty and `steps` is the count. */
  list(): Promise<SaveRecord[]>;
  /** One save in full, or undefined. */
  get(id: string): Promise<SaveRecord | undefined>;
  /** A save in full; the store writes only the steps it does not hold yet. */
  put(record: SaveRecord): Promise<void>;
  remove(id: string): Promise<void>;
}

/** What opening a backup file found, before the player keeps it. */
export interface Opened {
  name: string;
  saved: Session;
  replayed: Session;
  /** The replay rebuilt the saved actor from its start and log. */
  matches: boolean;
  /** The rules the file was made with, and the ones it was replayed under. */
  savedVersion: string;
  currentVersion: string;
}

/** A backup older than this many days, or none at all, is worth a reminder. */
export const BACKUP_DAYS = 7;

/** The backup file's name for a save. */
export function backupName(record: SaveRecord): string {
  return `${record.name.replace(/[^\w.-]+/g, '-').toLowerCase()}.riftweave.json`;
}

/** Whether a save's last backup is missing or older than BACKUP_DAYS at `now`. */
export function needsBackup(record: SaveRecord, now: Date = new Date()): boolean {
  if (record.last_backup === null) {
    return true;
  }
  return now.getTime() - new Date(record.last_backup).getTime() > BACKUP_DAYS * 24 * 60 * 60 * 1000;
}

/** A d100 roll from the browser's cryptographic generator; the caller writes it into the step. */
export function rollD100(): number {
  const [value] = crypto.getRandomValues(new Uint32Array(1));
  return 1 + (value % 100);
}

function request<T>(call: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    call.onsuccess = () => resolve(call.result);
    call.onerror = () => reject(call.error);
  });
}

/** The saves' database and the version this build opens it at. */
export const SAVES_DATABASE = { name: 'riftweave', version: 2 } as const;
const SAVES = 'saves';
/** The store of one record per step, keyed [save id, index] (FE_S27_03). */
export const STEPS_STORE = 'steps';
/** The index of `saves` on `changed_at`. */
export const SAVES_BY_CHANGED_AT = 'changed_at';

/** Take the saves' database from the version it had to the newest, one case per step. */
export function upgradeSaves(database: IDBDatabase, oldVersion: number): void {
  for (let version = oldVersion; version < SAVES_DATABASE.version; version++) {
    switch (version) {
      case 0:
        database.createObjectStore(SAVES, { keyPath: 'id' });
        break;
    }
  }
}

/** The saves in IndexedDB, database `riftweave`, store `saves`, keyed by `id`. */
export function indexedDbStore(name: string = SAVES_DATABASE.name, options: OpenOptions = {}): SaveStore {
  let opened: Promise<IDBDatabase> | null = null;
  const database = (): Promise<IDBDatabase> => {
    opened ??= openDatabase(options.factory ?? indexedDB, name, SAVES_DATABASE.version, upgradeSaves, options.status ?? new StorageStatus());
    return opened;
  };
  const store = async (mode: IDBTransactionMode): Promise<IDBObjectStore> => (await database()).transaction(SAVES, mode).objectStore(SAVES);
  const done = (objects: IDBObjectStore): Promise<void> =>
    new Promise((resolve, reject) => {
      objects.transaction.oncomplete = () => resolve();
      objects.transaction.onerror = () => reject(objects.transaction.error);
      objects.transaction.onabort = () => reject(objects.transaction.error ?? new DOMException('the write was aborted', 'AbortError'));
    });
  return {
    async all() {
      return request((await store('readonly')).getAll() as IDBRequest<SaveRecord[]>);
    },
    async put(record) {
      const objects = await store('readwrite');
      objects.put(record);
      await done(objects);
    },
    async remove(id) {
      const objects = await store('readwrite');
      objects.delete(id);
      await done(objects);
    },
    async list() {
      throw new Error('not implemented');
    },
    async get(_id) {
      throw new Error('not implemented');
    },
  };
}

/** A store that keeps working from memory when storage does not (FE_S27_02) for the saves: a write that fails
 * is kept and reported, `list` and `get` serve it, and a read that fails returns what memory holds. */
export function withMemorySaves(store: SaveStore, _status: Pick<StorageStatus, 'report'>): SaveStore {
  return store;
}

/** Saves in memory, for the unit specs. */
export function memoryStore(): SaveStore & { records: Map<string, SaveRecord> } {
  const records = new Map<string, SaveRecord>();
  return {
    records,
    all: async () => [...records.values()].map((record) => structuredClone(record)),
    put: async (record) => void records.set(record.id, structuredClone(record)),
    remove: async (id) => void records.delete(id),
    list: async () =>
      [...records.values()]
        .sort((a, b) => b.last_played.localeCompare(a.last_played))
        .map((record) => ({ ...structuredClone(record), session: { ...structuredClone(record.session), log: [] }, steps: record.session.log.length })),
    get: async (id) => (records.has(id) ? structuredClone(records.get(id)) : undefined),
  };
}

export const SAVE_STORE = new InjectionToken<SaveStore>('riftweave saves', {
  providedIn: 'root',
  factory: () => {
    const status = inject(StorageStatus);
    return withMemorySaves(indexedDbStore(SAVES_DATABASE.name, { status }), status);
  },
});

function isSession(value: unknown): value is Session {
  const session = value as Record<string, unknown> | null;
  return typeof session === 'object' && session !== null && 'start' in session && Array.isArray(session['log']) && 'actor' in session && 'ruleset' in session;
}

@Service()
export class Saves {
  private readonly store = inject(SAVE_STORE);
  private readonly api = inject(API);

  /** Every save, the latest played first. */
  readonly list = signal<SaveRecord[]>([]);
  /** The save in play: a reload resumes it. */
  readonly current = signal<SaveRecord | null>(null);
  private readonly storage = inject(StorageStatus);
  /** Whether the browser agreed to keep this site's storage; null before it is asked. */
  readonly persisted = this.storage.persisted;

  /** Read the saves and resume the latest. */
  async load(): Promise<void> {
    const all = (await this.store.all()).sort((a, b) => b.last_played.localeCompare(a.last_played));
    this.list.set(all);
    this.current.set(all[0] ?? null);
  }

  /** A new save for a session that just started; it is in the store when this returns. */
  async begin(name: string, session: Session): Promise<SaveRecord> {
    const record: SaveRecord = {
      id: crypto.randomUUID(),
      name,
      rules_version: session.rules_version ?? '',
      last_played: new Date().toISOString(),
      last_backup: null,
      session,
    };
    await this.write(record);
    void this.persist();
    return record;
  }

  /** Autosave: the session after a step, in the store before the next step runs. */
  async record(session: Session): Promise<void> {
    const current = this.current();
    if (current === null) {
      return;
    }
    await this.write({ ...current, session, last_played: new Date().toISOString() });
  }

  async resume(id: string): Promise<void> {
    const record = this.list().find((save) => save.id === id) ?? null;
    if (record !== null) {
      await this.write({ ...record, last_played: new Date().toISOString() });
    }
  }

  async remove(id: string): Promise<void> {
    await this.store.remove(id);
    await this.load();
  }

  /** A save's session in full, the steps joined into its log (FE_S27_03). */
  async session(_id: string): Promise<Session> {
    throw new Error('not implemented');
  }

  /** The backup file of a save: the session JSON itself. Marks the save as backed up. */
  async backup(id: string): Promise<{ name: string; text: string }> {
    const record = this.list().find((save) => save.id === id);
    if (record === undefined) {
      throw new Error(`no save ${id}`);
    }
    await this.store.put({ ...record, last_backup: new Date().toISOString() });
    await this.load();
    this.current.set(this.list().find((save) => save.id === this.current()?.id) ?? this.current());
    return { name: backupName(record), text: `${JSON.stringify(record.session, null, 2)}\n` };
  }

  /** Read a backup file and replay it under the current rules. Nothing is saved until `keep`. */
  async open(name: string, text: string): Promise<Opened> {
    let parsed: unknown;
    try {
      parsed = JSON.parse(text);
    } catch {
      throw new Error(`${name} is not JSON`);
    }
    if (!isSession(parsed)) {
      throw new Error(`${name} is not a Riftweave save: it needs ruleset, start, log, and actor`);
    }
    const answer = await this.api.replay(parsed);
    const replayed = answer.session;
    return {
      name: name.replace(/\.riftweave\.json$|\.json$/, ''),
      saved: parsed,
      replayed,
      matches: answer.matches ?? false,
      savedVersion: parsed.rules_version ?? 'unknown',
      currentVersion: replayed.rules_version ?? '',
    };
  }

  /** Keep an opened file as a save: the replayed game, or the actor as the file saved it. */
  async keep(opened: Opened, which: 'replayed' | 'saved'): Promise<SaveRecord> {
    return this.begin(opened.name, which === 'replayed' ? opened.replayed : opened.saved);
  }

  /** Ask the browser to keep this site's storage (a browser may clear it otherwise), once. */
  persist(): Promise<void> {
    return this.storage.persist();
  }

  private async write(record: SaveRecord): Promise<void> {
    await this.store.put(record);
    await this.load();
    this.current.set(this.list().find((save) => save.id === record.id) ?? record);
  }
}
