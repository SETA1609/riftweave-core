// See compendium.md.
import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { API, type CatalogInput, type KnowledgeMark } from '../api';
import { BESTIARY, MONSTERS, SHOWS, TABLE_VIEWER } from '../bestiary/bestiary';
import { AppContext } from '../context';
import { I18n } from '../i18n';
import { Saves } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { inTurns } from '../turns';
import { Card } from '../ui/card';
import { DataTable, cellText, type Column, type Row } from '../ui/data-table';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const CATALOG_OPERATION = { Collections: 'collections', List: 'list' } as const;
export const COMPENDIUM_PATH = '/play/compendium';
const CORE = 'core';

/** The catalog collection a ref's category is a row of; a category with no collection is not linked. */
const COLLECTION_OF: Readonly<Record<string, string>> = {
  weapon: 'weapons',
  armor: 'armor',
  accessory: 'accessories',
  consumable: 'consumables',
  gear: 'gear',
  material: 'materials',
  gem: 'gems',
  monster: 'monsters',
  spell: 'spells',
  feature: 'features',
  race: 'races',
  background: 'backgrounds',
  skill: 'skills',
  condition: 'conditions',
  effect: 'effects',
};
/** A namespaced ref: core:<category>/<key> or module:<id>/<category>/<key>. */
const REF = /^(?:core:([a-z0-9_]+)\/([a-z0-9_]+)|module:[a-z0-9_-]+\/([a-z0-9_]+)\/[a-z0-9_]+)$/;
/** The fields an entry shows in its heading, not in its list. */
const HEADING_FIELDS = ['key', 'label', 'description'];
/** What a seen monster shows: what seeing it tells (docs/backend/bestiary.md). */
const SEEN_FIELDS = ['label', 'description', 'size'] as const;

export type Collection = { name: string; label: string; count: number; columns: Column[] };
type Listed = { ref: string; source: string; row: Row };
export type Link = { collection: string; entry: string };
/** A piece of an entry's value: words, or a ref with the row it links to. */
export type Piece = { text: string; ref?: string; link?: Link | null };
type Viewed = { monster: string; label: string; description: string; size: string; shows?: string };

/** Every ref in a row, in the order they appear. */
export function refsIn(value: unknown): string[] {
  if (typeof value === 'string') return REF.test(value) ? [value] : [];
  if (Array.isArray(value)) return value.flatMap(refsIn);
  if (value !== null && typeof value === 'object') return Object.values(value).flatMap(refsIn);
  return [];
}

/** Where a ref's row opens in the compendium: a core row by its key, a module's by its whole ref. */
export function linkOf(ref: string): Link | null {
  const match = REF.exec(ref);
  if (!match) return null;
  const collection = COLLECTION_OF[match[1] ?? match[3]];
  if (!collection) return null;
  return { collection, entry: match[2] ?? ref };
}

/** The entry param of a listed row. */
export function entryOf(ref: string): string {
  return ref.startsWith(`${CORE}:`) ? ref.slice(ref.lastIndexOf('/') + 1) : ref;
}

/** A value as words and links, for an entry. */
export function pieces(value: unknown): Piece[] {
  if (typeof value === 'string' && REF.test(value)) return [{ text: cellText(value), ref: value, link: linkOf(value) }];
  if (Array.isArray(value)) return value.flatMap((item, index) => [...(index > 0 ? [{ text: ', ' }] : []), ...pieces(item)]);
  if (value !== null && typeof value === 'object') {
    return Object.entries(value).flatMap(([key, inner], index) => [...(index > 0 ? [{ text: '; ' }] : []), { text: `${key} ` }, ...pieces(inner)]);
  }
  return [{ text: cellText(value) }];
}

@Component({
  imports: [Alert, Card, DataTable, RouterLink, TranslatePipe],
  selector: 'rw-compendium',
  styleUrl: './compendium.css',
  templateUrl: './compendium.html',
})
export class Compendium {
  private readonly api = inject(API);
  private readonly router = inject(Router);
  private readonly context = inject(AppContext);
  private readonly saves = inject(Saves);
  /** The collection and the row open, from the URL's query (`?collection=features&entry=low_sweep`). */
  readonly collection = input('');
  readonly entry = input('');

  readonly collections = signal<Collection[]>([]);
  private readonly listed = signal<ReadonlyMap<string, Listed[]>>(new Map());
  /** The players' view of the monsters, when the bestiary setting hides what was not revealed. */
  private readonly viewed = signal<Viewed[] | null>(null);
  readonly error = signal('');
  private readonly loads = new Map<string, Promise<void>>();
  private readonly started: Promise<void>;
  readonly path = COMPENDIUM_PATH;

  readonly selected = computed(() => this.collection() || this.collections()[0]?.name || '');
  readonly columns = computed(() => this.collections().find((one) => one.name === this.selected())?.columns ?? []);
  /** The rows as this viewer may see them, each with its ref. */
  readonly visible = computed<Listed[]>(() => {
    const rows = this.listed().get(this.selected()) ?? [];
    const viewed = this.viewed();
    if (this.selected() !== MONSTERS || viewed === null) return rows;
    const byRef = new Map(rows.map((one) => [one.ref, one]));
    return viewed.flatMap((entry) => {
      const listed = byRef.get(entry.monster);
      if (!listed) return [];
      if (entry.shows === SHOWS.Full) return [listed];
      const seen: Record<string, unknown> = {};
      for (const field of SEEN_FIELDS) seen[field] = entry[field];
      return [{ ...listed, row: seen }];
    });
  });
  readonly visibleRows = computed(() => this.visible().map((one) => one.row));
  readonly opened = computed<Listed | null>(() => {
    const entry = this.entry();
    if (!entry) return null;
    return this.visible().find((one) => one.ref === entry || (one.ref.startsWith(`${CORE}:`) && entryOf(one.ref) === entry)) ?? null;
  });
  readonly details = computed(() =>
    Object.entries(this.opened()?.row ?? {})
      .filter(([field]) => !HEADING_FIELDS.includes(field))
      .map(([field, value]) => ({ field, pieces: pieces(value) })),
  );

  constructor() {
    inject(I18n).register('compendium', { en, de, es });
    this.started = this.load();
    effect(() => {
      const name = this.selected();
      if (name) void this.show(name);
    });
  }

  /** Resolves once the collections and the shown collection's rows are in. */
  async ready(): Promise<void> {
    await this.started;
    await this.show(this.selected());
  }

  private async call<T>(run: () => Promise<T>): Promise<T | null> {
    try {
      return await run();
    } catch (failure) {
      this.error.set(String(failure));
      return null;
    }
  }

  private async load(): Promise<void> {
    const listed = await this.call(() => this.api.catalog({ operation: CATALOG_OPERATION.Collections } as CatalogInput));
    this.collections.set((listed?.collections ?? []) as Collection[]);
  }

  /** List a collection once; monsters are then viewed as the bestiary setting says. */
  show(name: string): Promise<void> {
    if (!name) return Promise.resolve();
    let load = this.loads.get(name);
    if (!load) {
      load = this.list(name);
      this.loads.set(name, load);
    }
    return load;
  }

  private async list(name: string): Promise<void> {
    const listed = await this.call(() => this.api.catalog({ operation: CATALOG_OPERATION.List, collection: name } as CatalogInput));
    const rows = ((listed?.rows ?? []) as Listed[]).map((one) => ({ ...one, row: inTurns(one.row) as Row }));
    this.listed.update((all) => new Map(all).set(name, rows));
    if (name === MONSTERS && this.context.playersSeeOnlyKnown()) await this.view(rows);
  }

  private async view(rows: Listed[]): Promise<void> {
    const knowledge: KnowledgeMark[] = this.saves.current()?.session?.bestiary?.knowledge ?? [];
    const viewed = await this.call(() =>
      this.api.bestiary({ operation: BESTIARY.View, knowledge, monsters: rows.map((one) => one.ref), players_see_only_known: true, player: TABLE_VIEWER }),
    );
    // With the setting on, the view leaves out what the table was not shown.
    this.viewed.set((viewed?.entries ?? []) as Viewed[]);
  }

  /** Open a row of the table, as a link that can be shared. */
  openRow(row: Row): void {
    const listed = this.visible().find((one) => one.row === row);
    if (!listed) return;
    void this.router.navigate([COMPENDIUM_PATH], { queryParams: { collection: this.selected(), entry: entryOf(listed.ref) } });
  }
}
