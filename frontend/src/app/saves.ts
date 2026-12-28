// Saves in the browser (docs/backend/frontend.md#saves): every session step is written to IndexedDB
// before the next one runs, and a backup file is the session JSON itself, so it replays in the
// agent CLI (`riftweave session`, operation replay) and through the API. localStorage is not used:
// it is small, and it blocks the page. The log is append-only: a save is a header in `saves`, and each
// step is one record in `steps`, keyed [save id, index] (FE_S27_03, saves.md).
import { InjectionToken, Service, inject, signal } from '@angular/core';
import { API, type Session } from './api';
import { Characters } from './characters';
import { StorageStatus, openDatabase, type OpenOptions } from './storage';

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
  /** The character the game was started from (FE_S25_18): its id and the revision last read. */
  character?: SaveLink;
}

export interface SaveLink {
  id: string;
  revision: number;
}

/** `link` ties a new save to a character; `choose: false` leaves it to the play page to pick. */
export interface BeginOptions {
  link?: SaveLink;
  choose?: boolean;
}

/** A game the player started or resumed by hand, under the profile current at that moment. */
export interface ChosenSave {
  id: string;
  profile: string | undefined;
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

/** The saves' database and the version this build opens it at. */
export const SAVES_DATABASE = { name: 'riftweave', version: 2 } as const;
/** The store of one header per save, keyed by `id`. */
const SAVES = 'saves';
/** The store of one record per step, keyed [save id, index] (FE_S27_03). */
export const STEPS_STORE = 'steps';
/** The index of `saves` on `changed_at`. */
export const SAVES_BY_CHANGED_AT = 'changed_at';
/** The key path of `steps`: a step's key is [save id, index]. */
const STEP_KEY_PATH = ['save_id', 'index'] as const;
/** The index of `steps` on the save id: one save's steps, in index order, with no key range. */
const STEPS_BY_SAVE = 'save_id';
/** The session field that holds the steps. */
const LOG = 'log';

type Entry = Session['log'][number];

/** A save as the `saves` store holds it: its header, the step count, and when it last changed. */
interface Header extends SaveRecord {
  steps: number;
  changed_at: string;
}

/** One step as the `steps` store holds it. */
interface StepRow {
  save_id: string;
  index: number;
  entry: Entry;
}

function request<T>(call: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    call.onsuccess = () => resolve(call.result);
    call.onerror = () => reject(call.error);
  });
}

/** Resolves when the transaction commits; rejects when it aborts. */
function completion(transaction: IDBTransaction): Promise<void> {
  return new Promise((resolve, reject) => {
    transaction.oncomplete = () => resolve();
    transaction.onerror = () => reject(transaction.error);
    transaction.onabort = () => reject(transaction.error ?? new DOMException('the write was aborted', 'AbortError'));
  });
}

/** The session with its log replaced; the keys keep their order, so the JSON is the same. */
function withLog(session: Session, log: Entry[]): Session {
  return Object.fromEntries(Object.entries(session).map(([key, value]) => [key, key === LOG ? log : value])) as Session;
}

/** The header a save is stored as: its session without the log, the count, and the change time. */
function toHeader(record: SaveRecord, steps: number): Header {
  return { ...record, session: withLog(record.session, []), steps, changed_at: record.last_played };
}

/** A stored header and its steps' entries joined back into the record it was put as. */
function fullOf(header: Header, log: Entry[]): SaveRecord {
  const { steps: _steps, changed_at: _changed, ...record } = header;
  return { ...record, session: withLog(record.session, log) };
}

/** A save as a list entry: no log, and the count of steps it holds. */
function headerOf(record: SaveRecord): SaveRecord {
  return { ...record, session: withLog(record.session, []), steps: record.session.log.length };
}

function stepRow(id: string, index: number, entry: Entry): StepRow {
  return { save_id: id, index, entry };
}

/** A save's steps in index order, read through the index on the save id. */
function stepsOf(id: string, steps: IDBObjectStore): Promise<StepRow[]> {
  return request(steps.index(STEPS_BY_SAVE).getAll(id) as IDBRequest<StepRow[]>);
}

function sameEntry(stored: Entry | undefined, entry: Entry): boolean {
  return JSON.stringify(stored) === JSON.stringify(entry);
}

/** Write a save in the open transaction over both stores. A log that grew writes its new steps, and the
 * last stored step, to check it did not change; a log that did not grow is compared step by step and
 * only the steps that differ are written; the steps past a shorter log are deleted. */
async function writeSave(saves: IDBObjectStore, steps: IDBObjectStore, record: SaveRecord): Promise<void> {
  const log = record.session.log;
  const count = log.length;
  const header = await request(saves.get(record.id) as IDBRequest<Header | undefined>);
  const stored = header?.steps ?? 0;
  if (count > stored) {
    if (stored > 0) {
      const last = await request(steps.get([record.id, stored - 1]) as IDBRequest<StepRow | undefined>);
      if (!sameEntry(last?.entry, log[stored - 1])) {
        steps.put(stepRow(record.id, stored - 1, log[stored - 1]));
      }
    }
    for (let index = stored; index < count; index++) {
      steps.put(stepRow(record.id, index, log[index]));
    }
  } else {
    const rows = await stepsOf(record.id, steps);
    log.forEach((entry, index) => {
      if (!sameEntry(rows[index]?.entry, entry)) {
        steps.put(stepRow(record.id, index, entry));
      }
    });
    for (let index = count; index < stored; index++) {
      steps.delete([record.id, index]);
    }
  }
  saves.put(toHeader(record, count));
}

/** Move every save's log into `steps` and rewrite the save as a header, in the upgrade's transaction. */
function moveLogs(transaction: IDBTransaction): void {
  const saves = transaction.objectStore(SAVES);
  const steps = transaction.objectStore(STEPS_STORE);
  const cursor = saves.openCursor();
  cursor.onsuccess = () => {
    const current = cursor.result;
    if (current === null) {
      return;
    }
    const record = current.value as SaveRecord;
    record.session.log.forEach((entry, index) => steps.put(stepRow(record.id, index, entry)));
    current.update(toHeader(record, record.session.log.length));
    current.continue();
  };
}

/** Take the saves' database from the version it had to the newest, one case per step. */
export function upgradeSaves(database: IDBDatabase, oldVersion: number, transaction: IDBTransaction): void {
  for (let version = oldVersion; version < SAVES_DATABASE.version; version++) {
    switch (version) {
      case 0:
        database.createObjectStore(SAVES, { keyPath: 'id' });
        break;
      case 1:
        database.createObjectStore(STEPS_STORE, { keyPath: [...STEP_KEY_PATH] }).createIndex(STEPS_BY_SAVE, STEP_KEY_PATH[0]);
        transaction.objectStore(SAVES).createIndex(SAVES_BY_CHANGED_AT, 'changed_at');
        moveLogs(transaction);
        break;
    }
  }
}

/** The saves in IndexedDB, database `riftweave`: store `saves` by `id`, and store `steps` by [save id, index]. */
export function indexedDbStore(name: string = SAVES_DATABASE.name, options: OpenOptions = {}): SaveStore {
  let opened: Promise<IDBDatabase> | null = null;
  const database = (): Promise<IDBDatabase> => {
    opened ??= openDatabase(options.factory ?? indexedDB, name, SAVES_DATABASE.version, upgradeSaves, options.status ?? new StorageStatus());
    return opened;
  };
  const transaction = async (stores: string | string[], mode: IDBTransactionMode): Promise<IDBTransaction> => (await database()).transaction(stores, mode);
  const service: SaveStore = {
    async all() {
      const headers = await service.list();
      const records = await Promise.all(headers.map((header) => service.get(header.id)));
      return records.filter((record): record is SaveRecord => record !== undefined);
    },
    async list() {
      const headers = await request((await transaction(SAVES, 'readonly')).objectStore(SAVES).index(SAVES_BY_CHANGED_AT).getAll() as IDBRequest<Header[]>);
      return headers.reverse().map((header) => ({ ...fullOf(header, []), steps: header.steps }));
    },
    async get(id) {
      const objects = await transaction([SAVES, STEPS_STORE], 'readonly');
      const header = await request(objects.objectStore(SAVES).get(id) as IDBRequest<Header | undefined>);
      if (header === undefined) {
        return undefined;
      }
      const rows = await stepsOf(id, objects.objectStore(STEPS_STORE));
      return fullOf(
        header,
        rows.map((row) => row.entry),
      );
    },
    async put(record) {
      const objects = await transaction([SAVES, STEPS_STORE], 'readwrite');
      const finished = completion(objects);
      finished.catch(() => undefined);
      try {
        await writeSave(objects.objectStore(SAVES), objects.objectStore(STEPS_STORE), record);
      } catch (error) {
        objects.abort();
        await finished.catch(() => undefined);
        throw error;
      }
      await finished;
    },
    async remove(id) {
      const objects = await transaction([SAVES, STEPS_STORE], 'readwrite');
      const finished = completion(objects);
      finished.catch(() => undefined);
      const steps = objects.objectStore(STEPS_STORE);
      objects.objectStore(SAVES).delete(id);
      const keys = await request(steps.index(STEPS_BY_SAVE).getAllKeys(id));
      for (const key of keys) {
        steps.delete(key);
      }
      await finished;
    },
  };
  return service;
}

/** A store that keeps working from memory when storage does not (FE_S27_02) for the saves: a write that fails
 * is kept and reported, `list` and `get` serve it, a read that fails returns what memory holds, and a remove
 * that fails is remembered so the save no longer lists or gets. Memory wins over the database for the same id. */
export function withMemorySaves(store: SaveStore, status: Pick<StorageStatus, 'report'>): SaveStore {
  const kept = new Map<string, SaveRecord>();
  const removed = new Set<string>();
  const read = async <T>(call: () => Promise<T>, fallback: T): Promise<T> => {
    try {
      return await call();
    } catch (error) {
      status.report(error);
      return fallback;
    }
  };
  const service: SaveStore = {
    async all() {
      const headers = await service.list();
      const records = await Promise.all(headers.map((header) => service.get(header.id)));
      return records.filter((record): record is SaveRecord => record !== undefined);
    },
    async list() {
      const headers = await read(() => store.list(), []);
      const merged = new Map(headers.filter((header) => !removed.has(header.id)).map((header) => [header.id, header]));
      for (const [id, record] of kept) {
        merged.set(id, headerOf(structuredClone(record)));
      }
      return [...merged.values()].sort((a, b) => b.last_played.localeCompare(a.last_played));
    },
    async get(id) {
      if (kept.has(id)) {
        return structuredClone(kept.get(id));
      }
      if (removed.has(id)) {
        return undefined;
      }
      return read(() => store.get(id), undefined);
    },
    async put(record) {
      removed.delete(record.id);
      try {
        await store.put(record);
        kept.delete(record.id);
      } catch (error) {
        kept.set(record.id, structuredClone(record));
        status.report(error);
      }
    },
    async remove(id) {
      kept.delete(id);
      try {
        await store.remove(id);
        removed.delete(id);
      } catch (error) {
        removed.add(id);
        status.report(error);
      }
    },
  };
  return service;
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
        .map((record) => headerOf(structuredClone(record))),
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
  private readonly characters = inject(Characters);

  /** Every save, the latest played first, without their logs. */
  readonly list = signal<SaveRecord[]>([]);
  /** The save in play, in full: a reload resumes it. */
  readonly current = signal<SaveRecord | null>(null);
  /** The game the player started or resumed by hand, until the profile changes. */
  readonly chosen = signal<ChosenSave | null>(null);
  private readonly storage = inject(StorageStatus);
  /** Whether the browser agreed to keep this site's storage; null before it is asked. */
  readonly persisted = this.storage.persisted;

  /** Read the saves and resume the latest. */
  async load(): Promise<void> {
    const headers = await this.store.list();
    this.list.set(headers);
    const latest = headers[0];
    this.current.set(latest === undefined ? null : ((await this.store.get(latest.id)) ?? null));
  }

  /** A new save for a session that just started; it is in the store when this returns. */
  async begin(name: string, session: Session, options: BeginOptions = {}): Promise<SaveRecord> {
    const record: SaveRecord = {
      id: crypto.randomUUID(),
      name,
      rules_version: session.rules_version ?? '',
      last_played: new Date().toISOString(),
      last_backup: null,
      session,
      ...(options.link === undefined ? {} : { character: options.link }),
    };
    await this.write(record);
    void this.persist();
    this.chosen.set(options.choose === false ? null : { id: record.id, profile: options.link?.id ?? this.characters.current()?.character_id });
    return record;
  }

  /** Autosave: the session after a step, in the store before the next step runs. */
  async record(id: string, session: Session): Promise<void> {
    if (typeof id !== 'string') {
      throw new Error('record needs the save id as its first argument, then the session');
    }
    const current = this.current();
    if (current === null || current.id !== id) {
      throw new Error(`save ${id} is not the current save`);
    }
    await this.write({ ...current, session, last_played: new Date().toISOString() });
  }

  /** Make a save current and the latest played, without choosing it by hand. */
  async makeCurrent(id: string): Promise<void> {
    const record = await this.store.get(id);
    if (record !== undefined) {
      await this.write({ ...record, last_played: new Date().toISOString() });
    }
  }

  async resume(id: string): Promise<void> {
    const record = await this.store.get(id);
    if (record !== undefined) {
      await this.write({ ...record, last_played: new Date().toISOString() });
      this.chosen.set({ id, profile: this.characters.current()?.character_id });
    }
  }

  /** Set or clear the character a save is linked to. */
  async setLink(id: string, link: SaveLink | undefined): Promise<void> {
    const record = await this.store.get(id);
    if (record === undefined) return;
    const { character: _old, ...rest } = record;
    await this.store.put(link === undefined ? rest : { ...rest, character: link });
    this.list.set(await this.store.list());
    if (this.current()?.id === id) {
      this.current.set((await this.store.get(id)) ?? null);
    }
  }

  async remove(id: string): Promise<void> {
    await this.store.remove(id);
    await this.load();
  }

  /** A save's session in full, the steps joined into its log (FE_S27_03). */
  async session(id: string): Promise<Session> {
    const record = await this.store.get(id);
    if (record === undefined) {
      throw new Error(`no save ${id}`);
    }
    return record.session;
  }

  /** The backup file of a save: the session JSON itself. Marks the save as backed up. */
  async backup(id: string): Promise<{ name: string; text: string }> {
    const record = await this.store.get(id);
    if (record === undefined) {
      throw new Error(`no save ${id}`);
    }
    await this.store.put({ ...record, last_backup: new Date().toISOString() });
    await this.load();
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
    this.current.set((await this.store.get(record.id)) ?? record);
  }
}
