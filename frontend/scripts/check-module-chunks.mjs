// Fails when a module's screen parts are in the main bundle (FE_S22_11, docs/backend/frontend.md#modules-load-on-demand).
// Run after `ng build`: node scripts/check-module-chunks.mjs [dist/<project>/browser]
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

/** A word only a module's own template holds, and the module it belongs to. */
const MODULE_MARKERS = { wuxing: 'wuxing.actor_phase' };

const directory = process.argv[2] ?? 'dist/riftweave/browser';
const scripts = readdirSync(directory).filter((name) => name.endsWith('.js'));
const main = readFileSync(join(directory, scripts.find((name) => name.startsWith('main')) ?? 'main.js'), 'utf8');
let failed = false;
for (const [module, marker] of Object.entries(MODULE_MARKERS)) {
  const chunks = scripts.filter((name) => readFileSync(join(directory, name), 'utf8').includes(marker));
  if (chunks.length === 0 || chunks.includes(scripts.find((name) => name.startsWith('main')) ?? 'main.js') || main.includes(marker)) {
    console.error(`${module}: its parts are ${chunks.length === 0 ? 'in no chunk' : `in ${chunks.join(', ')}, the main bundle among them`}`);
    failed = true;
  } else {
    console.log(`${module}: its parts are in ${chunks.join(', ')}, not in the main bundle`);
  }
}
process.exit(failed ? 1 : 0);
