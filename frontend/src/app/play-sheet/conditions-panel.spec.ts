// The conditions panel (FE_S28_03): effects offered from the condition rows, the steps it emits, and
// a held condition's printed card.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { API, type SessionStep } from '../api';
import * as files from '../files';
import { ConditionsPanel, applyingEffects, applyStep, removeStep } from './conditions-panel';

const rows = [
  { ref: 'core:condition/exhaustion', row: { label: 'Exhaustion', applied_by: ['core:effect/blight'] } },
  { ref: 'core:condition/diseased', row: { label: 'Diseased', applied_by: ['core:effect/blight'] } },
  { ref: 'core:condition/overdosed', row: { label: 'Overdosed', applied_by: [] } },
];

describe('the condition steps', () => {
  it('offer each applying effect once, with every condition it applies', () => {
    expect(applyingEffects(rows)).toEqual([{ value: 'core:effect/blight', label: 'blight → Exhaustion, Diseased' }]);
  });

  it('apply by an effect and remove by the condition', () => {
    expect(applyStep('core:effect/blight')).toEqual({ command: 'conditions', input: { events: [{ effect: 'core:effect/blight' }] } });
    expect(removeStep('prone')).toEqual({ command: 'conditions', input: { events: [{ remove: 'core:condition/prone' }] } });
  });
});

describe('the conditions panel', () => {
  const printed: unknown[] = [];

  beforeEach(() => {
    printed.length = 0;
    TestBed.configureTestingModule({
      providers: [{ provide: API, useValue: { catalog: async () => ({ rows }), print: async (input: unknown) => (printed.push(input), { html: '<p></p>' }) } }],
    });
  });

  it('emits the steps and opens a held condition\'s card', async () => {
    const open = vi.spyOn(files.pages, 'print').mockImplementation(() => undefined);
    const fixture = TestBed.createComponent(ConditionsPanel);
    fixture.componentRef.setInput('held', [{ key: 'diseased', stacks: 1 }]);
    const steps: SessionStep[] = [];
    fixture.componentInstance.act.subscribe((step) => steps.push(step));
    await fixture.componentInstance.ready;
    fixture.componentInstance.apply();
    fixture.componentInstance.remove('diseased');
    await fixture.componentInstance.card('diseased');
    expect(steps).toEqual([applyStep('core:effect/blight'), removeStep('diseased')]);
    expect(printed).toEqual([{ kind: 'condition', condition: 'diseased' }]);
    expect(open).toHaveBeenCalledWith('<p></p>');
    open.mockRestore();
  });
});
