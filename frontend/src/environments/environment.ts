// The `local` environment (`ng serve`, the core in the page); see environment.md.
import { type Environment, TELEMETRY } from './environment.model';

export const environment: Environment = {
  api: null,
  dev: true,
  serviceWorker: false,
  rulesVersion: 'dev',
  // The local Supabase's anon key is printed by `supabase status`; replace this placeholder with it.
  rooms: { url: 'http://127.0.0.1:54321', anonKey: 'local-anon-key' },
  telemetry: { default: TELEMETRY.Local, endpoint: 'http://localhost:4318' },
  logLevel: 'debug',
};
