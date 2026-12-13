// The import screen on the home page (FE_S00_09, docs/backend/files.md#in-the-frontend) over a fake API and a
// store in memory: each kind of file it accepts is checked by the core and imported as a save (or a setting),
// a file that needs a module this browser does not load is held until the person enables it or accepts the
// loss, the rules of another build are warned about, and a broken file is refused with nothing changed.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { API, type Session, type StoredActor } from './api';
import { AppContext } from './context';
import { encodeFile, makeFile } from './files';
import { FileImport } from './file-import';
import { SAVE_STORE, memoryStore } from './saves';
import { defaultSettings, encodeSettings } from './settings-file';

const actor = { attributes: {}, level: 1 } as unknown as StoredActor;
function session(steps = 0): Session {
  return { rules_version: 'dev', ruleset: { modules: [] }, start: actor, log: Array.from({ length: steps }, () => ({ command: 'rest', input: {} })), actor } as unknown as Session;
}

let checkFails = false;
let authorProblems: { path: string; message: string }[] = [];
let calls: string[] = [];
const fakeApi = {
  checkActor: async (stored: StoredActor) => {
    calls.push('checkActor');
    if (checkFails) throw new Error('level is not a number');
    return stored;
  },
  startSession: async () => {
    calls.push('startSession');
    return session(0);
  },
  replay: async (saved: Session) => {
    calls.push('replay');
    return { session: saved, matches: true };
  },
  author: async () => {
    calls.push('author');
    return { spells: [{ problems: authorProblems }] };
  },
};

beforeEach(() => {
  checkFails = false;
  authorProblems = [];
  calls = [];
});

function setup() {
  const store = memoryStore();
  TestBed.configureTestingModule({ providers: [{ provide: API, useValue: fakeApi }, { provide: SAVE_STORE, useValue: store }] });
  const fixture = TestBed.createComponent(FileImport);
  const element = fixture.nativeElement as HTMLElement;
  fixture.detectChanges();
  return { store, fixture, element, screen: fixture.componentInstance, context: TestBed.inject(AppContext) };
}

/** The file input of the screen, given a file as if the person had picked it. */
function choose(element: HTMLElement, name: string, text: string): void {
  const input = element.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(input, 'files', { configurable: true, value: [new File([text], name, { type: 'application/json' })] });
  input.dispatchEvent(new Event('change'));
}

function button(element: HTMLElement, label: string): HTMLButtonElement {
  return Array.from(element.querySelectorAll<HTMLButtonElement>('button')).find((item) => item.textContent!.trim() === label)!;
}

const MISSING = 'module wuxing is not enabled here (module:wuxing/phase/fire): enable it, or confirm the loss';
const WUXING_SPELL = makeFile('spell', { key: 'core:spell/probe', phase: 'module:wuxing/phase/fire' }, 'dev', [{ id: 'wuxing', version: '0.1.0' }]);

describe('the file import (FE_S00_09)', () => {
  it('imports a character file as a save, after the core checks it', async () => {
    const { store, fixture, element } = setup();
    choose(element, 'mara.riftweave.json', encodeFile(makeFile('character', actor, 'dev')));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('Imported a character file as the save "mara".');
    });
    expect(calls).toEqual(['checkActor', 'startSession']);
    expect([...store.records.values()].map((record) => record.name)).toEqual(['mara']);
  });

  it('imports a session file as a save with its log', async () => {
    const { store, fixture, element } = setup();
    choose(element, 'run.riftweave.json', encodeFile(makeFile('session', session(2), 'dev')));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('Imported a session file as the save "run".');
    });
    expect(calls).toEqual(['replay']);
    expect([...store.records.values()][0].session.log).toHaveLength(2);
  });

  it('checks a spell file through the author command and says it checks', async () => {
    const { fixture, element } = setup();
    choose(element, 'spell.json', encodeFile(makeFile('spell', { key: 'core:spell/probe' }, 'dev')));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('Imported a spell file: it checks.');
    });
    expect(calls).toEqual(['author']);
  });

  it('applies a settings file and its locale', async () => {
    const { fixture, element, context } = setup();
    choose(element, 'riftweave-settings.json', encodeSettings({ ...defaultSettings(), locale: 'de' }));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(context.locale()).toBe('de');
    });
    expect(calls).toEqual([]);
  });

  it('holds a file that needs a module this browser does not load, with the rows at stake', async () => {
    const { store, fixture, element } = setup();
    choose(element, 'phase.json', encodeFile(WUXING_SPELL));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain(MISSING);
    });
    expect(button(element, 'Enable and import')).toBeDefined();
    expect(button(element, 'Import anyway')).toBeDefined();
    expect(element.textContent).not.toContain('Imported a spell file');
    expect(store.records.size).toBe(0);
  });

  it('enables the missing module and imports, when the person asks', async () => {
    const { fixture, element, context } = setup();
    choose(element, 'phase.json', encodeFile(WUXING_SPELL));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(button(element, 'Enable and import')).toBeDefined();
    });
    button(element, 'Enable and import').click();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('Imported a spell file: it checks.');
    });
    expect(context.modules()).toContain('wuxing');
    expect(element.textContent).not.toContain(MISSING);
  });

  it('imports without the module when the person accepts the loss, and says what was left out', async () => {
    const { fixture, element, context } = setup();
    choose(element, 'phase.json', encodeFile(WUXING_SPELL));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(button(element, 'Import anyway')).toBeDefined();
    });
    button(element, 'Import anyway').click();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('imported without its modules: wuxing');
      expect(element.textContent).toContain('Imported a spell file: it checks.');
    });
    expect(context.modules()).not.toContain('wuxing');
  });

  it('warns about a file made with other rules and still imports it', async () => {
    const { fixture, element } = setup();
    choose(element, 'old.json', encodeFile(makeFile('spell', { key: 'core:spell/probe' }, '0.0.1')));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('made with rules 0.0.1; this app runs dev');
      expect(element.textContent).toContain('Imported a spell file: it checks.');
    });
  });

  it('refuses a file that is not JSON, with nothing changed', async () => {
    const { store, fixture, element } = setup();
    choose(element, 'broken.json', 'nope');
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('broken.json: not a Riftweave file: it is not a JSON object; nothing changed');
    });
    expect(store.records.size).toBe(0);
  });

  it('refuses a file of a kind it does not know', async () => {
    const { fixture, element } = setup();
    choose(element, 'other.json', '{"riftweave":"nothing","rules_version":"dev","modules":[],"data":{}}');
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('other.json: not a Riftweave file: "riftweave" is "nothing", not one of character, session, spell; nothing changed');
    });
  });

  it('refuses a character the core does not check, and saves nothing', async () => {
    const { store, fixture, element } = setup();
    checkFails = true;
    choose(element, 'mara.json', encodeFile(makeFile('character', actor, 'dev')));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('mara.json: level is not a number; nothing changed');
    });
    expect(calls).toEqual(['checkActor']);
    expect(store.records.size).toBe(0);
  });

  it('refuses a spell with problems, naming each one', async () => {
    const { store, fixture, element } = setup();
    authorProblems = [{ path: '/name', message: 'is required' }];
    choose(element, 'spell.json', encodeFile(makeFile('spell', { key: 'core:spell/probe' }, 'dev')));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('spell.json: the spell does not check: /name is required; nothing changed');
    });
    expect(store.records.size).toBe(0);
  });
});
