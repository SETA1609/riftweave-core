// The list of named values shows a time in turns (FE_S25_11): every command answer shown whole goes through it.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { KeyValueList } from './key-value-list';

describe('the key-value list, in turns', () => {
  it('shows an effect of 12 seconds as 3 turns, never as seconds', () => {
    const fixture = TestBed.createComponent(KeyValueList);
    fixture.componentRef.setInput('entries', { outcome: 'hit', effects: [{ effect: 'core:effect/pinned', magnitude: 2, duration: 12 }], seconds_left: 12 });
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent!;
    expect(text).toContain('"turns":3');
    expect(text).toContain('turns_left');
    expect(text).not.toContain('duration');
    expect(text).not.toContain('seconds_left');
  });
});
