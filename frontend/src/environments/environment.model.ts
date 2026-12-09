// See environment.md.

export const LOG_LEVELS = ['debug', 'info', 'warn', 'error'] as const;
export type LogLevel = (typeof LOG_LEVELS)[number];

export const TELEMETRY = { Off: 'off', Local: 'local', Export: 'export' } as const;
export type TelemetryDefault = (typeof TELEMETRY)[keyof typeof TELEMETRY];

/** The Supabase project of the online rooms; the anon key is public by design (row-level security guards the data). */
export type Rooms = { readonly url: string; readonly anonKey: string };

export type Environment = {
  /** null: the core runs in the page as WebAssembly; a base URL otherwise ('' is the same origin). */
  readonly api: string | null;
  /** The dev console `rw` and the dev-only routes. */
  readonly dev: boolean;
  /** Register `ngsw-worker.js`. */
  readonly serviceWorker: boolean;
  /** Shown in the footer; 'dev' in every file, the release tag on Pages through the one remaining define. */
  readonly rulesVersion: string;
  /** null: no online rooms. */
  readonly rooms: Rooms | null;
  /** The default of the player's telemetry setting and the default OTLP/HTTP endpoint; the player's own setting wins. */
  readonly telemetry: { readonly default: TelemetryDefault; readonly endpoint: string | null };
  readonly logLevel: LogLevel;
};
