import { describe, expect, it, vi } from 'vitest';
import { runTool } from './webmcp';

function host() {
  const command = vi.fn(async (name: string): Promise<Record<string, unknown>> =>
    name === 'search' ? { matches: [{ name: 'dev', mutates: true }] } : { waves: [] });
  return { command, confirm: vi.fn(async () => false) };
}
const ran = (tools: ReturnType<typeof host>) => tools.command.mock.calls.some(([name]) => name === 'execute');
const steps = [{ id: 'a', call: 'dev' }];

describe('runTool keys the core would read in another case', () => {
  for (const [label, input] of Object.entries({
    'Steps': { Steps: steps },
    'STEPS beside a harmless steps': { steps: [{ id: 'b', call: 'x' }], STEPS: steps },
    'Dry_run over dry_run': { steps, dry_run: true, Dry_run: false },
    'an unknown field': { steps, confirmed: true },
  })) {
    it(`never runs a changing plan unasked: ${label}`, async () => {
      const tools = host();
      await runTool('execute', input, tools);
      expect(ran(tools)).toBe(false);
    });
  }
});
