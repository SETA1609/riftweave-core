// See attack-panels.md.
import { Component, inject, input, signal } from '@angular/core';
import { API, type AttackSequenceInput, type AttackSequenceResult } from '../api';
import { rollD100 } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { NumberField } from '../ui/number-field';
import { SelectField, type Option } from '../ui/select-field';
import schema from '../../../../ruleset/schemas/schema.json';
import { Attempt } from './attempt';

export const ACTIONS = ['attack', 'jab', 'full_attack', 'circle_cut', 'opportunity'] as const;
export const FIRST_ROLL = { attack: 50, damage: 4 } as const;

export type Base = { skill: number; lck: number; damageType: string; foe: { evasion_skill: number; armor_dr: number; hp: number } };
type Roll = { attack: number; damage: number };

function plain(values: readonly string[]): Option[] {
  return values.map((value) => ({ value, label: value }));
}

@Component({
  imports: [Alert, Card, NumberField, SelectField, TranslatePipe],
  selector: 'rw-attack-sequence',
  styleUrl: './panel.css',
  templateUrl: './attack-sequence.html',
})
export class AttackSequence {
  private readonly api = inject(API);
  readonly base = input.required<Base>();
  readonly actions = plain(ACTIONS);
  readonly mains = plain(schema.definitions.mainHand.enum);
  readonly offs = plain(schema.definitions.offHand.enum);
  readonly action = signal<string>(ACTIONS[0]);
  readonly main = signal(schema.definitions.mainHand.enum[1]);
  readonly off = signal(schema.definitions.offHand.enum[0]);
  readonly ap = signal(6);
  readonly rounds = signal(0);
  readonly rolls = signal<readonly Roll[]>([{ ...FIRST_ROLL }]);
  readonly answer = new Attempt<AttackSequenceResult>();

  addRoll(): void {
    this.rolls.update((all) => [...all, { ...FIRST_ROLL }]);
  }

  removeRoll(): void {
    this.rolls.update((all) => all.slice(0, -1));
  }

  setRoll(index: number, field: keyof Roll, value: number): void {
    this.rolls.update((all) => all.map((roll, at) => (at === index ? { ...roll, [field]: value } : roll)));
  }

  rollDice(index: number): void {
    this.setRoll(index, 'attack', rollD100());
  }

  request(): AttackSequenceInput {
    const base = this.base();
    return {
      action: this.action(),
      loadout: { main: this.main(), off: this.off() },
      ap: this.ap(),
      attacker: { skill: base.skill, attributes: { lck: base.lck } },
      foes: [base.foe],
      damage: { type: base.damageType },
      rolls: this.rolls(),
      ...(this.rounds() > 0 ? { ammunition: { main: { rounds: this.rounds(), loaded: true } } } : {}),
    } as unknown as AttackSequenceInput;
  }

  resolve(): Promise<void> {
    return this.answer.run(() => this.api.attackSequence(this.request()));
  }
}
