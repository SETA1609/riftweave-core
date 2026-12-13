// The `pages` environment (GitHub Pages): no local value belongs here; see environment.md.
import { type Environment, TELEMETRY } from './environment.model';

export const environment: Environment = {
  api: null,
  dev: false,
  serviceWorker: true,
  rulesVersion: 'dev',
  // The hosted project's values come from repository variables (OPS_S18_03).
  rooms: null,
  telemetry: { default: TELEMETRY.Off, endpoint: null },
  logLevel: 'warn',
};
