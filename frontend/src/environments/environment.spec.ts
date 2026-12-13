// The four build environments (FE_S18_02): each one's values against the table of the issue, no local
// value in the Pages build, and no per-flag define left in angular.json.
import { describe, expect, it } from 'vitest';
import angular from '../../angular.json';
import { environment as local } from './environment';
import { environment as container } from './environment.container';
import { environment as localApi } from './environment.local-api';
import { environment as pages } from './environment.pages';
import { LOG_LEVELS, type Environment } from './environment.model';

const LOCAL_ROOMS = { url: 'http://127.0.0.1:54321', anonKey: expect.any(String) };

describe('the environments', () => {
  it('local runs the core in the page with the dev console', () => {
    expect(local).toMatchObject({ api: null, dev: true, serviceWorker: false, rooms: LOCAL_ROOMS, telemetry: { default: 'local', endpoint: 'http://localhost:4318' }, logLevel: 'debug' });
  });

  it('local-api calls the server on the same origin', () => {
    expect(localApi).toMatchObject({ api: '', dev: true, serviceWorker: false, rooms: LOCAL_ROOMS, telemetry: { default: 'local', endpoint: 'http://localhost:4318' }, logLevel: 'debug' });
  });

  it('container calls the server behind nginx, with no dev console and no rooms', () => {
    expect(container).toMatchObject({ api: '', dev: false, serviceWorker: false, rooms: null, telemetry: { default: 'off' }, logLevel: 'info' });
  });

  it('pages runs the core in the page with the service worker', () => {
    expect(pages).toMatchObject({ api: null, dev: false, serviceWorker: true, telemetry: { default: 'off', endpoint: null }, logLevel: 'warn' });
  });

  it('pages carries no local value', () => {
    const text = JSON.stringify(pages);
    expect(text).not.toContain('localhost');
    expect(text).not.toContain('127.0.0.1');
    expect(pages.dev).toBe(false);
    expect(pages.logLevel).not.toBe('debug');
  });

  it('every environment has a known log level and the dev rules version', () => {
    for (const environment of [local, localApi, container, pages] as Environment[]) {
      expect(LOG_LEVELS).toContain(environment.logLevel);
      expect(environment.rulesVersion).toBe('dev');
    }
  });
});

describe('angular.json', () => {
  const project = angular.projects.riftweave.architect.build as { options: { define: Record<string, string> }; configurations: Record<string, { define?: Record<string, string>; fileReplacements?: { replace: string; with: string }[] }>; defaultConfiguration?: string };

  it('defines only the rules version, in the options and in no configuration', () => {
    expect(Object.keys(project.options.define)).toEqual(['RIFTWEAVE_RULES_VERSION']);
    for (const configuration of Object.values(project.configurations)) expect(Object.keys(configuration.define ?? {}).filter((name) => name !== 'RIFTWEAVE_RULES_VERSION')).toEqual([]);
  });

  it('has the four configurations, each swapping the environment file, and local by default', () => {
    expect(Object.keys(project.configurations).sort()).toEqual(['container', 'local', 'local-api', 'pages']);
    expect(project.defaultConfiguration).toBe('local');
    const replaced = (name: string) => project.configurations[name].fileReplacements?.[0]?.with;
    expect(replaced('local-api')).toBe('src/environments/environment.local-api.ts');
    expect(replaced('container')).toBe('src/environments/environment.container.ts');
    expect(replaced('pages')).toBe('src/environments/environment.pages.ts');
  });
});
