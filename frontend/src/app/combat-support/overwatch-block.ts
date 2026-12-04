// See combat-support.md.
import { Component, signal } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { TextField } from '../ui/text-field';
import { NumberField } from '../ui/number-field';
import { SelectField } from '../ui/select-field';
import schema from '../../../../ruleset/schemas/schema.json';
import { Block, PERK_PREFIX, listed, plain } from './support';

export const MANEUVERS = ['pinning_fire', 'trigger_watch'] as const;
export const KINDS = ['move', 'attack'] as const;
type Seen = { foe: number; kind: string; in_zone: boolean; in_range: boolean };

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, SelectField, TextField, TranslatePipe],
  selector: 'rw-overwatch-block',
  styleUrl: '../attack-panels/panel.css',
  templateUrl: './overwatch-block.html',
})
export class OverwatchBlock extends Block {
  readonly command = 'overwatch';
  readonly maneuvers = plain(MANEUVERS);
  readonly kinds = plain(KINDS);
  readonly mains = plain(schema.definitions.mainHand.enum);
  readonly offs = plain(schema.definitions.offHand.enum);
  readonly maneuver = signal<string>(MANEUVERS[0]);
  readonly perk = signal('heads_down');
  readonly rank = signal(2);
  readonly properties = signal('ammunition, two_handed');
  readonly main = signal('bow');
  readonly off = signal('two_handed');
  readonly ap = signal(7);
  readonly rounds = signal(10);
  readonly foe = signal(0);
  readonly kind = signal<string>(KINDS[0]);
  readonly seen = signal<readonly Seen[]>([]);

  /** What the table saw: the foe in the zone and in range. */
  addEvent(): void {
    this.seen.update((all) => [...all, { foe: this.foe(), kind: this.kind(), in_zone: true, in_range: true }]);
  }

  clear(): void {
    this.seen.set([]);
  }

  request(): Record<string, unknown> {
    return {
      maneuver: this.maneuver(),
      shooter: { perks: [{ perk: `${PERK_PREFIX}${this.perk()}`, rank: this.rank() }], weapon_properties: listed(this.properties()) },
      loadout: { main: this.main(), off: this.off() },
      ap: this.ap(),
      rounds: this.rounds(),
      events: this.seen(),
    };
  }
}
