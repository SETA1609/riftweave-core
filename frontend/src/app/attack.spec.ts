// The attack resolver shows an effect's time in turns (FE_S25_11).
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import { API } from './api';
import { Attack } from './attack';

describe('the attack result, in turns', () => {
  it('shows a maneuver effect of 12 seconds as 3 turns', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), { provide: API, useValue: {} }] });
    const page = TestBed.createComponent(Attack).componentInstance;
    page.result.set({ outcome: 'hit', damage: 4, effects: [{ effect: 'core:effect/pinned', magnitude: 2, duration: 12 }] } as never);
    expect(page.steps()).toMatchObject({ effects: [{ effect: 'core:effect/pinned', magnitude: 2, turns: 3 }] });
    expect(JSON.stringify(page.steps())).not.toContain('duration');
  });
});
