// See attack-panels.md.
import { Component, inject, signal } from '@angular/core';
import { API, type ActionsInput } from '../api';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { NumberField } from '../ui/number-field';
import { SelectField, type Option } from '../ui/select-field';
import table from '../../../../ruleset/data/actions/core.json';
import { Attempt } from './attempt';

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, SelectField, TranslatePipe],
  selector: 'rw-ap-budget',
  styleUrl: './panel.css',
  templateUrl: './ap-budget.html',
})
export class ApBudget {
  private readonly api = inject(API);
  readonly options: readonly Option[] = table.actions.map((row) => ({ value: row.key, label: row.key }));
  readonly agi = signal(5);
  readonly picked = signal(table.actions[0].key);
  readonly chosen = signal<readonly string[]>([]);
  readonly answer = new Attempt<Record<string, unknown>>();

  add(): void {
    this.chosen.update((all) => [...all, this.picked()]);
  }

  clear(): void {
    this.chosen.set([]);
  }

  price(): Promise<void> {
    const input = { actor: { attributes: { agi: this.agi() } }, actions: this.chosen() } as unknown as ActionsInput;
    return this.answer.run(async () => (await this.api.actions(input)) as Record<string, unknown>);
  }
}
