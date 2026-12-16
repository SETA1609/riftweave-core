// The translate pipe (FE_S00_09, translate-pipe.md, docs/backend/frontend.md#languages): a locale key is
// translated where it shows, its values are filled in, a `Said` object (a key and its values) is translated
// the same way, an empty key shows nothing, and the pipe is impure, so a template re-reads its words when
// the language changes without a new input.
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { AppContext } from './context';
import { I18n } from './i18n';
import { TranslatePipe } from './translate-pipe';

const WORDS = {
  en: { hello: 'Hello', greet: 'Hi {{name}}' },
  de: { hello: 'Hallo', greet: 'Hallo {{name}}' },
  es: { hello: 'Hola', greet: 'Hola {{name}}' },
};

@Component({ selector: 'rw-translate-host', imports: [TranslatePipe], template: '<p>{{ key | t }}</p>' })
class Host {
  key = 'probe.hello';
}

function setup() {
  const i18n = TestBed.inject(I18n);
  i18n.register('probe', WORDS);
  const context = TestBed.inject(AppContext);
  context.locale.set('en');
  const pipe = TestBed.runInInjectionContext(() => new TranslatePipe());
  return { context, pipe };
}

describe('the translate pipe (FE_S00_09)', () => {
  it('shows nothing for an empty or a null key', () => {
    const { pipe } = setup();
    expect(pipe.transform('')).toBe('');
    expect(pipe.transform(null)).toBe('');
  });

  it('translates a key in the language set', () => {
    const { pipe, context } = setup();
    expect(pipe.transform('probe.hello')).toBe('Hello');
    context.locale.set('de');
    expect(pipe.transform('probe.hello')).toBe('Hallo');
  });

  it('fills the values of a key', () => {
    const { pipe } = setup();
    expect(pipe.transform('probe.greet', { name: 'Mara' })).toBe('Hi Mara');
  });

  it('translates a Said object with its values, or without them', () => {
    const { pipe } = setup();
    expect(pipe.transform({ key: 'probe.greet', values: { name: 'Mara' } })).toBe('Hi Mara');
    expect(pipe.transform({ key: 'probe.hello' })).toBe('Hello');
  });

  it('is impure: a template re-reads its words when the language changes, with the same input', () => {
    setup();
    expect((TranslatePipe as unknown as { ɵpipe: { pure: boolean } }).ɵpipe.pure).toBe(false);
    const fixture = TestBed.createComponent(Host);
    const element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    expect(element.textContent).toContain('Hello');
    TestBed.inject(AppContext).locale.set('es');
    fixture.detectChanges();
    expect(element.textContent).toContain('Hola');
    expect(fixture.componentInstance.key).toBe('probe.hello');
  });
});
