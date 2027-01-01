import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { AgentConfirm } from './agent-confirm';
import { callSteps, runTool, type ToolHost } from './webmcp';

/** A host whose core marks `dev` as changing something, as the registry does. */
function host(run = true) {
  const command = vi.fn(async (name: string, input: Record<string, unknown>): Promise<Record<string, unknown>> => {
    if (name === 'search') {
      const found = String(input['pattern']).includes('dev') ? 'dev' : 'derived';
      return { count: 1, matches: [{ name: found, summary: found, mutates: found === 'dev' }] };
    }
    return { waves: [] };
  });
  const confirm = vi.fn(async () => run);
  return { command, confirm } satisfies ToolHost;
}

const changing = { steps: [{ id: 'a', call: 'derived' }, { id: 'g', mode: 'parallel', steps: [{ id: 'b', call: 'dev' }] }] };

describe('callSteps', () => {
  it('lists the calls in plan order, those inside groups too', () => {
    expect(callSteps(changing)).toEqual([
      { id: 'a', call: 'derived' },
      { id: 'b', call: 'dev' },
    ]);
  });

  it('answers nothing for what is not a plan', () => {
    for (const plan of [null, 'nope', { steps: 'nope' }, { steps: [null, 3] }]) expect(callSteps(plan)).toEqual([]);
  });
});

describe('runTool', () => {
  it('runs a search as the core command, without asking', async () => {
    const tools = host();
    await runTool('search', { pattern: 'derived' }, tools);
    expect(tools.command).toHaveBeenCalledWith('search', { pattern: 'derived' });
    expect(tools.confirm).not.toHaveBeenCalled();
  });

  it('runs a read-only plan at once', async () => {
    const tools = host();
    const plan = { steps: [{ id: 'a', call: 'derived' }] };
    expect(await runTool('execute', plan, tools)).toEqual({ waves: [] });
    expect(tools.confirm).not.toHaveBeenCalled();
    expect(tools.command).toHaveBeenCalledWith('execute', plan);
  });

  it('asks about the changing steps only, then runs the whole plan', async () => {
    const tools = host();
    await runTool('execute', changing, tools);
    expect(tools.confirm).toHaveBeenCalledWith([{ id: 'b', call: 'dev' }]);
    expect(tools.command).toHaveBeenCalledWith('execute', changing);
  });

  it('runs nothing when the person cancels', async () => {
    const tools = host(false);
    const answer = await runTool('execute', changing, tools);
    expect(typeof answer['error']).toBe('string');
    expect(tools.command.mock.calls.map(([name]) => name)).not.toContain('execute');
  });

  it('does not ask about a dry run, which calls nothing', async () => {
    const tools = host();
    await runTool('execute', { ...changing, dry_run: true }, tools);
    expect(tools.confirm).not.toHaveBeenCalled();
  });

  it('answers a refusal as an error and does not throw', async () => {
    const tools = host();
    tools.command.mockRejectedValue(new Error('pattern is required'));
    expect(await runTool('search', {}, tools)).toEqual({ error: 'pattern is required' });
  });
});

describe('AgentConfirm', () => {
  it('holds the steps until the person answers', async () => {
    const confirm = TestBed.inject(AgentConfirm);
    const answer = confirm.ask([{ id: 'b', call: 'dev' }]);
    expect(confirm.pending()).toEqual([{ id: 'b', call: 'dev' }]);
    confirm.answer(true);
    expect(await answer).toBe(true);
    expect(confirm.pending()).toBeNull();
  });

  it('asks about one plan at a time, in the order they came', async () => {
    const confirm = TestBed.inject(AgentConfirm);
    const first = confirm.ask([{ id: 'one', call: 'dev' }]);
    const second = confirm.ask([{ id: 'two', call: 'dev' }]);
    expect(confirm.pending()?.[0].id).toBe('one');
    confirm.answer(false);
    expect(await first).toBe(false);
    expect(confirm.pending()?.[0].id).toBe('two');
    confirm.answer(true);
    expect(await second).toBe(true);
  });
});
