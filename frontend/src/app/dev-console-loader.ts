// See ../environments/environment.md.
import { type Injector } from '@angular/core';

/** Loads the dev console `rw` (APP-48). The container and Pages builds swap this file for dev-console-loader.off.ts. */
export function loadDevConsole(injector: Injector): void {
  void import('./dev-console').then(({ installDevConsole }) => installDevConsole(injector));
}
