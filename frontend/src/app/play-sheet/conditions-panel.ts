// See conditions-panel.md.
import { Component, inject, input, output, signal } from '@angular/core';
import { API, type SessionStep } from '../api';
import { conditionPrint, pages } from '../files';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { SelectField, type Option } from '../ui/select-field';
import { ConditionNamePipe } from './condition-name';

export const CONDITIONS_COMMAND = 'conditions';
export const CONDITION_PREFIX = 'core:condition/';

type Row = { ref: string; row: unknown };
export type Held = { key: string; stacks: number };

function keyOf(ref: string): string {
  return ref.slice(ref.lastIndexOf('/') + 1);
}

export function applyingEffects(rows: readonly Row[]): Option[] {
  const effects = new Map<string, string[]>();
  for (const { ref, row } of rows) {
    const { label, applied_by: appliedBy } = row as { label?: string; applied_by?: string[] };
    for (const effect of appliedBy ?? []) effects.set(effect, [...(effects.get(effect) ?? []), label ?? keyOf(ref)]);
  }
  return [...effects].map(([effect, labels]) => ({ value: effect, label: `${keyOf(effect)} → ${labels.join(', ')}` }));
}

function conditionsStep(event: Record<string, string>): SessionStep {
  return { command: CONDITIONS_COMMAND, input: { events: [event] } as unknown as SessionStep['input'] };
}

export function applyStep(effect: string): SessionStep {
  return conditionsStep({ effect });
}

export function removeStep(key: string): SessionStep {
  return conditionsStep({ remove: `${CONDITION_PREFIX}${key}` });
}

@Component({
  imports: [Alert, Card, ConditionNamePipe, SelectField, TranslatePipe],
  selector: 'rw-conditions-panel',
  styleUrl: './conditions-panel.css',
  templateUrl: './conditions-panel.html',
})
export class ConditionsPanel {
  private readonly api = inject(API);
  readonly held = input.required<readonly Held[]>();
  readonly busy = input(false);
  readonly act = output<SessionStep>();
  readonly effects = signal<readonly Option[]>([]);
  readonly effect = signal('');
  readonly error = signal('');
  readonly ready: Promise<void> = this.attempt(async () => {
    const listed = await this.api.catalog({ operation: 'list', collection: 'conditions' } as never);
    this.effects.set(applyingEffects(listed.rows ?? []));
    this.effect.set(this.effects()[0]?.value ?? '');
  });

  apply(): void {
    this.act.emit(applyStep(this.effect()));
  }

  remove(key: string): void {
    this.act.emit(removeStep(key));
  }

  async card(key: string): Promise<void> {
    await this.attempt(async () => pages.print((await this.api.print(conditionPrint(key))).html));
  }

  private async attempt(run: () => Promise<void>): Promise<void> {
    this.error.set('');
    try {
      await run();
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
