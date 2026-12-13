// The `container` environment (`app-container.sh`, nginx in front of the server); see environment.md.
import { type Environment, TELEMETRY } from './environment.model';

export const environment: Environment = {
  api: '',
  dev: false,
  serviceWorker: false,
  rulesVersion: 'dev',
  rooms: null,
  telemetry: { default: TELEMETRY.Off, endpoint: null },
  logLevel: 'info',
};
