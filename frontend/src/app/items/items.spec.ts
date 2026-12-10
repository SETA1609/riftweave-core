// The item lookup (FE_S08_04): every item collection of `catalog` in one table, with the fields the
// kinds share (kind, slot, material, phase, tier, price in copper) to filter on, and a row that opens
// with its resolved fields.
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { routes } from '../app.routes';
import { AppContext } from '../context';
import { SAVE_STORE, memoryStore } from '../saves';
import { ITEM_FIELD, Items, itemColumns, itemRow, type Listed } from './items';

const DAGGER = { key: 'dagger', label: 'Dagger', description: 'A small blade.', type: 'weapon', phase: 'metal', cost: { quantity: 2, unit: 'gold' }, price_copper: 200, weapon: { skill: 'core:skill/piercing', damage: { dice: '1d4', type: 'piercing' } } };
const LONGBOW = { key: 'longbow', label: 'Longbow', description: 'Shoots far.', type: 'weapon', phase: 'wood', cost: { quantity: 50, unit: 'gold' }, price_copper: 5000, weapon: { skill: 'core:skill/bows', damage: { dice: '1d8', type: 'piercing' } } };
const HELMET = { key: 'helmet', label: 'Helmet', description: 'Guards the head.', type: 'armor', phase: 'metal', cost: { quantity: 10, unit: 'gold' }, price_copper: 1000, armor: { slot: 'head', dr_base: 1 } };
const RING = { key: 'silver_ring', label: 'Silver Ring', description: 'A plain band.', type: 'accessory', phase: 'metal', price_copper: 2500, accessory: { accessory_type: 'ring' } };
const IRON = { key: 'iron', label: 'Iron', description: 'Common and strong.', tier: 2, phase: 'metal', value_factor: 1 };
const FLAME_BLADE = { key: 'flame_blade', label: 'Flame Blade', description: 'A steel sword set with a ruby.', base_key: 'core:weapon/longsword', material_key: 'core:material/steel', phase: 'fire', price_copper: 3000 };

const COLLECTIONS = [
  { name: 'weapons', label: 'Weapons', count: 2, columns: [{ field: 'label', label: 'Weapon' }] },
  { name: 'armor', label: 'Armor', count: 1, columns: [{ field: 'label', label: 'Armor' }] },
  { name: 'accessories', label: 'Accessories', count: 1, columns: [{ field: 'label', label: 'Accessory' }] },
  { name: 'materials', label: 'Materials', count: 1, columns: [{ field: 'label', label: 'Material' }] },
  { name: 'crafted_items', label: 'Crafted items', count: 1, columns: [{ field: 'label', label: 'Item' }] },
  { name: 'spells', label: 'Spells', count: 0, columns: [{ field: 'label', label: 'Spell' }] },
];
const ROWS: Record<string, Listed[]> = {
  weapons: [{ ref: 'core:weapon/dagger', source: 'core', row: DAGGER }, { ref: 'core:weapon/longbow', source: 'core', row: LONGBOW }],
  armor: [{ ref: 'core:armor/helmet', source: 'core', row: HELMET }],
  accessories: [{ ref: 'core:accessory/silver_ring', source: 'core', row: RING }],
  materials: [{ ref: 'core:material/iron', source: 'core', row: IRON }],
  crafted_items: [{ ref: 'core:crafted_item/flame_blade', source: 'core', row: FLAME_BLADE }],
};

let sent: Record<string, unknown>[] = [];
let failing = false;
const fakeApi = {
  catalog: async (input: { operation: string; collection?: string }) => {
    sent.push(input);
    if (failing) throw new Error('the core is not answering');
    if (input.operation === 'collections') return { collections: COLLECTIONS };
    return { collection: input.collection, columns: COLLECTIONS.find((one) => one.name === input.collection)!.columns, rows: ROWS[input.collection!] ?? [] };
  },
};

describe('the item lookup (FE_S08_04)', () => {
  beforeEach(() => {
    sent = [];
    failing = false;
    localStorage.clear();
    TestBed.configureTestingModule({ providers: [provideRouter(routes), { provide: API, useValue: fakeApi }, { provide: SAVE_STORE, useValue: memoryStore() }] });
  });

  async function opened(entry = '') {
    const fixture = TestBed.createComponent(Items);
    if (entry) fixture.componentRef.setInput('entry', entry);
    fixture.detectChanges();
    await fixture.componentInstance.ready();
    fixture.detectChanges();
    await fixture.whenStable();
    return { fixture, page: fixture.componentInstance, element: fixture.nativeElement as HTMLElement };
  }

  const cells = (element: HTMLElement, column: number) =>
    Array.from(element.querySelectorAll('rw-data-table tbody tr')).map((row) => row.querySelectorAll('td')[column]?.textContent!.trim());

  it('flattens a listed row into the shared fields, leaving out what the item does not have', () => {
    const helmet = itemRow('Armor', ROWS['armor'][0]);
    expect(helmet).toMatchObject({ ref: 'core:armor/helmet', kind: 'Armor', label: 'Helmet', slot: 'head', phase: 'metal', price_copper: 1000 });
    expect(helmet.listed).toBe(ROWS['armor'][0]);
    expect('material' in helmet).toBe(false);
    expect('tier' in helmet).toBe(false);

    expect(itemRow('Accessories', ROWS['accessories'][0])).toMatchObject({ slot: 'ring', price_copper: 2500 });
    expect(itemRow('Crafted items', ROWS['crafted_items'][0])).toMatchObject({ material: 'core:material/steel', phase: 'fire', price_copper: 3000 });
    const iron = itemRow('Materials', ROWS['materials'][0]);
    expect(iron).toMatchObject({ kind: 'Materials', tier: 2, phase: 'metal' });
    expect('price_copper' in iron).toBe(false);
    expect('slot' in iron).toBe(false);
  });

  it('heads the columns in order with the translated words, the phase in the wuxing module\'s word', () => {
    const columns = itemColumns((key) => `<${key}>`, true);
    expect(columns.map((column) => column.field)).toEqual([ITEM_FIELD.Label, ITEM_FIELD.Kind, ITEM_FIELD.Slot, ITEM_FIELD.Material, ITEM_FIELD.Phase, ITEM_FIELD.Tier, ITEM_FIELD.Price]);
    expect(columns.map((column) => column.label)).toEqual([
      '<items.column_label>',
      '<items.column_kind>',
      '<items.column_slot>',
      '<items.column_material>',
      '<wuxing.phase>',
      '<items.column_tier>',
      '<items.column_price>',
    ]);
  });

  it('has no phase column with the wuxing module off (FE_S22_13)', () => {
    const columns = itemColumns((key) => `<${key}>`, false);
    expect(columns.map((column) => column.field)).toEqual([ITEM_FIELD.Label, ITEM_FIELD.Kind, ITEM_FIELD.Slot, ITEM_FIELD.Material, ITEM_FIELD.Tier, ITEM_FIELD.Price]);
  });

  it('shows the phase column and an opened item\'s phase only with the wuxing module on (FE_S22_13)', async () => {
    const off = await opened('core:material/iron');
    expect(off.page.columns().some((column) => column.field === ITEM_FIELD.Phase)).toBe(false);
    expect(off.page.details().some((detail) => detail.field === 'phase')).toBe(false);
    const context = TestBed.inject(AppContext);
    context.file.set({ ...context.file(), modules: ['wuxing'] });
    expect(off.page.columns().some((column) => column.field === ITEM_FIELD.Phase)).toBe(true);
    expect(off.page.details().some((detail) => detail.field === 'phase')).toBe(true);
  });

  it('lists every item collection the catalog has in one table, and asks for no other collection', async () => {
    const { page, element } = await opened();
    expect(sent[0]).toEqual({ operation: 'collections' });
    const listed = sent.filter((input) => input['operation'] === 'list').map((input) => input['collection']);
    expect(listed.sort()).toEqual(['accessories', 'armor', 'crafted_items', 'materials', 'weapons']);
    expect(page.rows().map((row) => row.label)).toEqual(['Dagger', 'Longbow', 'Helmet', 'Silver Ring', 'Iron', 'Flame Blade']);
    expect(cells(element, 0)).toEqual(['Dagger', 'Longbow', 'Helmet', 'Silver Ring', 'Iron', 'Flame Blade']);
    expect(cells(element, 1)).toEqual(['Weapons', 'Weapons', 'Armor', 'Accessories', 'Materials', 'Crafted items']);
    expect(Array.from(element.querySelectorAll('rw-data-table thead th')).map((th) => th.textContent!.trim())).toEqual(['Item', 'Kind', 'Slot', 'Material', 'Tier', 'Price (cp)']);
  });

  it('filters by kind and, with the wuxing module on, by phase with the table filters', async () => {
    const context = TestBed.inject(AppContext);
    context.file.set({ ...context.file(), modules: ['wuxing'] });
    const { fixture, element } = await opened();
    const kind = element.querySelector<HTMLSelectElement>('select[data-filter="kind"]')!;
    kind.value = 'Weapons';
    kind.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(cells(element, 0)).toEqual(['Dagger', 'Longbow']);

    kind.value = '';
    kind.dispatchEvent(new Event('change'));
    const phase = element.querySelector<HTMLSelectElement>('select[data-filter="phase"]')!;
    phase.value = 'metal';
    phase.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(cells(element, 0)).toEqual(['Dagger', 'Helmet', 'Silver Ring', 'Iron']);
  });

  it('opens a row on a click, as a link with its whole ref', async () => {
    const { fixture, element } = await opened();
    const router = TestBed.inject(Router);
    element.querySelectorAll<HTMLElement>('rw-data-table tbody tr')[2].click();
    await fixture.whenStable();
    const url = router.parseUrl(router.url);
    expect(url.root.children['primary'].segments.map((segment) => segment.path)).toEqual(['play', 'items']);
    expect(url.queryParams['entry']).toBe('core:armor/helmet');
  });

  it('shows an opened item with its resolved fields, a ref linking to its compendium row', async () => {
    const { element } = await opened('core:crafted_item/flame_blade');
    const entry = element.querySelector('[data-entry]')!;
    expect(entry.querySelector('h3')!.textContent).toContain('Flame Blade');
    expect(entry.textContent).toContain('core:crafted_item/flame_blade');
    expect(entry.textContent).toContain('A steel sword set with a ruby.');
    const material = entry.querySelector<HTMLAnchorElement>('a[data-ref="core:material/steel"]')!;
    expect(material.getAttribute('href')).toContain('/play/compendium');
    expect(material.getAttribute('href')).toContain('collection=materials');
    expect(material.getAttribute('href')).toContain('entry=steel');
    expect(entry.textContent).toContain('price_copper');
    expect(entry.textContent).toContain('3000');
  });

  it('says so when the opened ref is not an item', async () => {
    const { element } = await opened('core:weapon/no_such_thing');
    expect(element.querySelector('[data-entry]')).toBeNull();
    expect(element.querySelector('rw-alert')!.textContent).toContain('That item is not in the catalog.');
  });

  it('shows the error when the catalog fails', async () => {
    failing = true;
    const { element } = await opened();
    expect(element.querySelector('rw-alert')!.textContent).toContain('the core is not answering');
  });
});
