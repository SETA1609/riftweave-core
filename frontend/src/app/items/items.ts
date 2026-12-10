// See items.md.
import { Component, input, signal } from '@angular/core';
import type { Column, Row } from '../ui/data-table';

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

/**
 * The item row of a listed row. `kind` is the collection's label as `catalog collections` names it.
 * slot: armor.slot, else accessory.accessory_type; material: material_key, else material; phase,
 * tier, and price_copper as the row holds them.
 */
export function itemRow(kind: string, listed: Listed): ItemRow {
  throw new Error(`not implemented: itemRow(${kind}, ${listed.ref})`);
}

/** The table's columns, headed by the translated labels: label, kind, slot, material, phase, tier, price. */
export function itemColumns(translate: (key: string) => string): Column[] {
  throw new Error(`not implemented: itemColumns(${typeof translate})`);
}

@Component({
  selector: 'rw-items',
  styleUrl: './items.css',
  templateUrl: './items.html',
})
export class Items {
  /** The item open, from the URL's query: its whole ref (`?entry=core:weapon/dagger`). */
  readonly entry = input('');
  readonly rows = signal<ItemRow[]>([]);
  readonly error = signal('');

  /** Resolves once every item collection the catalog has is listed. */
  async ready(): Promise<void> {
    throw new Error('not implemented: Items.ready');
  }
}
