// See combat-support.md.
import { Component, signal } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { RecordView } from '../ui/record';
import { TextField } from '../ui/text-field';
import { Block, listed } from './support';

@Component({
  imports: [Alert, Card, RecordView, TextField, TranslatePipe],
  selector: 'rw-summons-block',
  styleUrl: '../attack-panels/panel.css',
  templateUrl: './summons-block.html',
})
export class SummonsBlock extends Block {
  readonly command = 'command_summons';
  readonly commander = signal('vela');
  readonly perk = signal('field_command');
  readonly summons = signal('wolf, hawk');
  readonly targets = signal('wolf');

  request(): Record<string, unknown> {
    const targets = listed(this.targets());
    return { commander: { name: this.commander(), perk: this.perk() }, summons: listed(this.summons()), ...(targets.length ? { order: { targets } } : {}) };
  }
}
