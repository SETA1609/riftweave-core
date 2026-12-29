import { provideServiceWorker } from '@angular/service-worker';
import { bootstrapApplication } from '@angular/platform-browser';
import { TitleStrategy, provideRouter, withComponentInputBinding, withHashLocation } from '@angular/router';
import { App } from './app/app';
import { routes } from './app/app.routes';
import { loadDevConsole } from './app/dev-console-loader';
import { TranslatedTitle } from './app/i18n';
import { createLogger } from './app/logger';
import { provideWebMcpTools } from './app/webmcp';
import { environment } from './environments/environment';

bootstrapApplication(App, {
  providers: [provideRouter(routes, withComponentInputBinding(), withHashLocation()), { provide: TitleStrategy, useClass: TranslatedTitle }, provideServiceWorker('ngsw-worker.js', { enabled: environment.serviceWorker, registrationStrategy: 'registerImmediately' }), provideWebMcpTools()],
})
  // Not isDevMode(): the serve configurations build optimized, so Angular's dev mode is off there too.
  .then((app) => loadDevConsole(app.injector))
  .catch((error: unknown) => createLogger(environment.logLevel).error(error));
