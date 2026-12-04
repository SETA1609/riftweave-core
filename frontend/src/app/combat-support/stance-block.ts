// See combat-support.md.
import { Component, signal } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { TextField } from '../ui/text-field';
import { SelectField } from '../ui/select-field';
import schema from '../../../../ruleset/schemas/schema.json';
import stances from '../../../../ruleset/data/stances/core.json';
import { Block, PERK_PREFIX, SKILL_PREFIX, listed, plain } from './support';

export const EVENT = { Take: 'take', TakeMidTurn: 'take_mid_turn', End: 'end' } as const;

@Component({
  imports: [Alert, Card, KeyValueList, SelectField, TextField, TranslatePipe],
  selector: 'rw-stance-block',
  styleUrl: '../attack-panels/panel.css',
  templateUrl: './stance-block.html',
})
export class StanceBlock extends Block {
  readonly command = 'stance';
  readonly mains = plain(schema.definitions.mainHand.enum);
  readonly offs = plain(schema.definitions.offHand.enum);
  readonly stances = plain(stances.stances.map((row) => row.key));
  readonly activeStances = plain(['', ...stances.stances.map((row) => row.key)]);
  readonly events = plain(Object.values(EVENT));
  readonly main = signal('light');
  readonly off = signal('empty');
  readonly skill = signal('piercing');
  readonly perks = signal('fencers_measure');
  readonly active = signal('');
  readonly event = signal<string>(EVENT.Take);
  readonly stance = signal(stances.stances[0].key);

  request(): Record<string, unknown> {
    const event = this.event() === EVENT.End ? { end: true } : { take: this.stance(), ...(this.event() === EVENT.TakeMidTurn ? { mid_turn: true } : {}) };
    return {
      loadout: { main: this.main(), off: this.off(), ...(this.skill() ? { main_skill: `${SKILL_PREFIX}${this.skill()}` } : {}) },
      perks: listed(this.perks()).map((key) => `${PERK_PREFIX}${key}`),
      ...(this.active() ? { stance: this.active() } : {}),
      events: [event],
    };
  }
}
