// See characters.md.
import { InjectionToken, Service, inject, signal } from '@angular/core';
import { API, type StoredActor } from './api';
import { checkCharacter, checkModules } from './character-block';
import { AppContext } from './context';
import { type FileKind, type FileModule, type RiftweaveFile, encodeFile, makeFile, missingModules, moduleAlert, parseFile, rulesWarning } from './files';
import { MODULE_VERSIONS } from './settings-screens';
import { StorageStatus, openDatabase, withMemory, type OpenOptions } from './storage';

/** The rules this build ships (angular.json `define`). */
declare const RIFTWEAVE_RULES_VERSION: string;

/** Who made a character's last change (common.json#/definitions/character, changed_by). */
export const AUTHOR = { Gm: 'gm', Player: 'player' } as const;
export type Author = (typeof AUTHOR)[keyof typeof AUTHOR];

/** The side a divergence keeps (the CLI's --keep). */
export const SIDE = { Saved: 'saved', Incoming: 'incoming' } as const;
export type Side = (typeof SIDE)[keyof typeof SIDE];

/** The outcomes of an import (docs/backend/files.md#the-sync-rule), as the CLI reports them. */
export const OUTCOME = { Added: 'added', Replaced: 'replaced', Unchanged: 'unchanged', Kept: 'kept', Refused: 'refused', Diverged: 'diverged' } as const;
export type Outcome = (typeof OUTCOME)[keyof typeof OUTCOME];

/** The file kind a character travels in. */
const CHARACTER: FileKind = 'character';

/** A character file's sync fields (common.json#/definitions/character). */
export interface CharacterSync {
  id: string;
  name: string;
  revision: number;
  changed_by: Author;
  changed_at: string;
  portrait?: Portrait;
}

/** A character's picture (common.json#/definitions/character, BE_S08_19): at most 256 KiB, in base64. */
export interface Portrait {
  media_type: 'image/webp' | 'image/png' | 'image/jpeg';
  data: string;
}

/** One saved character: its sync fields, its stored actor, and the rules and modules it was saved with. */
export interface SavedCharacter {
  character: CharacterSync;
  data: StoredActor;
  rules_version: string;
  modules: FileModule[];
}

/** What an import did. A refused or diverged import changes nothing; a diverged one holds both sides. */
export interface ImportReport {
  outcome: Outcome;
  character: CharacterSync;
  note?: string;
  saved?: SavedCharacter;
  incoming?: SavedCharacter;
  warnings: string[];
}

/** The choices an import takes, as the CLI's flags: --name, --as, --keep, --accept-loss. */
export interface ImportOptions {
  name?: string;
  changedBy?: Author;
  keep?: Side;
  acceptLoss?: boolean;
}

/** What a list shows of a character (characters.md#the-database): the race, background, and sex
 * only when the stored actor has them, so a record without one stays out of that index. */
export interface CharacterSummary {
  id: string;
  name: string;
  name_lower: string;
  sex?: string;
  race?: string;
  background?: string;
  level: number;
  revision: number;
  changed_at: string;
}

/** The orders a list sorts summaries in, each an index of `character_summaries`. */
export const SUMMARY_SORT = { Name: 'name', Level: 'level', ChangedAt: 'changed_at' } as const;
export type SummarySort = (typeof SUMMARY_SORT)[keyof typeof SUMMARY_SORT];

/** A list's filters and sort (characters.md#reads). Levels are inclusive. */
export interface SummaryQuery {
  race?: string;
  levels?: { min: number; max: number };
  name?: string;
  sort?: SummarySort;
  limit?: number;
}

/** The summaries a query read, and how many match it. */
export interface SummaryPage {
  summaries: CharacterSummary[];
  count: number;
}

/** The current character of a single player (common.json#/definitions/profile, BE_S25_04). */
export interface Profile {
  character_id: string;
  selected_at: string;
}

/** How a game's write-back to its character ended (FE_S25_19, sessions.md#playing-as-the-profile). */
export const WRITE_BACK = { Written: 'written', Unchanged: 'unchanged', Changed: 'changed', Gone: 'gone' } as const;
export interface WriteBack {
  outcome: (typeof WRITE_BACK)[keyof typeof WRITE_BACK];
  /** The character as it is stored afterwards; none when it is gone. */
  character?: CharacterSync;
}

/** The one creation draft the drafts store holds (FE_S25_05). */
export const DRAFT_ID = 'creation';
export interface CreationDraft {
  id: string;
  draft: unknown;
  open: string;
}

/** Where characters live. IndexedDB in the browser; a map in the unit specs. */
export interface CharacterStore {
  all(): Promise<SavedCharacter[]>;
  /** One full character, read only when it is opened. */
  get(id: string): Promise<SavedCharacter | undefined>;
  put(saved: SavedCharacter): Promise<void>;
  /** Put `data` on the character if its revision is still `revision`, comparing and writing in one transaction. */
  writeBack(id: string, revision: number, data: StoredActor, changedAt: string): Promise<WriteBack>;
  remove(id: string): Promise<void>;
  summaries(query: SummaryQuery): Promise<SummaryPage>;
  profile(): Promise<Profile | undefined>;
  /** Write the current character under the profile's one key (FE_S25_15). */
  select(profile: Profile): Promise<void>;
  /** Delete the current character (FE_S25_15). */
  unselect(): Promise<void>;
  draft(): Promise<CreationDraft | undefined>;
  /** Keep the creation draft, or drop it with undefined. */
  saveDraft(draft: CreationDraft | undefined): Promise<void>;
}

/** The parts of a stored actor a summary reads; race and background are not in it yet (characters.md). */
interface ActorIdentity {
  level: number;
  sex?: string;
  race?: string;
  background?: string;
}

/** A saved character's summary. */
export function summaryOf(saved: SavedCharacter): CharacterSummary {
  const actor = saved.data as unknown as ActorIdentity;
  const { id, name, revision, changed_at } = saved.character;
  const summary: CharacterSummary = { id, name, name_lower: name.toLowerCase(), level: actor.level, revision, changed_at };
  if (actor.sex !== undefined) summary.sex = actor.sex;
  if (actor.race !== undefined) summary.race = actor.race;
  if (actor.background !== undefined) summary.background = actor.background;
  return summary;
}

/** What each sort compares, then the id, as an index orders equal keys by the primary key. */
const SORT_KEY: Readonly<Record<SummarySort, (summary: CharacterSummary) => string | number>> = {
  [SUMMARY_SORT.Name]: (summary) => summary.name_lower,
  [SUMMARY_SORT.Level]: (summary) => summary.level,
  [SUMMARY_SORT.ChangedAt]: (summary) => summary.changed_at,
};

function bySort(sort: SummarySort): (left: CharacterSummary, right: CharacterSummary) => number {
  const key = SORT_KEY[sort];
  return (left, right) => {
    const [a, b] = [key(left), key(right)];
    return a < b ? -1 : a > b ? 1 : left.id < right.id ? -1 : left.id > right.id ? 1 : 0;
  };
}

/** Whether a query filters, so its index is picked by the filter, not the sort. */
function filters(query: SummaryQuery): boolean {
  return query.race !== undefined || query.levels !== undefined || query.name !== undefined;
}

/** A query answered over summaries in memory: the memory store's, and the fallback when the
 * database cannot be read. */
export function querySummaries(summaries: CharacterSummary[], query: SummaryQuery): SummaryPage {
  const prefix = query.name?.toLowerCase();
  const matching = summaries
    .filter((summary) => query.race === undefined || summary.race === query.race)
    .filter((summary) => query.levels === undefined || (summary.level >= query.levels.min && summary.level <= query.levels.max))
    .filter((summary) => prefix === undefined || summary.name_lower.startsWith(prefix))
    .sort(bySort(query.sort ?? SUMMARY_SORT.Name));
  return { summaries: query.limit === undefined ? matching : matching.slice(0, query.limit), count: matching.length };
}

/** The name a character's file is saved and exported as: the CLI's FileName. */
export function characterFileName(character: CharacterSync): string {
  const slug = character.name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
  return `${slug || 'character'}-${character.id.slice(0, 8)}.riftweave.json`;
}

/** The states of an import with sync fields, as small integers read by one `switch`: the order of
 * the revisions (older, same, newer) is `Math.sign(incoming - saved) + 1`, and a same revision
 * splits on the content. With three cases V8 compiles compare-jumps; a jump table needs 5 or more
 * number-literal cases (docs/theory/dispatch.md#typescript-in-v8). */
const SYNC = { Older: 0, SameRevision: 1, Newer: 2, New: 3, Unchanged: 4, Diverged: 5 } as const;
type SyncState = (typeof SYNC)[keyof typeof SYNC];

/** Whether two sides hold the same character: the same name and actor. Who and when are not content. */
function sameContent(left: SavedCharacter, right: SavedCharacter): boolean {
  return left.character.name === right.character.name && left.character.portrait?.data === right.character.portrait?.data && encodeFile(makeFile(CHARACTER, left.data, '')) === encodeFile(makeFile(CHARACTER, right.data, ''));
}

/** An actor with its object keys sorted and undefined fields left out, so values compare regardless of either. */
function actorKey(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(actorKey);
  if (value === null || typeof value !== 'object') return value;
  const entries = Object.entries(value as Record<string, unknown>)
    .filter(([, field]) => field !== undefined)
    .sort(([left], [right]) => (left < right ? -1 : left > right ? 1 : 0))
    .map(([key, field]) => [key, actorKey(field)]);
  return Object.fromEntries(entries);
}

/** Whether two stored actors hold the same values, whatever their key order or undefined fields. */
function sameActor(left: unknown, right: unknown): boolean {
  return JSON.stringify(actorKey(left)) === JSON.stringify(actorKey(right));
}

function request<T>(call: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    call.onsuccess = () => resolve(call.result);
    call.onerror = () => reject(call.error);
  });
}

/** The characters' database and the version this build opens it at. */
export const CHARACTERS_DATABASE = { name: 'riftweave-characters', version: 2 } as const;
const CHARACTERS = 'characters';
const SUMMARIES = 'character_summaries';
const PROFILE = 'profile';
const DRAFTS = 'drafts';
/** The one key the profile store holds its record under. */
export const PROFILE_KEY = 'current';

/** The indexes of `character_summaries`, by name, each with its key path. */
const INDEX = { NameLower: 'name_lower', Race: 'race', Level: 'level', ChangedAt: 'changed_at', RaceLevel: 'race_level' } as const;
const INDEX_PATH: Readonly<Record<string, string | string[]>> = {
  [INDEX.NameLower]: 'name_lower',
  [INDEX.Race]: 'race',
  [INDEX.Level]: 'level',
  [INDEX.ChangedAt]: 'changed_at',
  [INDEX.RaceLevel]: ['race', 'level'],
};
/** The index each sort reads when the query has no filter. */
const SORT_INDEX: Readonly<Record<SummarySort, string>> = {
  [SUMMARY_SORT.Name]: INDEX.NameLower,
  [SUMMARY_SORT.Level]: INDEX.Level,
  [SUMMARY_SORT.ChangedAt]: INDEX.ChangedAt,
};

/** Take the characters' database from the version it had to the newest, one case per step. */
export function upgradeCharacters(database: IDBDatabase, oldVersion: number, transaction: IDBTransaction): void {
  for (let version = oldVersion; version < CHARACTERS_DATABASE.version; version++) {
    switch (version) {
      case 0:
        database.createObjectStore(CHARACTERS, { keyPath: 'character.id' });
        break;
      case 1: {
        const summaries = database.createObjectStore(SUMMARIES, { keyPath: 'id' });
        for (const [name, path] of Object.entries(INDEX_PATH)) summaries.createIndex(name, path);
        database.createObjectStore(PROFILE);
        database.createObjectStore(DRAFTS, { keyPath: 'id' });
        // Every saved character gets its summary in the upgrade's own transaction.
        const cursor = transaction.objectStore(CHARACTERS).openCursor();
        cursor.onsuccess = () => {
          if (cursor.result === null) return;
          summaries.put(summaryOf(cursor.result.value as SavedCharacter));
          cursor.result.continue();
        };
        break;
      }
    }
  }
}

/** The index a query reads and its key range (characters.md#reads). */
function indexFor(query: SummaryQuery): { index: string; range: IDBKeyRange | undefined } {
  const { race, levels, name } = query;
  if (race !== undefined && levels !== undefined) return { index: INDEX.RaceLevel, range: IDBKeyRange.bound([race, levels.min], [race, levels.max]) };
  if (race !== undefined) return { index: INDEX.Race, range: IDBKeyRange.only(race) };
  if (levels !== undefined) return { index: INDEX.Level, range: IDBKeyRange.bound(levels.min, levels.max) };
  if (name !== undefined) {
    const prefix = name.toLowerCase();
    return { index: INDEX.NameLower, range: IDBKeyRange.bound(prefix, prefix + '\uffff') };
  }
  return { index: SORT_INDEX[query.sort ?? SUMMARY_SORT.Name], range: undefined };
}

/** The characters in IndexedDB, database `riftweave-characters`, store `characters`, keyed by id.
 * A database of its own, so the saves' database (`riftweave`) needs no upgrade. */
export function indexedDbCharacterStore(name: string = CHARACTERS_DATABASE.name, options: OpenOptions = {}): CharacterStore {
  let opened: Promise<IDBDatabase> | null = null;
  const database = (): Promise<IDBDatabase> => {
    opened ??= openDatabase(options.factory ?? indexedDB, name, CHARACTERS_DATABASE.version, upgradeCharacters, options.status ?? new StorageStatus());
    return opened;
  };
  const store = async (name: string): Promise<IDBObjectStore> => (await database()).transaction(name, 'readonly').objectStore(name);
  /** One transaction over the stores a write changes: a request that throws aborts it, so none changes. */
  const write = async (stores: string[], change: (transaction: IDBTransaction) => void): Promise<void> => {
    const transaction = (await database()).transaction(stores, 'readwrite');
    const done = new Promise<void>((resolve, reject) => {
      transaction.oncomplete = () => resolve();
      transaction.onerror = () => reject(transaction.error);
      transaction.onabort = () => reject(transaction.error ?? new DOMException('the write was aborted', 'AbortError'));
    });
    try {
      change(transaction);
    } catch (error) {
      transaction.abort();
      await done.catch(() => undefined);
      throw error;
    }
    await done;
  };
  return {
    all: async () => request((await store(CHARACTERS)).getAll() as IDBRequest<SavedCharacter[]>),
    get: async (id) => request((await store(CHARACTERS)).get(id) as IDBRequest<SavedCharacter | undefined>),
    put: (saved) =>
      write([CHARACTERS, SUMMARIES], (transaction) => {
        transaction.objectStore(CHARACTERS).put(saved);
        transaction.objectStore(SUMMARIES).put(summaryOf(saved));
      }),
    writeBack: async (id, revision, data, changedAt) => {
      const transaction = (await database()).transaction([CHARACTERS, SUMMARIES], 'readwrite');
      return new Promise<WriteBack>((resolve, reject) => {
        let result: WriteBack = { outcome: WRITE_BACK.Gone };
        transaction.oncomplete = () => resolve(result);
        transaction.onerror = () => reject(transaction.error);
        transaction.onabort = () => reject(transaction.error ?? new DOMException('the write was aborted', 'AbortError'));
        const characters = transaction.objectStore(CHARACTERS);
        const summaries = transaction.objectStore(SUMMARIES);
        const read = characters.get(id) as IDBRequest<SavedCharacter | undefined>;
        read.onsuccess = () => {
          const saved = read.result;
          if (saved === undefined) return;
          if (saved.character.revision !== revision) {
            result = { outcome: WRITE_BACK.Changed, character: saved.character };
            return;
          }
          if (sameActor(saved.data, data)) {
            result = { outcome: WRITE_BACK.Unchanged, character: saved.character };
            return;
          }
          const character: CharacterSync = {
            ...saved.character,
            revision: saved.character.revision + 1,
            changed_by: AUTHOR.Player,
            changed_at: changedAt,
          };
          const updated: SavedCharacter = { ...saved, character, data };
          characters.put(updated);
          summaries.put(summaryOf(updated));
          result = { outcome: WRITE_BACK.Written, character };
        };
      });
    },
    remove: (id) =>
      write([CHARACTERS, SUMMARIES, PROFILE], (transaction) => {
        transaction.objectStore(CHARACTERS).delete(id);
        transaction.objectStore(SUMMARIES).delete(id);
        const profile = transaction.objectStore(PROFILE);
        const current = profile.get(PROFILE_KEY) as IDBRequest<Profile | undefined>;
        current.onsuccess = () => {
          if (current.result?.character_id === id) profile.delete(PROFILE_KEY);
        };
      }),
    summaries: async (query) => {
      const { index, range } = indexFor(query);
      const source = (await store(SUMMARIES)).index(index);
      const [found, count] = await Promise.all([
        request(source.getAll(range, query.limit) as IDBRequest<CharacterSummary[]>),
        request(source.count(range)),
      ]);
      return { summaries: filters(query) ? found.sort(bySort(query.sort ?? SUMMARY_SORT.Name)) : found, count };
    },
    profile: async () => request((await store(PROFILE)).get(PROFILE_KEY) as IDBRequest<Profile | undefined>),
    select: (profile) => write([PROFILE], (transaction) => void transaction.objectStore(PROFILE).put(profile, PROFILE_KEY)),
    unselect: () => write([PROFILE], (transaction) => void transaction.objectStore(PROFILE).delete(PROFILE_KEY)),
    draft: async () => request((await store(DRAFTS)).get(DRAFT_ID) as IDBRequest<CreationDraft | undefined>),
    saveDraft: (draft) =>
      write([DRAFTS], (transaction) => {
        if (draft === undefined) transaction.objectStore(DRAFTS).delete(DRAFT_ID);
        else transaction.objectStore(DRAFTS).put(draft);
      }),
  };
}

/** Characters in memory, for the unit specs. */
export function memoryCharacterStore(): CharacterStore {
  const records = new Map<string, SavedCharacter>();
  let kept: CreationDraft | undefined;
  let current: Profile | undefined;
  return {
    all: async () => [...records.values()].map((saved) => structuredClone(saved)),
    get: async (id) => (records.has(id) ? structuredClone(records.get(id)) : undefined),
    put: async (saved) => void records.set(saved.character.id, structuredClone(saved)),
    writeBack: async (id, revision, data, changedAt) => {
      const saved = records.get(id);
      if (saved === undefined) return { outcome: WRITE_BACK.Gone };
      if (saved.character.revision !== revision) return { outcome: WRITE_BACK.Changed, character: structuredClone(saved.character) };
      if (sameActor(saved.data, data)) return { outcome: WRITE_BACK.Unchanged, character: structuredClone(saved.character) };
      const character: CharacterSync = {
        ...saved.character,
        revision: saved.character.revision + 1,
        changed_by: AUTHOR.Player,
        changed_at: changedAt,
      };
      const updated: SavedCharacter = { ...saved, character, data: structuredClone(data) };
      records.set(id, structuredClone(updated));
      return { outcome: WRITE_BACK.Written, character: structuredClone(character) };
    },
    remove: async (id) => {
      records.delete(id);
      if (current?.character_id === id) current = undefined;
    },
    summaries: async (query) => querySummaries([...records.values()].map(summaryOf), query),
    profile: async () => structuredClone(current),
    select: async (profile) => void (current = structuredClone(profile)),
    unselect: async () => void (current = undefined),
    draft: async () => structuredClone(kept),
    saveDraft: async (draft) => void (kept = structuredClone(draft)),
  };
}

export const CHARACTER_STORE = new InjectionToken<CharacterStore>('riftweave characters', {
  providedIn: 'root',
  factory: (): CharacterStore => {
    const status = inject(StorageStatus);
    const indexed = indexedDbCharacterStore(CHARACTERS_DATABASE.name, { status });
    const memory = withMemory(indexed, (saved: SavedCharacter) => saved.character.id, status);
    return {
      ...indexed,
      ...memory,
      // A list the database cannot answer is answered from what memory holds.
      summaries: async (query) => {
        try {
          return await indexed.summaries(query);
        } catch (error) {
          status.report(error);
          return querySummaries((await memory.all()).map(summaryOf), query);
        }
      },
    };
  },
});

@Service()
export class Characters {
  private readonly store = inject(CHARACTER_STORE);
  private readonly api = inject(API);
  private readonly context = inject(AppContext, { optional: true });
  private readonly storage = inject(StorageStatus);

  /** Every saved character, by name. */
  readonly list = signal<SavedCharacter[]>([]);
  /** The current character, or undefined when none is selected (FE_S25_15). */
  readonly current = signal<Profile | undefined>(undefined);

  async load(): Promise<void> {
    this.list.set((await this.store.all()).sort((a, b) => a.character.name.localeCompare(b.character.name) || a.character.id.localeCompare(b.character.id)));
    this.current.set(await this.store.profile());
  }

  /** Make a saved character the current one; an id that is not saved throws and writes nothing. */
  async select(id: string): Promise<void> {
    await this.load();
    this.find(id);
    const profile: Profile = { character_id: id, selected_at: this.now() };
    await this.store.select(profile);
    this.current.set(profile);
  }

  /** No character is current afterwards. */
  async unselect(): Promise<void> {
    await this.store.unselect();
    this.current.set(undefined);
  }

  private enabled(): string[] {
    return this.context?.modules() ?? [];
  }

  private now(): string {
    return new Date().toISOString().replace(/\.\d{3}Z$/, 'Z');
  }

  private find(id: string): SavedCharacter {
    const saved = this.list().find((entry) => entry.character.id === id);
    if (saved === undefined) throw new Error(`${id}: no saved character`);
    return saved;
  }

  /** The saved character as a file, stamped with the rules and modules it was saved with. Exporting
   * changes nothing, so the revision stays. */
  async export(id: string): Promise<{ name: string; text: string }> {
    await this.load();
    const saved = this.find(id);
    const file: RiftweaveFile & { character: CharacterSync } = { ...makeFile(CHARACTER, saved.data, saved.rules_version, saved.modules), character: saved.character };
    return { name: characterFileName(saved.character), text: encodeFile(file) };
  }

  /** Apply a character file by the sync rule (docs/backend/files.md#the-sync-rule). The character
   * block, when the file has one, and the module entries are checked first (character-block.md). */
  async import(text: string, options: ImportOptions = {}): Promise<ImportReport> {
    const parsed = parseFile(text);
    if ('error' in parsed) throw new Error(parsed.error);
    if ('settings' in parsed) throw new Error('a settings file is not a character');
    const file = parsed.file as RiftweaveFile & { character?: CharacterSync };
    if (file.riftweave !== CHARACTER) throw new Error(`a ${file.riftweave} file is not a character`);
    if (file.character !== undefined) {
      const characterProblem = checkCharacter(file.character);
      if (characterProblem !== null) throw new Error(characterProblem);
    }
    const moduleProblem = checkModules(file.modules);
    if (moduleProblem !== null) throw new Error(moduleProblem);
    await this.api.checkActor(file.data as StoredActor);
    const missing = missingModules(file, this.enabled());
    if (missing.length > 0 && !options.acceptLoss) throw new Error(moduleAlert(missing));
    const warnings: string[] = [];
    const rules = rulesWarning(file, RIFTWEAVE_RULES_VERSION);
    if (rules) warnings.push(rules);
    if (missing.length > 0) warnings.push(`imported without its modules: ${moduleAlert(missing)}`);
    await this.load();

    if (file.character === undefined) {
      const character: CharacterSync = {
        id: crypto.randomUUID(),
        name: options.name?.trim() || 'Unnamed character',
        revision: 1,
        changed_by: options.changedBy ?? AUTHOR.Player,
        changed_at: this.now(),
      };
      await this.put({ character, data: file.data as StoredActor, rules_version: file.rules_version, modules: file.modules });
      return { outcome: OUTCOME.Added, character, warnings };
    }
    const incoming: SavedCharacter = { character: file.character, data: file.data as StoredActor, rules_version: file.rules_version, modules: file.modules };
    const found = this.list().find((entry) => entry.character.id === incoming.character.id);
    if (found === undefined) {
      return this.keepIncoming(incoming, OUTCOME.Added, warnings);
    }
    const saved: SavedCharacter = found;
    let state = (Math.sign(incoming.character.revision - saved.character.revision) + 1) as SyncState;
    if (state === SYNC.SameRevision) state = sameContent(saved, incoming) ? SYNC.Unchanged : SYNC.Diverged;
    switch (state) {
      case SYNC.Newer:
        return this.keepIncoming(incoming, OUTCOME.Replaced, warnings);
      case SYNC.Older:
        return { outcome: OUTCOME.Refused, character: saved.character, warnings,
          note: `revision ${incoming.character.revision} is older than the saved revision ${saved.character.revision}; nothing changed` };
      case SYNC.Unchanged:
        return { outcome: OUTCOME.Unchanged, character: saved.character, warnings };
      default:
        // A divergence: the person keeps one side, or is asked. Never merged.
        switch (options.keep) {
          case SIDE.Incoming:
            return this.keepIncoming(incoming, OUTCOME.Replaced, warnings);
          case SIDE.Saved:
            return { outcome: OUTCOME.Kept, character: saved.character, warnings };
          default:
            return { outcome: OUTCOME.Diverged, character: saved.character, warnings, saved, incoming,
              note: `both sides changed revision ${saved.character.revision}; keep the saved or the incoming one` };
        }
    }
  }

  /** A character just made, saved at revision 1. */
  async create(name: string, data: StoredActor, changedBy: Author = AUTHOR.Player): Promise<CharacterSync> {
    const character: CharacterSync = { id: crypto.randomUUID(), name, revision: 1, changed_by: changedBy, changed_at: this.now() };
    await this.put({ character, data, rules_version: RIFTWEAVE_RULES_VERSION, modules: this.modules() });
    return character;
  }

  /** A copy under a new id, as a new character at revision 1. */
  async duplicate(id: string, changedBy: Author = AUTHOR.Player): Promise<CharacterSync> {
    await this.load();
    const saved = this.find(id);
    const character: CharacterSync = { id: crypto.randomUUID(), name: `${saved.character.name} (copy)`, revision: 1, changed_by: changedBy, changed_at: this.now() };
    await this.put({ ...saved, character });
    return character;
  }

  /** Set or replace a character's portrait (FE_S08_20): a change, so the revision goes up. */
  async setPortrait(id: string, portrait: Portrait, changedBy: Author = AUTHOR.Player): Promise<CharacterSync> {
    await this.load();
    const saved = this.find(id);
    const character: CharacterSync = { ...saved.character, portrait, revision: saved.character.revision + 1, changed_by: changedBy, changed_at: this.now() };
    await this.put({ ...saved, character });
    return character;
  }

  /** Write a game's actor back to its character (FE_S25_19). */
  async writeBack(id: string, revision: number, data: StoredActor): Promise<WriteBack> {
    const result = await this.store.writeBack(id, revision, data, this.now());
    await this.load();
    return result;
  }

  async remove(id: string): Promise<void> {
    await this.store.remove(id);
    await this.load();
  }

  /** The modules enabled here, with their versions, for a file this app writes. */
  modules(): FileModule[] {
    return MODULE_VERSIONS.filter((module) => this.enabled().includes(module.id));
  }

  /** Save the incoming side and report the outcome. */
  private async keepIncoming(incoming: SavedCharacter, outcome: Outcome, warnings: string[]): Promise<ImportReport> {
    await this.put(incoming);
    return { outcome, character: incoming.character, warnings };
  }

  private async put(saved: SavedCharacter): Promise<void> {
    void this.storage.persist(); // once, from the first character saved (docs/theory/indexeddb.md, rule 10)
    await this.store.put(saved);
    await this.load();
  }
}
