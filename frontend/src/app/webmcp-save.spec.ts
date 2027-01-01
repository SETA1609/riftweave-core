import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { AgentConfirm, type PlanStep } from './agent-confirm';
import type { Session } from './api';
import type { SaveRecord } from './saves';
import { runTool } from './webmcp';

const rest = { command: 'rest', input: { occasion: 'short_rest' } };
const recover = { id: 'recover', call: 'session', input: { operation: 'step', step: rest } };
const plan = { steps: [recover] };
const actor = { xp: 0 } as Session['actor'];
const session: Session = { ruleset: { modules: [] }, start: actor, actor, log: [] };
const save: SaveRecord = { id: 'first', name: 'Mira', rules_version: '1', last_played: '', last_backup: null, session };
const updated = { ...session, log: [rest] } as unknown as Session;
const result = { status: 'done', result: { session: updated } };
const ok = { steps: { recover: result } };
type Json = Record<string, unknown>;

function tools(execute: (sent: Json) => Json | Promise<Json> = () => ok) {
  const command = vi.fn(async (name: string, input: Json): Promise<Json> => name === 'search'
    ? { matches: [{ name: 'session', mutates: false, summary: 'Session' }] } : execute(input));
  return {
    command, current: vi.fn((): SaveRecord | null => save),
    record: vi.fn(async (_id: string, _session: Session) => {}),
    confirm: vi.fn(async (_steps: readonly PlanStep[], _signal?: AbortSignal) => true),
  };
}

describe('WebMCP steps on the current save', () => {
  it('binds a snapshot only after approval and records the core answer before returning', async () => {
    const host = tools();
    host.confirm.mockImplementation(async () => {
      expect(host.command.mock.calls.some(([name]) => name === 'execute')).toBe(false);
      return true;
    });
    expect(await runTool('execute', plan, host)).toEqual(ok);
    expect(host.confirm.mock.calls[0][0]).toEqual([{ id: 'recover', call: 'session', command: 'rest', saveName: 'Mira' }]);
    expect(host.command).toHaveBeenCalledWith('execute', { steps: [{ ...recover, input: { ...recover.input, session } }] });
    expect(host.record).toHaveBeenCalledExactlyOnceWith('first', updated);
    expect(recover.input).not.toHaveProperty('session');
  });

  it('chains nested saved steps through core references and writes the final session once', async () => {
    const second = { ...recover, id: 'again' };
    const last = { ...updated, log: [...updated.log, ...updated.log] };
    const host = tools(() => ({ steps: { recover: result, again: { status: 'done', result: { session: last } } } }));
    const group = { id: 'both', mode: 'parallel', steps: [recover, second] };
    await runTool('execute', { steps: [group] }, host);
    expect(host.confirm.mock.calls[0][0].map((step) => step.id)).toEqual(['recover', 'again']);
    expect(host.command).toHaveBeenCalledWith('execute', { steps: [{ ...group, steps: [
      { ...recover, input: { ...recover.input, session } },
      { ...second, input: { ...second.input, session: { $ref: 'recover.result.session' } } },
    ] }] });
    expect(host.record).toHaveBeenCalledExactlyOnceWith(save.id, last);
  });

  it('refuses a missing save without running, and leaves dry runs and explicit sessions alone', async () => {
    const host = tools();
    host.current.mockReturnValue(null);
    const dry = { ...plan, dry_run: true };
    const explicit = { steps: [{ ...recover, input: { ...recover.input, session } }] };
    for (const input of [dry, explicit]) {
      await runTool('execute', input, host);
      expect(host.command).toHaveBeenCalledWith('execute', input);
    }
    host.command.mockClear();
    expect(await runTool('execute', plan, host)).toHaveProperty('error');
    expect(host.command.mock.calls.some(([name]) => name === 'execute')).toBe(false);
    expect(host.confirm).not.toHaveBeenCalled();
    expect(host.record).not.toHaveBeenCalled();
  });

  it('confirms but never writes a refused step', async () => {
    const refused = { steps: { recover: { status: 'failed', error: 'bad input' } } };
    const host = tools(() => refused);
    expect(await runTool('execute', plan, host)).toEqual(refused);
    expect(host.confirm).toHaveBeenCalledOnce();
    expect(host.record).not.toHaveBeenCalled();
  });

  it('does not execute after the player changes saves during confirmation', async () => {
    const host = tools();
    host.confirm.mockImplementation(async () => {
      host.current.mockReturnValue({ ...save, id: 'other' });
      return true;
    });
    expect(await runTool('execute', plan, host)).toHaveProperty('error');
    expect(host.command.mock.calls.some(([name]) => name === 'execute')).toBe(false);
    expect(host.record).not.toHaveBeenCalled();
  });

  it('drops the result if the same save advanced during execution', async () => {
    const host = tools(() => {
      host.current.mockReturnValue({ ...save, session: updated });
      return ok;
    });
    expect(await runTool('execute', plan, host)).toHaveProperty('error');
    expect(host.record).not.toHaveBeenCalled();
  });

  it('does not record a late answer after cancellation', async () => {
    const controller = new AbortController();
    const host = tools(() => { controller.abort(); return ok; });
    expect(await runTool('execute', plan, host, controller.signal)).toHaveProperty('error');
    expect(host.record).not.toHaveBeenCalled();
  });

  it('cancelling one queued plan leaves the visible question intact', async () => {
    const queue = TestBed.inject(AgentConfirm);
    const controller = new AbortController();
    const first = queue.ask([recover]);
    const second = queue.ask([{ ...recover, id: 'other' }], controller.signal);
    controller.abort();
    expect(queue.pending()?.[0].id).toBe('recover');
    queue.answer(true);
    expect(queue.pending()).toBeNull();
    expect(await Promise.all([first, second])).toEqual([true, false]);
  });
});
