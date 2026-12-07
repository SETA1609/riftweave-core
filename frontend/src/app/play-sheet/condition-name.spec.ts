// The condition name pipe: the name of the state in the language, the key when it has none.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { AppContext } from '../context';
import { I18n } from '../i18n';
import { ConditionNamePipe } from './condition-name';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

describe('conditionName', () => {
  it('names the state, not its past participle, and follows the language', () => {
    const i18n = TestBed.inject(I18n);
    i18n.register('play_sheet', { en, de, es });
    const pipe = TestBed.runInInjectionContext(() => new ConditionNamePipe());
    expect(pipe.transform('poisoned')).toBe('Poison');
    TestBed.inject(AppContext).locale.set('de');
    expect(pipe.transform('poisoned')).toBe('Gift');
    expect(pipe.transform('module_trance')).toBe('module_trance');
  });
});
