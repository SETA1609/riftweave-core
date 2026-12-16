// The saved games screen (FE_S00_09, docs/backend/frontend.md#saves) over a store in memory and a fake API:
// each save lists with its step count, an empty list says so, resume makes a save current, delete removes
// it, a save is stale without a backup or after seven days, and an opened file is replayed and reported:
// the same character, an edited file, a file from other rules, or a file that is not JSON.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { API, type Session } from './api';
import { SAVE_STORE, Saves, memoryStore, type SaveRecord } from './saves';
import { SavedGames } from './saved-games';

const DAY = 24 * 60 * 60 * 1000;
const actor = { xp: 0 } as unknown as Session['actor'];
function session(steps = 0, version = '0.1.0'): Session {
  return { rules_version: version, ruleset: { modules: [] }, start: actor, log: Array.from({ length: steps }, () => ({ command: 'rest', input: {} })), actor } as unknown as Session;
}

let replayMatches = true;
let replayVersion = '0.1.0';
const fakeApi = {
  replay: async (saved: Session) => ({ session: { ...saved, rules_version: replayVersion }, matches: replayMatches }),
};

beforeEach(() => {
  replayMatches = true;
  replayVersion = '0.1.0';
});

function setup() {
  const store = memoryStore();
  TestBed.configureTestingModule({ providers: [{ provide: API, useValue: fakeApi }, { provide: SAVE_STORE, useValue: store }] });
  const saves = TestBed.inject(Saves);
  const fixture = TestBed.createComponent(SavedGames);
  const element = fixture.nativeElement as HTMLElement;
  fixture.detectChanges();
  return { store, saves, fixture, element, screen: fixture.componentInstance };
}

/** The table row of a save, by its name. */
function rowOf(element: HTMLElement, name: string): HTMLTableRowElement | undefined {
  return Array.from(element.querySelectorAll<HTMLTableRowElement>('tbody tr')).find((row) => row.textContent!.includes(name));
}

function button(row: Element, label: string): HTMLButtonElement {
  return Array.from(row.querySelectorAll<HTMLButtonElement>('button')).find((item) => item.textContent!.trim() === label)!;
}

/** The file input of the screen, given a file as if the person had picked it. */
function choose(element: HTMLElement, file: File): void {
  const input = element.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(input, 'files', { configurable: true, value: [file] });
  input.dispatchEvent(new Event('change'));
}

function backupFile(name: string, text: string): File {
  return new File([text], name, { type: 'application/json' });
}

describe('the saved games (FE_S00_09)', () => {
  it('list each save with its step count', async () => {
    const { saves, fixture, element } = setup();
    await saves.begin('Mara', session(3));
    await saves.begin('Bram', session(1));
    fixture.detectChanges();
    expect(rowOf(element, 'Mara')!.textContent).toContain('(3 steps)');
    expect(rowOf(element, 'Bram')!.textContent).toContain('(1 steps)');
    expect(element.querySelectorAll('tbody tr')).toHaveLength(2);
  });

  it('counts a list entry by its log when the entry carries no step count', () => {
    const { saves, fixture, element } = setup();
    const loose: SaveRecord = { id: 'loose', name: 'Loose', rules_version: '0.1.0', last_played: new Date().toISOString(), last_backup: null, session: session(2) };
    saves.list.set([loose]);
    fixture.detectChanges();
    expect(rowOf(element, 'Loose')!.textContent).toContain('(2 steps)');
  });

  it('say there are none when the list is empty', () => {
    const { element } = setup();
    expect(element.textContent).toContain('No saved games yet.');
    expect(element.querySelector('table')).toBeNull();
  });

  it('make a save current when it is resumed', async () => {
    const { saves, fixture, element } = setup();
    await saves.begin('Older', session(1));
    await saves.begin('Newer', session(2));
    expect(saves.current()?.name).toBe('Newer');
    fixture.detectChanges();
    button(rowOf(element, 'Older')!, 'Resume').click();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(saves.current()?.name).toBe('Older');
      expect(rowOf(element, 'Older')!.classList).toContain('current');
    });
  });

  it('remove a save when it is deleted and the question is answered yes', async () => {
    const { store, saves, fixture, element } = setup();
    await saves.begin('Older', session(1));
    await saves.begin('Newer', session(2));
    fixture.detectChanges();
    button(rowOf(element, 'Older')!, 'Delete').click();
    fixture.detectChanges();
    button(rowOf(element, 'Older')!, 'Yes, delete').click();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(rowOf(element, 'Older')).toBeUndefined();
    });
    expect(store.records.size).toBe(1);
    expect(rowOf(element, 'Newer')).toBeDefined();
  });

  it('ask before a delete, naming the save and its steps, and remove nothing yet (FE_S08_44)', async () => {
    const { store, saves, fixture, element } = setup();
    await saves.begin('Older', session(1));
    await saves.begin('Newer', session(2));
    fixture.detectChanges();
    button(rowOf(element, 'Newer')!, 'Delete').click();
    fixture.detectChanges();
    const row = rowOf(element, 'Newer')!;
    expect(row.textContent).toContain('Delete Newer and its 2 steps?');
    expect(button(row, 'Yes, delete')).toBeDefined();
    expect(store.records.size).toBe(2);
  });

  it('ask about one save at a time (FE_S08_44)', async () => {
    const { saves, fixture, element, screen } = setup();
    await saves.begin('Older', session(1));
    await saves.begin('Newer', session(2));
    fixture.detectChanges();
    button(rowOf(element, 'Older')!, 'Delete').click();
    fixture.detectChanges();
    button(rowOf(element, 'Newer')!, 'Delete').click();
    fixture.detectChanges();
    expect(rowOf(element, 'Older')!.textContent).not.toContain('Yes, delete');
    expect(rowOf(element, 'Newer')!.textContent).toContain('Yes, delete');
    expect(screen.confirming()).toBe(saves.list().find((record) => record.name === 'Newer')!.id);
  });

  it('keep the save when the question is cancelled (FE_S08_44)', async () => {
    const { store, saves, fixture, element, screen } = setup();
    await saves.begin('Older', session(1));
    fixture.detectChanges();
    button(rowOf(element, 'Older')!, 'Delete').click();
    fixture.detectChanges();
    button(rowOf(element, 'Older')!, 'Cancel').click();
    fixture.detectChanges();
    expect(screen.confirming()).toBeNull();
    expect(rowOf(element, 'Older')!.textContent).not.toContain('Yes, delete');
    expect(store.records.size).toBe(1);
  });

  it('call a save stale without a backup, or with one older than seven days, and not with a recent one', () => {
    const { screen } = setup();
    expect(screen.stale({ last_backup: null } as SaveRecord)).toBe(true);
    expect(screen.stale({ last_backup: new Date(Date.now() - 6 * DAY).toISOString() } as SaveRecord)).toBe(false);
    expect(screen.stale({ last_backup: new Date(Date.now() - 7 * DAY - 60 * 60 * 1000).toISOString() } as SaveRecord)).toBe(true);
    expect(screen.stale({ last_backup: new Date().toISOString() } as SaveRecord)).toBe(false);
  });

  it('ask for a backup in the row until the save is backed up', async () => {
    const { saves, fixture, element } = setup();
    const record = await saves.begin('Mara', session(1));
    fixture.detectChanges();
    expect(rowOf(element, 'Mara')!.textContent).toContain('back it up');
    await saves.backup(record.id);
    fixture.detectChanges();
    expect(rowOf(element, 'Mara')!.textContent).not.toContain('back it up');
  });

  it('show the same-character message for a file that replays, and keep the replayed game as a save', async () => {
    const { store, saves, fixture, element } = setup();
    choose(element, backupFile('mara.riftweave.json', JSON.stringify(session(2))));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('The file replays to the same character.');
    });
    expect(store.records.size).toBe(0);
    button(element, 'Keep the replayed game').click();
    await vi.waitFor(() => {
      expect(store.records.size).toBe(1);
      expect(saves.current()?.name).toBe('mara');
    });
    const [kept] = [...store.records.values()];
    expect(kept.session.log).toHaveLength(2);
    expect(saves.current()?.id).toBe(kept.id);
  });

  it('flag an edited file, and keep the saved character when asked', async () => {
    const { store, saves, fixture, element } = setup();
    replayMatches = false;
    choose(element, backupFile('edited.riftweave.json', JSON.stringify(session(2))));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('This file does not replay to the character it holds');
    });
    expect(element.textContent).not.toContain('replays to the same character');
    button(element, 'Keep the saved character').click();
    await vi.waitFor(() => {
      expect(store.records.size).toBe(1);
      expect(saves.current()?.name).toBe('edited');
    });
    expect([...store.records.values()][0].name).toBe('edited');
  });

  it('say a file from other rules, and that its replay gives the same character', async () => {
    const { fixture, element } = setup();
    choose(element, backupFile('old.riftweave.json', JSON.stringify(session(2, '0.0.1'))));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('This save was made with rules 0.0.1 and was replayed under rules 0.1.0; the result is the same.');
    });
  });

  it('say a file from other rules whose replay gives a different character', async () => {
    const { fixture, element } = setup();
    replayMatches = false;
    choose(element, backupFile('old.riftweave.json', JSON.stringify(session(2, '0.0.1'))));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('the replay gives a different character.');
    });
  });

  it('show an error for a file that is not JSON, and for JSON that is not a save', async () => {
    const { fixture, element } = setup();
    choose(element, backupFile('notes.txt', 'not json'));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('notes.txt is not JSON');
    });
    choose(element, backupFile('notes.json', '{"hello": 1}'));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('is not a Riftweave save');
    });
    expect(element.textContent).not.toContain('notes.txt is not JSON');
  });

  it('open a file dropped on the drop zone', async () => {
    const { fixture, element } = setup();
    const drop = new Event('drop', { cancelable: true });
    Object.defineProperty(drop, 'dataTransfer', { value: { files: [backupFile('dropped.riftweave.json', JSON.stringify(session(1)))] } });
    element.querySelector('.drop')!.dispatchEvent(drop);
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('The file replays to the same character.');
    });
  });
});
