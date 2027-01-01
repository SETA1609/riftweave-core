// See webmcp.md.
import { inject, provideExperimentalWebMcpTools, type EnvironmentProviders } from '@angular/core';
import pageTools from '../api/page-tools.json';
import { AgentConfirm, type PlanStep } from './agent-confirm';
import { API, type Session } from './api';
import { Saves, type SaveRecord } from './saves';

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

interface CallEntry {
  id: string;
  call: string;
  node: Record<string, unknown>;
  input: unknown;
}

interface BoundStep {
  entry: CallEntry;
  command: string;
}

const STEPS = 'steps';
const ID = 'id';
const CALL = 'call';
const INPUT = 'input';
const NAME = 'name';
const MATCHES = 'matches';
const MUTATES = 'mutates';
const SUMMARY = 'summary';
const SESSION = 'session';
const OPERATION = 'operation';
const STEP = 'step';
const COMMAND = 'command';
const AS = 'as';
const START = 'start';
const LOG_FILTER = 'log_filter';
const STATUS = 'status';
const RESULT = 'result';
const DRY_RUN = 'dry_run';
const REF = '$ref';
const SEARCH = 'search';
const EXECUTE = 'execute';
const OPERATION_STEP = 'step';
const STATUS_DONE = 'done';
const RESULT_SESSION = '.result.session';
const SESSION_INPUT_FIELDS: ReadonlySet<string> = new Set([OPERATION, START, SESSION, STEP, LOG_FILTER]);
const SESSION_STEP_FIELDS: ReadonlySet<string> = new Set([COMMAND, INPUT, AS]);
const STEP_KIND = { Pure: 'pure', Bound: 'bound', Invalid: 'invalid' } as const;
const SESSION_SEARCH_NOTE = 'A step with operation "step" and no session advances the current save; a supplied session stays a calculation.';
const CANCELLED = 'The request was cancelled.';
const PLAN_CANCELLED = 'The plan was cancelled.';
const NO_SAVE = 'There is no current save to step.';
const STALE_SAVE = 'The current save changed before the step could run.';
const NO_RECORDER = 'There is no recorder for the current save.';
const BUSY_SAVE = 'The current save is already being changed.';
const NO_STEP = 'A session step on the current save needs a concrete step command.';
const IN_FLIGHT = new Set<string>();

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

function collectEntries(value: unknown, entries: CallEntry[]): void {
  if (!isRecord(value) || !Array.isArray(value[STEPS])) return;
  for (const item of value[STEPS]) {
    if (!isRecord(item)) continue;
    const id = item[ID];
    const call = item[CALL];
    if (typeof id === 'string' && id.length > 0 && typeof call === 'string' && call.length > 0) {
      entries.push({ id, call, node: item, input: item[INPUT] });
    }
    collectEntries(item, entries);
  }
}

function callEntries(plan: unknown): CallEntry[] {
  const entries: CallEntry[] = [];
  collectEntries(plan, entries);
  return entries;
}

/** Every call step of a plan, those inside groups too, in plan order. */
export function callSteps(plan: unknown): PlanStep[] {
  return callEntries(plan).map(({ id, call }) => ({ id, call }));
}

function escapePattern(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function mutates(answer: Record<string, unknown>, call: string): boolean {
  const matches = answer[MATCHES];
  if (!Array.isArray(matches)) return false;
  return matches.some((match) => isRecord(match) && match[MUTATES] === true && (match[NAME] === undefined || match[NAME] === call));
}

function unexpectedKey(value: Record<string, unknown>, allowed: ReadonlySet<string>): string | null {
  for (const key of Object.keys(value)) {
    if (!allowed.has(key)) return key;
  }
  return null;
}

type SessionStepKind =
  | { kind: typeof STEP_KIND.Pure }
  | { kind: typeof STEP_KIND.Bound; command: string }
  | { kind: typeof STEP_KIND.Invalid; error: string };

function classifySessionStep(input: unknown): SessionStepKind {
  if (!isRecord(input)) return { kind: STEP_KIND.Pure };
  const inputKey = unexpectedKey(input, SESSION_INPUT_FIELDS);
  if (inputKey !== null) {
    return { kind: STEP_KIND.Invalid, error: `A session call uses the invalid field "${inputKey}".` };
  }
  const operation = input[OPERATION];
  if (typeof operation === 'string' && operation !== OPERATION_STEP && operation.toLowerCase() === OPERATION_STEP) {
    return { kind: STEP_KIND.Invalid, error: `The session operation must be "${OPERATION_STEP}".` };
  }
  if (operation !== OPERATION_STEP || Object.hasOwn(input, SESSION)) return { kind: STEP_KIND.Pure };
  const step = input[STEP];
  if (!isRecord(step)) return { kind: STEP_KIND.Invalid, error: NO_STEP };
  const stepKey = unexpectedKey(step, SESSION_STEP_FIELDS);
  if (stepKey !== null) {
    return { kind: STEP_KIND.Invalid, error: `A session step uses the invalid field "${stepKey}".` };
  }
  const command = step[COMMAND];
  if (typeof command !== 'string' || command.trim().length === 0) {
    return { kind: STEP_KIND.Invalid, error: NO_STEP };
  }
  return { kind: STEP_KIND.Bound, command };
}

function analyzeBoundSteps(entries: readonly CallEntry[]): { bound: BoundStep[]; invalid?: string } {
  const bound: BoundStep[] = [];
  for (const entry of entries) {
    if (entry.call !== SESSION) continue;
    const kind = classifySessionStep(entry.input);
    switch (kind.kind) {
      case STEP_KIND.Invalid:
        return { bound: [], invalid: kind.error };
      case STEP_KIND.Bound:
        bound.push({ entry, command: kind.command });
        break;
      case STEP_KIND.Pure:
        break;
    }
  }
  return { bound };
}

function requireCurrent(snapshot: SaveRecord, host: ToolHost, signal?: AbortSignal): void {
  if (signal?.aborted) throw new Error(CANCELLED);
  if ((host.current?.() ?? null) !== snapshot) throw new Error(STALE_SAVE);
}

function bindPlan(bound: readonly BoundStep[], snapshot: SaveRecord): void {
  let previous: string | undefined;
  for (const binding of bound) {
    if (!isRecord(binding.entry.input)) continue;
    const session = previous === undefined ? structuredClone(snapshot.session) : { [REF]: `${previous}${RESULT_SESSION}` };
    binding.entry.node[INPUT] = { ...binding.entry.input, [SESSION]: session };
    previous = binding.entry.id;
  }
}

function lastBoundSession(answer: Record<string, unknown>, bound: readonly BoundStep[]): Session | null {
  const steps = answer[STEPS];
  if (!isRecord(steps)) return null;
  let last: Session | null = null;
  for (const binding of bound) {
    const outcome = steps[binding.entry.id];
    if (!isRecord(outcome) || outcome[STATUS] !== STATUS_DONE) continue;
    const result = outcome[RESULT];
    if (!isRecord(result)) continue;
    const session = result[SESSION];
    if (!isRecord(session)) continue;
    last = session as unknown as Session;
  }
  return last;
}

function describeSearchAnswer(answer: Record<string, unknown>): Record<string, unknown> {
  const matches = answer[MATCHES];
  if (!Array.isArray(matches)) return answer;
  let changed = false;
  const described = matches.map((match) => {
    if (!isRecord(match) || match[NAME] !== SESSION) return match;
    changed = true;
    const summary = typeof match[SUMMARY] === 'string' ? match[SUMMARY] : '';
    const nextSummary = summary.length === 0 ? SESSION_SEARCH_NOTE : `${summary} ${SESSION_SEARCH_NOTE}`;
    return { ...match, [MUTATES]: true, [SUMMARY]: nextSummary };
  });
  return changed ? { ...answer, [MATCHES]: described } : answer;
}

async function changingSteps(
  entries: readonly CallEntry[],
  bound: readonly BoundStep[],
  saveName: string | undefined,
  host: ToolHost,
  signal?: AbortSignal,
): Promise<PlanStep[]> {
  const names = new Set<string>();
  for (const entry of entries) {
    if (entry.call !== SESSION) names.add(entry.call);
  }
  const mutating = new Set<string>();
  for (const name of names) {
    if (signal?.aborted) throw new Error(CANCELLED);
    const answer = await host.command(SEARCH, { pattern: `^${escapePattern(name)}$`, detail: 'names' });
    if (signal?.aborted) throw new Error(CANCELLED);
    if (mutates(answer, name)) mutating.add(name);
  }
  const changing: PlanStep[] = [];
  let nextBound = 0;
  for (const entry of entries) {
    const binding = bound[nextBound];
    if (binding !== undefined && binding.entry === entry) {
      changing.push({ id: entry.id, call: entry.call, command: binding.command, saveName });
      nextBound++;
      continue;
    }
    if (entry.call !== SESSION && mutating.has(entry.call)) {
      changing.push({ id: entry.id, call: entry.call });
    }
  }
  return changing;
}

async function runBoundPlan(
  plan: Record<string, unknown>,
  bound: readonly BoundStep[],
  snapshot: SaveRecord,
  host: ToolHost,
  signal?: AbortSignal,
): Promise<Record<string, unknown>> {
  if (IN_FLIGHT.has(snapshot.id)) throw new Error(BUSY_SAVE);
  IN_FLIGHT.add(snapshot.id);
  try {
    requireCurrent(snapshot, host, signal);
    bindPlan(bound, snapshot);
    const answer = await host.command(EXECUTE, plan);
    requireCurrent(snapshot, host, signal);
    const session = lastBoundSession(answer, bound);
    if (session !== null && host.record !== undefined) {
      await host.record(snapshot.id, session);
    }
    return answer;
  } finally {
    IN_FLIGHT.delete(snapshot.id);
  }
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
    if (signal?.aborted) return { error: CANCELLED };
    if (name === SEARCH) {
      const answer = await host.command(SEARCH, input);
      if (signal?.aborted) return { error: CANCELLED };
      return describeSearchAnswer(answer);
    }
    if (input[DRY_RUN] === true) {
      const answer = await host.command(EXECUTE, input);
      return signal?.aborted ? { error: CANCELLED } : answer;
    }
    const plan = structuredClone(input);
    const entries = callEntries(plan);
    const analysis = analyzeBoundSteps(entries);
    if (analysis.invalid !== undefined) return { error: analysis.invalid };
    const bound = analysis.bound;
    let save: SaveRecord | null = null;
    if (bound.length > 0) {
      if (host.record === undefined) return { error: NO_RECORDER };
      save = host.current?.() ?? null;
      if (save === null) return { error: NO_SAVE };
    }
    const changing = await changingSteps(entries, bound, save?.name, host, signal);
    if (signal?.aborted) return { error: CANCELLED };
    if (changing.length > 0) {
      const run = signal === undefined ? await host.confirm(changing) : await host.confirm(changing, signal);
      if (signal?.aborted) return { error: CANCELLED };
      if (!run) return { error: PLAN_CANCELLED };
    }
    if (signal?.aborted) return { error: CANCELLED };
    if (save === null) return await host.command(EXECUTE, plan);
    if ((host.current?.() ?? null) !== save) return { error: STALE_SAVE };
    return await runBoundPlan(plan, bound, save, host, signal);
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
    execute: (args: unknown, client?: { signal?: AbortSignal }) => {
      const api = inject(API);
      const confirm = inject(AgentConfirm);
      const saves = inject(Saves);
      const host: ToolHost = {
        command: (name, input) => api.command(name, input),
        confirm: (steps, signal) => confirm.ask(steps, signal),
        current: () => saves.current(),
        record: (id, session) => saves.record(id, session),
      };
      return runTool(definition.name, isRecord(args) ? args : {}, host, client?.signal);
    },
  }));
  return provideExperimentalWebMcpTools(tools);
}
