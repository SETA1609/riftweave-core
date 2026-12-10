// See items.md.
import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { API, type CatalogInput } from '../api';
import { CATALOG_OPERATION, COMPENDIUM_PATH, type Collection, pieces } from '../compendium/compendium';
import { AppContext } from '../context';
import { I18n } from '../i18n';
import { WUXING_MODULE, loadWuxingWords } from '../modules/wuxing/load-words';
import { TranslatePipe } from '../translate-pipe';
import { inTurns } from '../turns';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { DataTable, type Column, type Row, valueAt } from '../ui/data-table';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const ITEMS_PATH = '/play/items';
/** The catalog collections that hold items, in the order the page lists them. */
export const ITEM_COLLECTIONS = ['weapons', 'armor', 'accessories', 'consumables', 'gear', 'materials', 'gems', 'crafted_items'] as const;
export type ItemCollection = (typeof ITEM_COLLECTIONS)[number];

/** The table's fields, each with the locale key of its heading (area `items`). */
export const ITEM_FIELD = {
  Label: 'label',
  Kind: 'kind',
  Slot: 'slot',
  Material: 'material',
  Phase: 'phase',
  Tier: 'tier',
  Price: 'price_copper',
} as const;

/** A row as `catalog list` answers it. */
export type Listed = { ref: string; source: string; row: Row };

/**
 * One row of the item table: the fields every kind shares, flat, so the table filters them; and the
 * listed row it came from. A field the item does not have is left out (not empty).
 */
export type ItemRow = Row & {
  readonly ref: string;
  readonly kind: string;
  readonly label: string;
  readonly slot?: string;
  readonly material?: string;
  readonly phase?: string;
  readonly tier?: number;
  readonly price_copper?: number;
  readonly listed: Listed;
};

/** Where each shared field may be found, the first path that holds a value winning. */
const SLOT_PATHS = ['armor.slot', 'accessory.accessory_type'] as const;
const MATERIAL_PATHS = ['material_key', 'material'] as const;
const PHASE_PATH = 'phase';
/** The phase column's heading: the wuxing module's own word, loaded only while the module is on (FE_S22_13). */
const PHASE_WORD = 'wuxing.phase';
const LABEL_PATH = 'label';
const TIER_PATH = 'tier';
const PRICE_PATH = 'price_copper';

/** The locale key of each table heading, in the order the table shows them. */
const COLUMN_KEY: readonly (readonly [string, string])[] = [
  [ITEM_FIELD.Label, 'items.column_label'],
  [ITEM_FIELD.Kind, 'items.column_kind'],
  [ITEM_FIELD.Slot, 'items.column_slot'],
  [ITEM_FIELD.Material, 'items.column_material'],
  [ITEM_FIELD.Phase, PHASE_WORD],
  [ITEM_FIELD.Tier, 'items.column_tier'],
  [ITEM_FIELD.Price, 'items.column_price'],
];
/** The fields an entry shows in its heading, not in its list. */
const HEADING_FIELDS = ['key', 'label', 'description'];
const DESCRIPTION_FIELD = 'description';

/** The first text a row holds at one of the paths, if any. */
function firstText(row: Row, paths: readonly string[]): string | undefined {
  for (const path of paths) {
    const value = valueAt(row, path);
    if (typeof value === 'string') return value;
  }
  return undefined;
}

/**
 * The item row of a listed row. `kind` is the collection's label as `catalog collections` names it.
 * slot: armor.slot, else accessory.accessory_type; material: material_key, else material; phase,
 * tier, and price_copper as the row holds them.
 */
export function itemRow(kind: string, listed: Listed): ItemRow {
  const row = listed.row;
  const shared: Record<string, string | number> = {};
  const slot = firstText(row, SLOT_PATHS);
  const material = firstText(row, MATERIAL_PATHS);
  const phase = firstText(row, [PHASE_PATH]);
  const tier = valueAt(row, TIER_PATH);
  const price = valueAt(row, PRICE_PATH);
  if (slot !== undefined) shared[ITEM_FIELD.Slot] = slot;
  if (material !== undefined) shared[ITEM_FIELD.Material] = material;
  if (phase !== undefined) shared[ITEM_FIELD.Phase] = phase;
  if (typeof tier === 'number') shared[ITEM_FIELD.Tier] = tier;
  if (typeof price === 'number') shared[ITEM_FIELD.Price] = price;
  // The table's search reads a row's description beside its columns.
  const description = valueAt(row, DESCRIPTION_FIELD);
  if (typeof description === 'string') shared[DESCRIPTION_FIELD] = description;
  return { ...shared, ref: listed.ref, kind, label: String(valueAt(row, LABEL_PATH) ?? ''), listed } as ItemRow;
}

/** The table's columns, headed by the translated labels: label, kind, slot, material, phase (only with the wuxing module on), tier, price. */
export function itemColumns(translate: (key: string) => string, withPhase: boolean): Column[] {
  return COLUMN_KEY.filter(([field]) => withPhase || field !== ITEM_FIELD.Phase).map(([field, key]) => ({ field, label: translate(key) }));
}

@Component({
  imports: [Alert, Card, DataTable, RouterLink, TranslatePipe],
  selector: 'rw-items',
  styleUrl: './items.css',
  templateUrl: './items.html',
})
export class Items {
  private readonly api = inject(API);
  private readonly router = inject(Router);
  private readonly i18n = inject(I18n);
  /** The item open, from the URL's query: its whole ref (`?entry=core:weapon/dagger`). */
  readonly entry = input('');
  readonly rows = signal<ItemRow[]>([]);
  readonly error = signal('');
  private readonly started: Promise<void>;

  readonly path = COMPENDIUM_PATH;
  readonly caption = 'items.caption';
  private readonly context = inject(AppContext);
  /** Whether the wuxing module is on: the phase column and an item's phase show only then (FE_S22_13). */
  readonly withPhase = computed(() => this.context.modules().includes(WUXING_MODULE));
  readonly columns = computed(() => itemColumns((key) => this.i18n.translate(key), this.withPhase()));
  readonly opened = computed<ItemRow | null>(() => {
    const entry = this.entry();
    if (!entry) return null;
    return this.rows().find((one) => one.ref === entry) ?? null;
  });
  readonly details = computed(() =>
    Object.entries(this.opened()?.listed.row ?? {})
      .filter(([field]) => !HEADING_FIELDS.includes(field) && (this.withPhase() || field !== PHASE_PATH))
      .map(([field, value]) => ({ field, pieces: pieces(value) })),
  );
  readonly description = computed(() => {
    const value = this.opened()?.listed.row[DESCRIPTION_FIELD];
    return typeof value === 'string' ? value : '';
  });

  constructor() {
    this.i18n.register('items', { en, de, es });
    effect(() => {
      if (this.withPhase()) void loadWuxingWords(this.i18n);
    });
    this.started = this.load();
  }

  /** Resolves once every item collection the catalog has is listed. */
  ready(): Promise<void> {
    return this.started;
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
    const answer = await this.call(() => this.api.catalog({ operation: CATALOG_OPERATION.Collections } as CatalogInput));
    const collections = (answer?.collections ?? []) as Collection[];
    const held = ITEM_COLLECTIONS.flatMap((name) => collections.filter((one) => one.name === name));
    const lists = await Promise.all(held.map((one) => this.listOf(one)));
    this.rows.set(lists.flat());
  }

  private async listOf(one: Collection): Promise<ItemRow[]> {
    const answer = await this.call(() => this.api.catalog({ operation: CATALOG_OPERATION.List, collection: one.name } as CatalogInput));
    const listed = (answer?.rows ?? []) as Listed[];
    return listed.map((item) => itemRow(one.label, { ref: item.ref, source: item.source, row: inTurns(item.row) as Row }));
  }

  /** Open a row of the table, as a link that can be shared. */
  openRow(row: Row): void {
    const item = this.rows().find((one) => one === row);
    if (!item) return;
    void this.router.navigate([ITEMS_PATH], { queryParams: { entry: item.ref } });
  }
}
