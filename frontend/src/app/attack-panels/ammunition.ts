// See attack-panels.md.
import { Component, inject, signal } from '@angular/core';
import { API, type AmmunitionInput } from '../api';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { NumberField } from '../ui/number-field';
import schema from '../../../../ruleset/schemas/schema.json';
import { Attempt } from './attempt';

export const RECOVER = 'recover';
export const THROWN = 'thrown';
export const KINDS: readonly string[] = [...schema.definitions.ammoKind.enum, THROWN];

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, TranslatePipe],
  selector: 'rw-ammunition',
  styleUrl: './panel.css',
  templateUrl: './ammunition.html',
})
export class Ammunition {
  private readonly api = inject(API);
  readonly kinds = KINDS;
  readonly fired = signal<Readonly<Record<string, number>>>({});
  readonly answer = new Attempt<{ recovered?: Record<string, number> }>();

  set(kind: string, rounds: number): void {
    this.fired.update((all) => ({ ...all, [kind]: rounds }));
  }

  recover(): Promise<void> {
    const fired = Object.fromEntries(Object.entries(this.fired()).filter(([, rounds]) => rounds > 0));
    return this.answer.run(async () => (await this.api.ammunition({ operation: RECOVER, fired } as AmmunitionInput)) as { recovered?: Record<string, number> });
  }
}
