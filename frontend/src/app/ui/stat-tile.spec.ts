// rw-stat-tile and rw-stat-grid (FE_S25_05): the value as given, with no limit.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { StatGrid } from './stat-grid';
import { StatTile } from './stat-tile';

describe('stat tiles', () => {
  it('shows a name over exactly the value it is given', () => {
    const fixture = TestBed.createComponent(StatTile);
    fixture.componentRef.setInput('label', 'HP');
    fixture.componentRef.setInput('value', 51);
    fixture.detectChanges();
    const spans = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('span')).map((one) => one.textContent!.trim());
    expect(spans).toEqual(['HP', '51']);
  });

  it('makes a tile per entry', () => {
    const fixture = TestBed.createComponent(StatGrid);
    fixture.componentRef.setInput('entries', { hp: 51, mp: 34 });
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelectorAll('rw-stat-tile').length).toBe(2);
  });
});
