// See gm-world.md.
import { Component, computed, signal } from '@angular/core';
import { Block, plain } from '../combat-support/support';
import table from '../../../../ruleset/data/hazards/core.json';
import { SelectField } from '../ui/select-field';
import { TextField } from '../ui/text-field';
import { Roster } from './roster';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { NumberField } from '../ui/number-field';

export const OPERATION = { Detect: 'detect', Disarm: 'disarm', Trigger: 'trigger', Spell: 'spell' } as const;

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, Roster, SelectField, TextField, TranslatePipe],
  selector: 'rw-hazard-block',
  styleUrl: './gm-world.css',
  templateUrl: './hazard-block.html',
})
export class HazardBlock extends Block {
  readonly command = 'hazard';
  readonly rows = table.hazards;
  readonly operations = plain(Object.values(OPERATION));
  readonly picked = signal(table.hazards[0].key);
  readonly operation = signal<string>(OPERATION.Detect);
  readonly skill = signal('investigation');
  readonly value = signal(40);
  readonly luck = signal(0);
  readonly roll = signal(35);
  readonly damageRoll = signal(0);
  readonly spell = signal('disarm_trap');
  readonly entry = computed(() => this.rows.find((row) => row.key === this.picked()));

  request(): Record<string, unknown> {
    const base = { hazard: this.picked(), operation: this.operation() };
    if (this.operation() === OPERATION.Spell) return { ...base, spell: this.spell() };
    return {
      ...base,
      actor: { skills: { [this.skill()]: this.value() }, attributes: { lck: this.luck() } },
      ...(this.roll() > 0 ? { roll: this.roll() } : {}),
      ...(this.operation() === OPERATION.Trigger ? { damage_roll: this.damageRoll() } : {}),
    };
  }
}
