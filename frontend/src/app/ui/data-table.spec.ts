// rw-data-table (FE_S08_11): columns from a dotted field, sort by a header, a filter row of words,
// a choice per column of few values and a range per number column, and a row that opens.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { DataTable, EMPTY_FILTER, cellText, columnKind, COLUMN_KIND, filterRows, sortRows, valueAt, type Column, type TableFilter } from './data-table';

const COLUMNS: Column[] = [
  { field: 'label', label: 'Name' },
  { field: 'weapon.skill', label: 'Skill' },
  { field: 'cost', label: 'Cost' },
  { field: 'weapon.properties', label: 'Properties' },
];
const ROWS = [
  { label: 'Dagger', description: 'A short blade.', weapon: { skill: 'core:skill/blades', properties: ['light', 'thrown'] }, cost: 2 },
  { label: 'Longbow', description: 'Shoots far.', weapon: { skill: 'core:skill/bows', properties: ['two_handed'] }, cost: 50 },
  { label: 'Club', description: 'Wood.', weapon: { skill: 'core:skill/blunt', properties: [] } },
];
const NONE: TableFilter = { text: '', equals: {}, min: {}, max: {} };

describe('the data table, as functions', () => {
  it('reads a dotted field and shows a ref by its key, a list joined, and an object as its pairs', () => {
    expect(valueAt(ROWS[0], 'weapon.skill')).toBe('core:skill/blades');
    expect(valueAt(ROWS[2], 'cost')).toBeUndefined();
    expect(cellText('core:skill/blades')).toBe('blades');
    expect(cellText(['light', 'thrown'])).toBe('light, thrown');
    expect(cellText({ agi: 6, level: 8 })).toBe('agi 6, level 8');
    expect(cellText(undefined)).toBe('');
    expect(cellText(true)).toBe('yes');
  });

  it('tells a number column from a column of choices', () => {
    expect(columnKind(ROWS, 'cost')).toBe(COLUMN_KIND.Number);
    expect(columnKind(ROWS, 'weapon.skill')).toBe(COLUMN_KIND.Choice);
    expect(columnKind(ROWS, 'weapon.properties')).toBe(COLUMN_KIND.Choice);
  });

  it('sorts by a field either way, with a row that lacks it last', () => {
    expect(sortRows(ROWS, { field: 'cost', descending: false }).map((row) => row.label)).toEqual(['Dagger', 'Longbow', 'Club']);
    expect(sortRows(ROWS, { field: 'cost', descending: true }).map((row) => row.label)).toEqual(['Longbow', 'Dagger', 'Club']);
    expect(sortRows(ROWS, { field: 'label', descending: false }).map((row) => row.label)).toEqual(['Club', 'Dagger', 'Longbow']);
    expect(sortRows(ROWS, null)).toEqual(ROWS);
  });

  it('filters by words in any column or the description, a choice, an item of a list, and a range', () => {
    const labels = (filter: Partial<TableFilter>) => filterRows(ROWS, COLUMNS, { ...NONE, ...filter }).map((row) => row.label);
    expect(labels({})).toEqual(['Dagger', 'Longbow', 'Club']);
    expect(labels({ text: 'SHORT' })).toEqual(['Dagger']);
    expect(labels({ text: 'bows' })).toEqual(['Longbow']);
    expect(labels({ equals: { 'weapon.skill': 'core:skill/blades' } })).toEqual(['Dagger']);
    expect(labels({ equals: { 'weapon.properties': 'thrown' } })).toEqual(['Dagger']);
    expect(labels({ min: { cost: 10 } })).toEqual(['Longbow']);
    expect(labels({ max: { cost: 10 } })).toEqual(['Dagger']);
  });
});

describe('the data table, on screen', () => {
  function shown() {
    const fixture = TestBed.createComponent(DataTable);
    fixture.componentRef.setInput('columns', COLUMNS);
    fixture.componentRef.setInput('rows', ROWS);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const names = () => Array.from(element.querySelectorAll('tbody tr')).map((row) => row.querySelector('td')!.textContent!.trim());
    return { fixture, element, names };
  }

  it('shows a header per column and a row per row, with the cells as text', () => {
    const { element, names } = shown();
    expect(Array.from(element.querySelectorAll('thead th button')).map((cell) => cell.textContent!.trim())).toEqual(['Name', 'Skill', 'Cost', 'Properties']);
    expect(names()).toEqual(['Dagger', 'Longbow', 'Club']);
    expect(element.querySelector('tbody tr')!.textContent).toContain('blades');
  });

  it('sorts on a header click, then the other way, and says so to a screen reader', () => {
    const { fixture, element, names } = shown();
    const cost = element.querySelectorAll<HTMLButtonElement>('thead th button')[2];
    cost.click();
    fixture.detectChanges();
    expect(names()).toEqual(['Dagger', 'Longbow', 'Club']);
    expect(cost.closest('th')!.getAttribute('aria-sort')).toBe('ascending');
    cost.click();
    fixture.detectChanges();
    expect(names()).toEqual(['Longbow', 'Dagger', 'Club']);
    expect(cost.closest('th')!.getAttribute('aria-sort')).toBe('descending');
  });

  it('filters from the filter row: words, a choice, and a range', () => {
    const { fixture, element, names } = shown();
    const words = element.querySelector<HTMLInputElement>('[data-filter="text"]')!;
    words.value = 'wood';
    words.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(names()).toEqual(['Club']);
    words.value = '';
    words.dispatchEvent(new Event('input'));
    const skill = element.querySelector<HTMLSelectElement>('[data-filter="weapon.skill"]')!;
    expect(Array.from(skill.options).map((option) => option.textContent!.trim())).toEqual(['', 'blades', 'blunt', 'bows']);
    skill.value = 'core:skill/bows';
    skill.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(names()).toEqual(['Longbow']);
    skill.value = '';
    skill.dispatchEvent(new Event('change'));
    const least = element.querySelector<HTMLInputElement>('[data-filter-min="cost"]')!;
    least.value = '10';
    least.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(names()).toEqual(['Longbow']);
  });

  it('starts the filter and the sort over when the columns change', () => {
    const { fixture, names } = shown();
    fixture.componentInstance.setChoice('weapon.skill', 'core:skill/bows');
    fixture.componentInstance.sortBy('cost');
    fixture.detectChanges();
    expect(names()).toEqual(['Longbow']);
    fixture.componentRef.setInput('columns', [{ field: 'label', label: 'Name' }]);
    fixture.detectChanges();
    expect(fixture.componentInstance.filter()).toEqual(EMPTY_FILTER);
    expect(fixture.componentInstance.sort()).toBeNull();
    expect(names()).toEqual(['Dagger', 'Longbow', 'Club']);
  });

  it('opens a row on a click and on Enter', () => {
    const { fixture, element } = shown();
    const opened: unknown[] = [];
    fixture.componentInstance.open.subscribe((row) => opened.push(row));
    element.querySelectorAll<HTMLElement>('tbody tr')[1].click();
    element.querySelectorAll<HTMLElement>('tbody tr')[2].dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    expect(opened).toEqual([ROWS[1], ROWS[2]]);
  });
});
