// Every unit spec starts with empty storage (QA_S00_13). The builder runs spec files without isolation, so files
// that share a worker share one jsdom and its localStorage; a setting one test saves must not reach the next.
// The tests of one file run in order, so the second and third see what the first left behind.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { AppContext } from './context';

describe('a unit spec starts with empty storage (QA_S00_13)', () => {
  it('saves a language, a module, and a session value', () => {
    globalThis.localStorage.setItem('riftweave.locale', 'de');
    globalThis.localStorage.setItem('riftweave.settings', JSON.stringify({ modules: ['wuxing'] }));
    globalThis.sessionStorage.setItem('riftweave.probe', 'left');
    expect(globalThis.localStorage.length).toBeGreaterThan(0);
  });

  it('finds neither storage holding what the test before saved', () => {
    expect(globalThis.localStorage.length).toBe(0);
    expect(globalThis.sessionStorage.length).toBe(0);
  });

  it('saves the language and the module again', () => {
    globalThis.localStorage.setItem('riftweave.locale', 'de');
    globalThis.localStorage.setItem('riftweave.settings', JSON.stringify({ modules: ['wuxing'] }));
  });

  it('so the app context of the next test starts with no module and not that language', () => {
    const context = TestBed.inject(AppContext);
    expect(context.modules()).toEqual([]);
    expect(context.locale()).not.toBe('de');
  });
});
