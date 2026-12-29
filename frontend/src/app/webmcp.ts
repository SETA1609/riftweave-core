// See webmcp.md.
import { type EnvironmentProviders, makeEnvironmentProviders } from '@angular/core';
import type { PlanStep } from './agent-confirm';

/** What running a tool needs: the app's transport, and the person. */
export interface ToolHost {
  command(name: string, input: Record<string, unknown>): Promise<Record<string, unknown>>;
  confirm(steps: readonly PlanStep[]): Promise<boolean>;
}

/** Every call step of a plan, those inside groups too, in plan order. */
export function callSteps(plan: unknown): PlanStep[] {
  throw new Error(`not implemented: ${typeof plan}`);
}

/**
 * Runs `search` or `execute`. A plan with a step whose function changes something waits for the
 * person. A refusal or a failure is answered as `{ error }`, never thrown.
 */
export function runTool(name: 'search' | 'execute', input: Record<string, unknown>, host: ToolHost): Promise<Record<string, unknown>> {
  throw new Error(`not implemented: ${name} ${Object.keys(input).length} ${typeof host}`);
}

/** Registers the two page tools; without WebMCP it does nothing. */
export function provideWebMcpTools(): EnvironmentProviders {
  return makeEnvironmentProviders([]);
}
