// The compendium (FE_S08_11): every catalog collection as a table, an entry whose refs link to their
// rows, a link that opens one row, and monsters as the bestiary's setting lets a player see them.
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { routes } from '../app.routes';
import { AppContext } from '../context';
import { SAVE_STORE, memoryStore } from '../saves';
import { Compendium, linkOf, refsIn } from './compendium';

const LOW_SWEEP = { key: 'low_sweep', label: 'Low Sweep', type: 'perk', category: 'combat', description: 'Trip after a hit.', ranks: 1 };
const HOOKING = { key: 'hooking_blows', label: 'Hooking Blows', type: 'perk', category: 'combat', description: 'Every cut reaches for a leg.', ranks: 1, prerequisite: { level: 8, perks: [{ perk: 'core:feature/low_sweep' }] }, rider: 'core:maneuver/trip' };
const DAGGER = { key: 'dagger', label: 'Dagger', description: 'A short blade.', weapon: { skill: 'core:skill/blades', damage: { dice: '1d4', type: 'piercing' } }, cost: 2 };
const LONGBOW = { key: 'longbow', label: 'Longbow', description: 'Shoots far.', weapon: { skill: 'core:skill/bows', damage: { dice: '1d8', type: 'piercing' } }, cost: 50 };
const FIRE_BOLT = { key: 'fire_bolt', label: 'Fire Bolt', description: 'A bolt of flame.', color: 'red', level: 1, effects: [{ effect: 'core:effect/damage_fire', magnitude: 2, duration: 12 }] };
const WOLF = { key: 'wolf', label: 'Wolf', description: 'A grey hunter.', level: 2, size: 'medium', phase: 'wood', tags: ['beast'] };
const SKELETON = { key: 'skeleton', label: 'Skeleton', description: 'Animated bones.', level: 1, size: 'medium', phase: 'metal', tags: ['undead'] };

const COLLECTIONS = [
  { name: 'weapons', label: 'Weapons', count: 2, columns: [{ field: 'label', label: 'Name' }, { field: 'weapon.skill', label: 'Skill' }, { field: 'cost', label: 'Cost' }] },
  { name: 'features', label: 'Perks and traits', count: 2, columns: [{ field: 'label', label: 'Name' }, { field: 'type', label: 'Type' }, { field: 'prerequisite', label: 'Prerequisite' }] },
  { name: 'spells', label: 'Spells', count: 1, columns: [{ field: 'label', label: 'Name' }] },
  { name: 'monsters', label: 'Monsters', count: 2, columns: [{ field: 'label', label: 'Name' }, { field: 'level', label: 'Level' }, { field: 'phase', label: 'Phase' }] },
];
const ROWS: Record<string, { ref: string; source: string; row: Record<string, unknown> }[]> = {
  weapons: [{ ref: 'core:weapon/dagger', source: 'core', row: DAGGER }, { ref: 'core:weapon/longbow', source: 'core', row: LONGBOW }],
  features: [{ ref: 'core:feature/low_sweep', source: 'core', row: LOW_SWEEP }, { ref: 'core:feature/hooking_blows', source: 'core', row: HOOKING }],
  spells: [{ ref: 'core:spell/fire_bolt', source: 'core', row: FIRE_BOLT }],
  monsters: [{ ref: 'core:monster/skeleton', source: 'core', row: SKELETON }, { ref: 'core:monster/wolf', source: 'core', row: WOLF }],
};

let sent: { command: string; input: Record<string, unknown> }[] = [];
const fakeApi = {
  catalog: async (input: { operation: string; collection?: string }) => {
    sent.push({ command: 'catalog', input });
    if (input.operation === 'collections') return { collections: COLLECTIONS };
    return { collection: input.collection, columns: COLLECTIONS.find((one) => one.name === input.collection)!.columns, rows: ROWS[input.collection!] };
  },
  bestiary: async (input: Record<string, unknown>) => {
    sent.push({ command: 'bestiary', input });
    return { entries: [{ monster: 'core:monster/wolf', label: 'Wolf', description: 'A grey hunter.', size: 'medium', knowledge: 'seen', shows: 'seen' }] };
  },
};

describe('the compendium (FE_S08_11)', () => {
  beforeEach(() => {
    sent = [];
    localStorage.clear();
    TestBed.configureTestingModule({ providers: [provideRouter(routes), { provide: API, useValue: fakeApi }, { provide: SAVE_STORE, useValue: memoryStore() }] });
  });

  async function opened(collection = '', entry = '') {
    const fixture = TestBed.createComponent(Compendium);
    if (collection) fixture.componentRef.setInput('collection', collection);
    if (entry) fixture.componentRef.setInput('entry', entry);
    fixture.detectChanges();
    await fixture.componentInstance.ready();
    fixture.detectChanges();
    return { fixture, page: fixture.componentInstance, element: fixture.nativeElement as HTMLElement };
  }

  it('finds the refs in an entry and links a ref of a collection to its row', () => {
    expect(refsIn(HOOKING)).toEqual(['core:feature/low_sweep', 'core:maneuver/trip']);
    expect(linkOf('core:feature/low_sweep')).toEqual({ collection: 'features', entry: 'low_sweep' });
    expect(linkOf('module:wuxing/spell/fox_fire')).toEqual({ collection: 'spells', entry: 'module:wuxing/spell/fox_fire' });
    expect(linkOf('core:maneuver/trip')).toBeNull();
  });

  it('lists the collections, and shows the first as a table', async () => {
    const { element } = await opened();
    expect(Array.from(element.querySelectorAll('[role="tab"]')).map((tab) => tab.textContent!.trim())).toEqual(['Weapons (2)', 'Perks and traits (2)', 'Spells (1)', 'Monsters (2)']);
    expect(element.querySelector('[role="tab"][aria-selected="true"]')!.textContent).toContain('Weapons');
    expect(Array.from(element.querySelectorAll('rw-data-table tbody tr')).map((row) => row.querySelector('td')!.textContent!.trim())).toEqual(['Dagger', 'Longbow']);
  });

  it('opens an entry from its link, with its prerequisite perk as a link to that perk', async () => {
    const { element } = await opened('features', 'hooking_blows');
    const entry = element.querySelector('[data-entry]')!;
    expect(entry.querySelector('h3')!.textContent).toContain('Hooking Blows');
    const link = entry.querySelector<HTMLAnchorElement>('a[data-ref="core:feature/low_sweep"]')!;
    expect(link.getAttribute('href')).toContain('collection=features');
    expect(link.getAttribute('href')).toContain('entry=low_sweep');
    expect(entry.querySelector('a[data-ref="core:maneuver/trip"]')).toBeNull();
    expect(entry.textContent).toContain('trip');
  });

  it('shows an effect of 12 seconds as 3 turns, never as seconds (FE_S25_11)', async () => {
    const { element } = await opened('spells', 'fire_bolt');
    const entry = element.querySelector('[data-entry]')!.textContent!;
    expect(entry).toContain('turns 3');
    expect(entry).not.toContain('duration');
    expect(entry).not.toContain('12');
  });

  it('opens a row on a click, as a link that can be shared', async () => {
    const { fixture, element } = await opened('weapons');
    const router = TestBed.inject(Router);
    element.querySelectorAll<HTMLElement>('rw-data-table tbody tr')[1].click();
    await fixture.whenStable();
    expect(router.url).toBe('/play/compendium?collection=weapons&entry=longbow');
  });

  it('shows every monster with the box off, and with it on only what the GM revealed to the table', async () => {
    const off = await opened('monsters');
    expect(off.page.visibleRows().map((row) => row['label'])).toEqual(['Skeleton', 'Wolf']);
    TestBed.inject(AppContext).setPlayersSeeOnlyKnown(true);
    const on = await opened('monsters');
    expect(sent.filter((call) => call.command === 'bestiary').at(-1)!.input).toMatchObject({ operation: 'view', players_see_only_known: true, player: 'table' });
    // A seen monster shows only what seeing it tells: no level and no phase.
    expect(on.page.visibleRows()).toEqual([{ label: 'Wolf', description: 'A grey hunter.', size: 'medium' }]);
  });
});
