// The list of named values shows the pools a table plays (FE_S25_12).
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { KeyValueList } from './key-value-list';

describe('the key-value list, without stamina (FE_S25_12)', () => {
  it('shows the pools a table plays, never sp or stamina', () => {
    const fixture = TestBed.createComponent(KeyValueList);
    fixture.componentRef.setInput('entries', { hp: 30, mp: 5, sp: 20, ap: 3, strikes: [{ damage: 4, stamina: 10 }], stamina: 15 });
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent!;
    expect(text).toContain('hp');
    expect(text).toContain('ap');
    expect(text).not.toMatch(/\bsp\b/);
    expect(text).not.toContain('stamina');
  });
});
