// The app shell (FE_S00_09, docs/backend/app-layout.md) over a fake API and a store in memory: the screens wait
// for the core, a core that fails shows why, a browser without saves still plays, and the footer shows the rules
// version. The readiness of the core is faked with a promise this spec resolves or rejects.
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { describe, expect, it, vi } from 'vitest';
import { API } from './api';
import { App } from './app';
import { routes } from './app.routes';
import { SAVE_STORE, memoryStore } from './saves';

function deferred() {
  let resolve!: () => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<void>((done, fail) => {
    resolve = done;
    reject = fail;
  });
  return { promise, resolve, reject };
}

function setup(ready: Promise<void> | undefined, store = memoryStore()) {
  TestBed.configureTestingModule({ providers: [provideRouter(routes), { provide: SAVE_STORE, useValue: store }, { provide: API, useValue: { ready } }] });
  const fixture = TestBed.createComponent(App);
  const element = fixture.nativeElement as HTMLElement;
  fixture.detectChanges();
  return { fixture, element };
}

const STARTING = 'Starting the rules engine';
const FAILED = 'The rules engine did not start:';

describe('the app shell (FE_S00_09)', () => {
  it('shows the starting alert and no screen while the core starts, with the footer', () => {
    const core = deferred();
    const { fixture, element } = setup(core.promise);
    expect(element.textContent).toContain(STARTING);
    expect(element.querySelector('router-outlet')).toBeNull();
    expect(element.querySelector('footer')!.textContent!.trim()).toBe('Rules dev');
    expect(fixture.componentInstance.state()).toBe('starting');
  });

  it('shows the router outlet, and the screen of its route, once the core is ready', async () => {
    const core = deferred();
    const { fixture, element } = setup(core.promise);
    core.resolve();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.querySelector('router-outlet')).not.toBeNull();
    });
    expect(element.textContent).not.toContain(STARTING);
    expect(element.textContent).not.toContain(FAILED);
    expect(fixture.componentInstance.state()).toBe('ready');
    await TestBed.inject(Router).navigateByUrl('/');
    fixture.detectChanges();
    expect(element.querySelector('rw-menu-grid')).not.toBeNull();
  });

  it('shows the failure alert with the reason when the core fails, and no screen', async () => {
    const core = deferred();
    const { fixture, element } = setup(core.promise);
    core.reject(new Error('the core module is missing'));
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('The rules engine did not start: the core module is missing');
    });
    expect(element.textContent).not.toContain(STARTING);
    expect(element.querySelector('router-outlet')).toBeNull();
    expect(fixture.componentInstance.state()).toBe('failed');
    expect(fixture.componentInstance.failure()).toBe('the core module is missing');
  });

  it('gives the reason of a failure that is not an Error as its text', async () => {
    const core = deferred();
    const { fixture, element } = setup(core.promise);
    core.reject('plain refusal');
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.textContent).toContain('The rules engine did not start: plain refusal');
    });
  });

  it('shows the screens at once when the transport has no readiness to wait for', async () => {
    const { fixture, element } = setup(undefined);
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.querySelector('router-outlet')).not.toBeNull();
    });
    expect(element.textContent).not.toContain(STARTING);
  });

  it('still shows the screens, unsaved, when the saves cannot be read', async () => {
    const store = memoryStore();
    store.list = async () => {
      throw new Error('no IndexedDB here');
    };
    const { fixture, element } = setup(Promise.resolve(), store);
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element.querySelector('router-outlet')).not.toBeNull();
    });
    expect(element.textContent).not.toContain(FAILED);
  });

  it('shows the rules version in the footer', () => {
    const core = deferred();
    const { fixture, element } = setup(core.promise);
    expect(fixture.componentInstance.rulesVersion).toBe('dev');
    expect(element.querySelector('footer')!.textContent).toContain('Rules dev');
  });
});
