// See ../environments/environment.md.
import { InjectionToken, inject } from '@angular/core';
import { LOG_LEVELS, type LogLevel } from '../environments/environment.model';
import { ENVIRONMENT } from './environment';

export type Sink = Readonly<Record<LogLevel, (...parts: unknown[]) => void>>;
export type Logger = Readonly<Record<LogLevel, (...parts: unknown[]) => void>>;

/** A logger that writes a message at or above `level` to the sink, and drops the rest. */
export function createLogger(level: LogLevel, sink: Sink = console): Logger {
  const floor = LOG_LEVELS.indexOf(level);
  const at = (named: LogLevel) => (...parts: unknown[]) => {
    if (LOG_LEVELS.indexOf(named) >= floor) sink[named](...parts);
  };
  return { debug: at('debug'), info: at('info'), warn: at('warn'), error: at('error') };
}

export const LOGGER = new InjectionToken<Logger>('riftweave logger', { providedIn: 'root', factory: () => createLogger(inject(ENVIRONMENT).logLevel) });
