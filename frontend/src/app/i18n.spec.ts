// The app's own text in English, German, and Spanish (FE_S11_01, docs/backend/frontend.md#languages):
// one locale folder per area with the same keys in every language (FE_S11_08), every area a file
// reads is shared or registered by its page, every menu entry has a key, no template keeps a
// literal string, and switching the language re-renders a screen without a reload.
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import tree from '../../../backend/contract/menu.json';
import { routes } from './app.routes';
import { AppContext, LANGUAGES, startLanguage } from './context';
import { FileImport } from './file-import';
import { I18n, SHARED_AREAS } from './i18n';
import { SettingsScreens } from './settings-screens';
import { Sheet } from './sheet';
import { LanguageSelect } from './ui/language-select';
import { MenuGrid } from './ui/menu-grid';

type Tree = { readonly [key: string]: string | Tree };

/** Every key of a locale file, as a dotted path. */
function keys(tree: Tree, prefix = ''): string[] {
  return Object.entries(tree).flatMap(([key, value]) => (typeof value === 'string' ? [prefix + key] : keys(value, `${prefix}${key}.`)));
}

/** The screens FE_S11_04_frontend-screen-strings moves to keys; until then they keep their English. */
const PENDING: string[] = [];
/** Words a template may show as they are: the name of the game. */
const ALLOWED = ['Riftweave'];
/** The attributes a person reads, which must be bound to a key, not written out. */
const READ_ATTRIBUTES = /\s(label|title|message|placeholder|aria-label|alt)="([^"]*)"/g;

/** The few calls of node:fs this spec reads the templates with. The app has no Node types, so the
 * module is loaded at run time, where Vitest runs on Node. */
type FileSystem = {
  readFileSync(path: string, encoding: 'utf8'): string;
  readdirSync(path: string, options: { withFileTypes: true }): { name: string; isDirectory(): boolean }[];
};
const NODE_FS = 'node:fs';
const fs = (await import(/* @vite-ignore */ NODE_FS)) as FileSystem;
const SRC = `${(globalThis as unknown as { process: { cwd(): string } }).process.cwd()}/src`;
const APP = `${SRC}/app`;
const LOCALES = `${SRC}/locales`;
/** The shared areas, which the Go core reads too (BE_S11_05). */
const SHARED_LOCALES = `${SRC}/../../backend/contract/locales`;
/** The files every locale folder holds: one per offered language. */
const LANGUAGE_FILES = LANGUAGES.map((language) => `${language.value}.json`).sort();

/** Every locale folder, by its area: `src/locales/<area>/`, and a page's own `<page>/locales/`. */
function localeFolders(): Map<string, string> {
  const folders = new Map<string, string>();
  for (const root of [LOCALES, SHARED_LOCALES]) {
    for (const entry of fs.readdirSync(root, { withFileTypes: true })) {
      if (entry.isDirectory()) folders.set(entry.name, `${root}/${entry.name}`);
    }
  }
  const walk = (directory: string): void => {
    for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
      const path = `${directory}/${entry.name}`;
      if (!entry.isDirectory()) continue;
      if (entry.name === 'locales') folders.set(directory.slice(directory.lastIndexOf('/') + 1), path);
      else walk(path);
    }
  };
  walk(APP);
  return folders;
}

function read(path: string): Tree {
  return JSON.parse(fs.readFileSync(path, 'utf8')) as Tree;
}

/** The app's source files, templates and code, without the specs. */
function sources(directory = APP): string[] {
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = `${directory}/${entry.name}`;
    if (entry.isDirectory()) return sources(path);
    return /\.(html|ts)$/.test(entry.name) && !entry.name.endsWith('.spec.ts') ? [path] : [];
  });
}

function templates(directory = APP): string[] {
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = `${directory}/${entry.name}`;
    if (entry.isDirectory()) return templates(path);
    return entry.name.endsWith('.html') && !PENDING.includes(entry.name) ? [path] : [];
  });
}

/** The literal words a template shows: its text outside tags, interpolations, and control flow,
 * and the read attributes written out. */
function literals(template: string): string[] {
  const attributes = [...template.matchAll(READ_ATTRIBUTES)].map((match) => match[2]);
  const text = template
    .replace(/<!--[\s\S]*?-->/g, ' ')
    .replace(/\{\{[\s\S]*?\}\}/g, ' ')
    .replace(/<[^>]*>/g, ' ')
    .replace(/@(else if|if|else|for|switch|case|default|empty|defer)\b[^{]*\{/g, ' ')
    .replace(/[{}]/g, ' ');
  return [...attributes, ...text.split(/\s+/)].map((word) => word.trim()).filter((word) => /\p{L}/u.test(word) && !ALLOWED.includes(word));
}

describe('the locale files (FE_S11_08)', () => {
  const folders = localeFolders();
  const en = (area: string) => read(`${folders.get(area)}/en.json`);

  it('hold one area each: no file sits at the top of src/locales or of the shared catalogs', () => {
    for (const root of [LOCALES, SHARED_LOCALES]) expect(fs.readdirSync(root, { withFileTypes: true }).filter((entry) => !entry.isDirectory()).map((entry) => entry.name)).toEqual([]);
  });

  it.each([...localeFolders()].map(([area, path]) => [area, path]))('%s has a file per language with the same keys', (_, path) => {
    expect(fs.readdirSync(path, { withFileTypes: true }).map((entry) => entry.name).sort()).toEqual(LANGUAGE_FILES);
    const source = keys(read(`${path}/en.json`)).sort();
    for (const file of LANGUAGE_FILES) expect(keys(read(`${path}/${file}`)).sort(), file).toEqual(source);
  });

  it('keep the shared areas in backend/contract/locales, each loaded by i18n.ts', () => {
    expect([...SHARED_AREAS].sort()).toEqual(['abbr', 'app', 'color', 'count', 'language', 'menu', 'modules', 'nav', 'network', 'screen', 'settings', 'theme']);
    for (const area of SHARED_AREAS) expect(folders.get(area), area).toBe(`${SHARED_LOCALES}/${area}`);
  });

  it('give every area a file reads to i18n.ts, or to the page that reads it, which registers it', () => {
    const areas = [...folders.keys()];
    const unregistered: string[] = [];
    for (const path of sources()) {
      const text = fs.readFileSync(path, 'utf8');
      const owner = path.replace(/\.html$/, '.ts');
      for (const area of areas) {
        if (SHARED_AREAS.includes(area) || !new RegExp(`['\`]${area}\\.[a-z_.]+['\`]`).test(text)) continue;
        // A module's words are fetched when it is on (`load<Area>Words`), not registered in the constructor.
        const source = fs.readFileSync(owner, 'utf8');
        if (!source.includes(`register('${area}'`) && !source.includes(`load${area[0].toUpperCase()}${area.slice(1)}Words(`)) unregistered.push(`${path.slice(APP.length + 1)}: ${area}`);
      }
    }
    expect(unregistered).toEqual([]);
  });

  it('name every menu entry of backend/contract/menu.json', () => {
    const menu = keys(en('menu'));
    const missing = tree.entries.map((entry) => entry.key).filter((key) => !menu.includes(key));
    expect(missing).toEqual([]);
  });

  it('offer English, German, and Spanish, each by its own name and flag', () => {
    expect(LANGUAGES).toEqual([
      { value: 'en', label: 'English', flag: 'us' },
      { value: 'de', label: 'Deutsch', flag: 'de' },
      { value: 'es', label: 'Español', flag: 'es' },
    ]);
  });
});

describe('the templates', () => {
  it.each(templates().map((path) => [path.slice(APP.length + 1), path]))('%s shows no literal string', (_, path) => {
    expect(literals(fs.readFileSync(path, 'utf8'))).toEqual([]);
  });

  it('are caught when they write a string out', () => {
    expect(literals('<rw-card title="Settings"><p>Hello {{ name }}</p></rw-card>')).toEqual(['Settings', 'Hello']);
    expect(literals('@if (ok) { <rw-alert [message]="text()" /> } <h1>Riftweave</h1>')).toEqual([]);
    expect(literals('@defer { <rw-phase-block /> }')).toEqual([]);
  });
});

describe('the language', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => vi.restoreAllMocks());

  it('starts from the saved one, else the browser one if offered, else English', () => {
    expect(startLanguage('es', 'de-DE')).toBe('es');
    expect(startLanguage(null, 'de-DE')).toBe('de');
    expect(startLanguage(null, 'fr-FR')).toBe('en');
    expect(startLanguage('xx', 'en-GB')).toBe('en');
  });

  it('translates a key, fills its values, and falls back to English', () => {
    const i18n = TestBed.inject(I18n);
    const context = TestBed.inject(AppContext);
    context.locale.set('de');
    expect(i18n.translate('menu.characters')).toBe('Charaktere');
    expect(i18n.translate('app.rules', { version: '1.2.3' })).toBe('Regeln 1.2.3');
    context.locale.set('fr');
    expect(i18n.translate('menu.characters')).toBe('Characters');
  });

  it("adds a page's area when the page registers it, in every language", () => {
    const i18n = TestBed.inject(I18n);
    const context = TestBed.inject(AppContext);
    expect(i18n.translate('probe.hello')).toBe('probe.hello');
    i18n.register('probe', { en: { hello: 'Hello' }, de: { hello: 'Hallo' }, es: { hello: 'Hola' } });
    expect(i18n.translate('probe.hello')).toBe('Hello');
    context.locale.set('de');
    expect(i18n.translate('probe.hello')).toBe('Hallo');
    expect(i18n.translate('menu.characters')).toBe('Charaktere');
  });

  it('re-renders a screen and sets <html lang> when it changes, and keeps the choice', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter(routes)] });
    const fixture = TestBed.createComponent(MenuGrid);
    fixture.componentRef.setInput('parent', 'start');
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.textContent).toContain('Character creation');
    TestBed.inject(AppContext).locale.set('es');
    await fixture.whenStable();
    expect(element.textContent).toContain('Creación de personaje');
    expect(element.textContent).toContain('Partidas guardadas');
    expect(document.documentElement.lang).toBe('es');
    expect(localStorage.getItem('riftweave.locale')).toBe('es');
  });

  it('is picked in the language select, which lists each language by its flag and own name', async () => {
    const fixture = TestBed.createComponent(LanguageSelect);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const toggle = element.querySelector<HTMLButtonElement>('button[aria-haspopup]')!;
    expect(toggle.getAttribute('aria-label')).toBe('Language');
    expect(toggle.querySelector('img')!.getAttribute('src')).toBe('flags/us.svg');
    toggle.click();
    await fixture.whenStable();
    const items = Array.from(element.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]'));
    expect(items.map((item) => item.textContent!.trim())).toEqual(['English', 'Deutsch', 'Español']);
    expect(items.map((item) => item.querySelector('img')!.getAttribute('src'))).toEqual(['flags/us.svg', 'flags/de.svg', 'flags/es.svg']);
    items[1].click();
    await fixture.whenStable();
    expect(TestBed.inject(AppContext).locale()).toBe('de');
    expect(element.querySelector('[role="menu"]')).toBeNull();
    expect(toggle.getAttribute('aria-label')).toBe('Sprache');
    expect(toggle.querySelector('img')!.getAttribute('src')).toBe('flags/de.svg');
  });

  it('changes the settings screens with it', async () => {
    const fixture = TestBed.createComponent(SettingsScreens);
    fixture.componentRef.setInput('section', 'network');
    fixture.detectChanges();
    TestBed.inject(AppContext).locale.set('de');
    await fixture.whenStable();
    const text = (fixture.nativeElement as HTMLElement).textContent!;
    expect(text).toContain('Netzwerk');
    expect(text).toContain('Diesen Server verwenden');
  });
});

describe('the play and character screens (FE_S11_04)', () => {
  beforeEach(() => localStorage.clear());

  it('re-render their own words when the language changes, and keep the game\'s abbreviations', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter(routes)] });
    const fixture = TestBed.createComponent(Sheet);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.textContent).toContain('Character sheet');
    TestBed.inject(AppContext).locale.set('de');
    await fixture.whenStable();
    fixture.detectChanges();
    expect(element.textContent).toContain('Charakterbogen');
    expect(element.textContent).toContain('Werte berechnen');
    expect(Array.from(element.querySelectorAll('.form-label')).map((label) => label.textContent!.trim())).toContain('str');
  });

  it('say a message already shown in the new language', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter(routes)] });
    const fixture = TestBed.createComponent(FileImport);
    fixture.componentInstance.notice.set({ key: 'import.character_imported', values: { label: 'mara' } });
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.textContent).toContain('Imported a character file as the save "mara".');
    TestBed.inject(AppContext).locale.set('es');
    await fixture.whenStable();
    fixture.detectChanges();
    expect(element.textContent).toContain('Archivo de personaje importado como la partida «mara».');
  });
});

