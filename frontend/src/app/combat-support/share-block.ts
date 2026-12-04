// See combat-support.md.
import { Component, signal } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { TextField } from '../ui/text-field';
import { NumberField } from '../ui/number-field';
import { Block } from './support';

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, TextField, TranslatePipe],
  selector: 'rw-share-block',
  styleUrl: '../attack-panels/panel.css',
  templateUrl: './share-block.html',
})
export class ShareBlock extends Block {
  readonly command = 'share';
  readonly sharer = signal('mara');
  readonly cha = signal(8);
  readonly perk = signal('bardic_inspiration');
  readonly rank = signal(2);
  readonly distance = signal(4);
  readonly elapsed = signal(0);

  request(): Record<string, unknown> {
    return { sharers: [{ name: this.sharer(), attributes: { cha: this.cha() }, perk: this.perk(), rank: this.rank(), distance: this.distance() }], elapsed_turns: this.elapsed() };
  }
}
