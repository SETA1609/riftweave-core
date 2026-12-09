// See combat-support.md.
import { Component, inject, signal } from '@angular/core';
import { I18n } from '../../i18n';
import { TranslatePipe } from '../../translate-pipe';
import { Alert } from '../../ui/alert';
import { Card } from '../../ui/card';
import { RecordView } from '../../ui/record';
import { NumberField } from '../../ui/number-field';
import { SelectField } from '../../ui/select-field';
import schema from '../../../../../ruleset/schemas/schema.json';
import { Block, plain } from '../../combat-support/support';
import words from './words';

@Component({
  imports: [Alert, Card, RecordView, NumberField, SelectField, TranslatePipe],
  selector: 'rw-phase-block',
  styleUrl: '../../attack-panels/panel.css',
  templateUrl: './phase-block.html',
})
export class PhaseBlock extends Block {
  constructor() {
    super();
    inject(I18n).register('wuxing', words);
  }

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
