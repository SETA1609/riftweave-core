// See data-table.md.
import { Component, computed, inject, input, linkedSignal, output } from '@angular/core';
import de from '../../locales/table/de.json';
import en from '../../locales/table/en.json';
import es from '../../locales/table/es.json';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';

export interface Column {
  readonly field: string;
  readonly label: string;
}
export type Row = Readonly<Record<string, unknown>>;
export interface Sort {
  readonly field: string;
  readonly descending: boolean;
}
/** The filter row: words, a chosen value per choice column, and a range per number column. */
export interface TableFilter {
  readonly text: string;
  readonly equals: Readonly<Record<string, string>>;
  readonly min: Readonly<Record<string, number>>;
  readonly max: Readonly<Record<string, number>>;
}

/** How a column filters: a range of numbers, a choice among its values, or only by words. */
export const COLUMN_KIND = { Number: 'number', Choice: 'choice', Words: 'words' } as const;
export type ColumnKind = (typeof COLUMN_KIND)[keyof typeof COLUMN_KIND];

/** A column with more values than this filters only by words. */
const MOST_CHOICES = 40;
/** The fields a row's words are also searched in, beside its columns. */
const SEARCHED = ['description'] as const;
const REF = /^(core|module):[^\s]+\/([a-z0-9_]+)$/;
export const EMPTY_FILTER: TableFilter = { text: '', equals: {}, min: {}, max: {} };

/** The value at a dotted path, such as weapon.damage.type. */
export function valueAt(row: Row, path: string): unknown {
  let value: unknown = row;
  for (const part of path.split('.')) {
    if (value === null || typeof value !== 'object') return undefined;
    value = (value as Record<string, unknown>)[part];
  }
  return value;
}

/** A value as a cell shows it: a ref by its key, a list joined, an object as its pairs. */
export function cellText(value: unknown): string {
  if (value === undefined || value === null) return '';
  if (typeof value === 'boolean') return value ? 'yes' : 'no';
  if (typeof value === 'string') return REF.exec(value)?.[2] ?? value;
  if (typeof value === 'number') return String(value);
  if (Array.isArray(value)) return value.map(cellText).filter(Boolean).join(', ');
  return Object.entries(value as Record<string, unknown>)
    .map(([key, inner]) => (typeof inner === 'object' && inner !== null ? cellText(inner) : `${key} ${cellText(inner)}`))
    .filter(Boolean)
    .join(', ');
}

/** The single values a cell holds: itself, or a list's items. */
function items(value: unknown): unknown[] {
  return Array.isArray(value) ? value : value === undefined || value === null ? [] : [value];
}

/** The distinct choices a column holds, as strings, sorted by how they show. */
export function choicesOf(rows: readonly Row[], field: string): string[] {
  const values = new Set<string>();
  for (const row of rows) for (const item of items(valueAt(row, field))) if (typeof item === 'string' || typeof item === 'number') values.add(String(item));
  return [...values].sort((a, b) => cellText(a).localeCompare(cellText(b)));
}

export function columnKind(rows: readonly Row[], field: string): ColumnKind {
  const present = rows.map((row) => valueAt(row, field)).filter((value) => value !== undefined && value !== null);
  if (present.length > 0 && present.every((value) => typeof value === 'number')) return COLUMN_KIND.Number;
  if (present.some((value) => typeof value === 'object' && !Array.isArray(value))) return COLUMN_KIND.Words;
  const choices = choicesOf(rows, field).length;
  return choices > 0 && choices <= MOST_CHOICES ? COLUMN_KIND.Choice : COLUMN_KIND.Words;
}

function compare(left: unknown, right: unknown): number {
  if (typeof left === 'number' && typeof right === 'number') return left - right;
  return cellText(left).localeCompare(cellText(right));
}

/** The rows in the sort's order; a row without the field sorts last, either way. */
export function sortRows<T extends Row>(rows: readonly T[], sort: Sort | null): T[] {
  if (sort === null) return [...rows];
  const missing = (row: T) => valueAt(row, sort.field) === undefined;
  return [...rows].sort((a, b) => {
    if (missing(a) || missing(b)) return Number(missing(a)) - Number(missing(b));
    const order = compare(valueAt(a, sort.field), valueAt(b, sort.field));
    return sort.descending ? -order : order;
  });
}

/** The rows that match every part of the filter. */
export function filterRows<T extends Row>(rows: readonly T[], columns: readonly Column[], filter: TableFilter): T[] {
  const words = filter.text.trim().toLowerCase();
  return rows.filter((row) => {
    if (words) {
      const text = [...columns.map((column) => valueAt(row, column.field)), ...SEARCHED.map((field) => valueAt(row, field))];
      if (!text.some((value) => cellText(value).toLowerCase().includes(words) || (typeof value === 'string' && value.toLowerCase().includes(words)))) return false;
    }
    for (const [field, wanted] of Object.entries(filter.equals)) {
      if (wanted && !items(valueAt(row, field)).some((item) => String(item) === wanted)) return false;
    }
    for (const [field, least] of Object.entries(filter.min)) {
      const value = valueAt(row, field);
      if (typeof value !== 'number' || value < least) return false;
    }
    for (const [field, most] of Object.entries(filter.max)) {
      const value = valueAt(row, field);
      if (typeof value !== 'number' || value > most) return false;
    }
    return true;
  });
}

/** A record without one key. */
function without<V>(record: Readonly<Record<string, V>>, key: string): Record<string, V> {
  const { [key]: _gone, ...rest } = record;
  return rest;
}

@Component({
  imports: [TranslatePipe],
  selector: 'rw-data-table',
  styleUrl: './data-table.css',
  templateUrl: './data-table.html',
})
export class DataTable {
  readonly columns = input.required<readonly Column[]>();
  readonly rows = input.required<readonly Row[]>();
  /** The accessible name of the table. */
  readonly caption = input('');
  readonly open = output<Row>();

  /** The sort and the filter start over when the columns change: another table's fields do not apply. */
  readonly sort = linkedSignal<readonly Column[], Sort | null>({ source: this.columns, computation: () => null });
  readonly filter = linkedSignal<readonly Column[], TableFilter>({ source: this.columns, computation: () => EMPTY_FILTER });
  readonly kinds = computed(() => new Map(this.columns().map((column) => [column.field, columnKind(this.rows(), column.field)])));
  readonly choices = computed(() => new Map(this.columns().map((column) => [column.field, choicesOf(this.rows(), column.field)])));
  readonly shown = computed(() => sortRows(filterRows(this.rows(), this.columns(), this.filter()), this.sort()));
  readonly kind = COLUMN_KIND;
  readonly valueAt = valueAt;
  readonly cellText = cellText;

  constructor() {
    inject(I18n).register('table', { en, de, es });
  }

  /** Sort by a column: ascending first, then descending. */
  sortBy(field: string): void {
    const current = this.sort();
    this.sort.set({ field, descending: current?.field === field && !current.descending });
  }

  ariaSort(field: string): string | null {
    const current = this.sort();
    if (current?.field !== field) return null;
    return current.descending ? 'descending' : 'ascending';
  }

  setText(text: string): void {
    this.filter.update((filter) => ({ ...filter, text }));
  }

  setChoice(field: string, value: string): void {
    this.filter.update((filter) => ({ ...filter, equals: value ? { ...filter.equals, [field]: value } : without(filter.equals, field) }));
  }

  setBound(bound: 'min' | 'max', field: string, value: string): void {
    const number = value.trim() === '' ? NaN : Number(value);
    this.filter.update((filter) => ({ ...filter, [bound]: Number.isNaN(number) ? without(filter[bound], field) : { ...filter[bound], [field]: number } }));
  }

  /** Open a row from the keyboard as a click does. */
  key(event: KeyboardEvent, row: Row): void {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      this.open.emit(row);
    }
  }
}
