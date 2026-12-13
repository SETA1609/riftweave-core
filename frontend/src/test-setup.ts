// See test-setup.md.
import { beforeEach } from 'vitest';

beforeEach(() => {
  globalThis.localStorage.clear();
  globalThis.sessionStorage.clear();
});
