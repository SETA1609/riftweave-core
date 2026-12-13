// The bestiary shows a monster row's effect times in turns (FE_S25_11).
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import { API } from '../api';
import { SHOWS, Bestiary } from './bestiary';

const WOLF = { key: 'wolf', label: 'Wolf', level: 2, attacks: [{ effect: 'core:effect/pinned', magnitude: 1, duration: 12 }] };
const api = { catalog: async () => ({ row: { ref: 'core:monster/wolf', row: WOLF } }), monsterSheet: async () => ({}) };

describe('the bestiary row, in turns', () => {
  it('shows an effect of 12 seconds as 3 turns', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), { provide: API, useValue: api }] });
    const page = TestBed.createComponent(Bestiary).componentInstance;
    await page.open({ monster: 'core:monster/wolf', label: 'Wolf', description: '', size: 'medium', knowledge: 'known', shows: SHOWS.Full } as never);
    expect(page.opened()?.row?.['attacks']).toEqual([{ effect: 'core:effect/pinned', magnitude: 1, turns: 3 }]);
  });
});
