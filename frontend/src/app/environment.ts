// See ../environments/environment.md.
import { InjectionToken } from '@angular/core';
import { environment } from '../environments/environment';
import type { Environment } from '../environments/environment.model';

/** The build's environment: `angular.json` swaps the file this imports (`fileReplacements`). */
export const ENVIRONMENT = new InjectionToken<Environment>('riftweave environment', { providedIn: 'root', factory: () => environment });
