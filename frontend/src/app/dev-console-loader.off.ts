// See ../environments/environment.md. The container and Pages builds: no dev console, and nothing imports it.
import { type Injector } from '@angular/core';

export function loadDevConsole(_injector: Injector): void {}
