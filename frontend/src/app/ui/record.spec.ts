// The record shows no stamina (FE_S25_12).
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { RecordView } from './record';

describe('the record without stamina (FE_S25_12)', () => {
  it('shows no tile for sp', () => {
    const fixture = TestBed.createComponent(RecordView);
    fixture.componentRef.setInput('entries', { hp: 30, sp: 20, outcome: 'hit' });
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent!;
    expect(text).toContain('hp');
    expect(text).not.toContain('sp');
  });
});
