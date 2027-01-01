// See webmcp.md.
import { inject, provideExperimentalWebMcpTools, type EnvironmentProviders } from '@angular/core';
import pageTools from '../api/page-tools.json';
import { AgentConfirm, type PlanStep } from './agent-confirm';
import { API, type Session } from './api';
import type { SaveRecord } from './saves';

/** What running a tool needs: the app's transport, and the person. */
export interface ToolHost {
  command(name: string, input: Record<string, unknown>): Promise<Record<string, unknown>>;
  confirm(steps: readonly PlanStep[], signal?: AbortSignal): Promise<boolean>;
  current?(): SaveRecord | null;
  record?(id: string, session: Session): Promise<void>;
}

type ToolName = 'search' | 'execute';

interface PageTool {
  name: ToolName;
  description: string;
  inputSchema: Record<string, unknown>;
  annotations?: {
    readOnlyHint?: boolean;
    untrustedContentHint?: boolean;
    consequentialHint?: boolean;
  };
}

const PAGE_TOOLS = (pageTools as { tools: PageTool[] }).tools;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function inputKeys(name: ToolName): ReadonlySet<string> {
  const definition = PAGE_TOOLS.find((tool) => tool.name === name);
  const properties = definition?.inputSchema['properties'];
  return new Set(isRecord(properties) ? Object.keys(properties) : []);
}

const INPUT_KEYS: Record<ToolName, ReadonlySet<string>> = {
  search: inputKeys('search'),
  execute: inputKeys('execute'),
};

function collectSteps(value: unknown, steps: PlanStep[]): void {
  if (!isRecord(value) || !Array.isArray(value['steps'])) return;
  for (const item of value['steps']) {
    if (!isRecord(item)) continue;
    const id = item['id'];
    const call = item['call'];
    if (typeof id === 'string' && id.length > 0 && typeof call === 'string' && call.length > 0) {
      steps.push({ id, call });
    }
    collectSteps(item, steps);
  }
}

/** Every call step of a plan, those inside groups too, in plan order. */
export function callSteps(plan: unknown): PlanStep[] {
  const steps: PlanStep[] = [];
  collectSteps(plan, steps);
  return steps;
}

function escapePattern(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function mutates(answer: Record<string, unknown>, call: string): boolean {
  const matches = answer['matches'];
  if (!Array.isArray(matches)) return false;
  return matches.some((match) => isRecord(match) && match['mutates'] === true && (match['name'] === undefined || match['name'] === call));
}

async function changingSteps(steps: readonly PlanStep[], host: ToolHost): Promise<PlanStep[]> {
  const mutating = new Set<string>();
  for (const name of new Set(steps.map((step) => step.call))) {
    const answer = await host.command('search', { pattern: `^${escapePattern(name)}$`, detail: 'names' });
    if (mutates(answer, name)) mutating.add(name);
  }
  return steps.filter((step) => mutating.has(step.call));
}

/**
 * Runs `search` or `execute`. A plan with a step whose function changes something waits for the
 * person. A refusal or a failure is answered as `{ error }`, never thrown.
 */
export async function runTool(name: 'search' | 'execute', input: Record<string, unknown>, host: ToolHost, signal?: AbortSignal): Promise<Record<string, unknown>> {
  try {
    if (!isRecord(input)) return { error: 'The input must be an object.' };
    const unexpected = Object.keys(input).filter((key) => !INPUT_KEYS[name].has(key));
    if (unexpected.length > 0) {
      return { error: `Unexpected input field${unexpected.length === 1 ? '' : 's'} for ${name}: ${unexpected.join(', ')}.` };
    }
    if (name === 'execute' && input['dry_run'] !== true) {
      const changing = await changingSteps(callSteps(input), host);
      if (changing.length > 0 && !(await host.confirm(changing))) {
        return { error: 'The plan was cancelled.' };
      }
    }
    return await host.command(name, input);
  } catch (failure) {
    return { error: failure instanceof Error ? failure.message : String(failure) };
  }
}

/** Registers the two page tools; without WebMCP it does nothing. */
export function provideWebMcpTools(): EnvironmentProviders {
  const tools = PAGE_TOOLS.map((definition) => ({
    name: definition.name,
    description: definition.description,
    inputSchema: definition.inputSchema,
    annotations: definition.annotations,
    execute: (args: unknown) => {
      const api = inject(API);
      const confirm = inject(AgentConfirm);
      const host: ToolHost = {
        command: (name, input) => api.command(name, input),
        confirm: (steps) => confirm.ask(steps),
      };
      return runTool(definition.name, isRecord(args) ? args : {}, host);
    },
  }));
  return provideExperimentalWebMcpTools(tools);
}
