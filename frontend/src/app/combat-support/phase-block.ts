// See combat-support.md.
import { Component, signal } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { NumberField } from '../ui/number-field';
import { SelectField } from '../ui/select-field';
import schema from '../../../../ruleset/schemas/schema.json';
import { Block, plain } from './support';

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, SelectField, TranslatePipe],
  selector: 'rw-phase-block',
  styleUrl: '../attack-panels/panel.css',
  templateUrl: './phase-block.html',
})
export class PhaseBlock extends Block {
  readonly command = 'wuxing';
  readonly phases = plain(schema.definitions.phase.enum);
  readonly actorPhase = signal(schema.definitions.phase.enum[0]);
  readonly recipientPhase = signal(schema.definitions.phase.enum[2]);
  readonly actorMagnitude = signal(10);
  readonly recipientMagnitude = signal(10);

  request(): Record<string, unknown> {
    return { actor_phase: this.actorPhase(), recipient_phase: this.recipientPhase(), actor_magnitude: this.actorMagnitude(), recipient_magnitude: this.recipientMagnitude() };
  }
}
