// See spell-row.md.
import { Component, input } from '@angular/core';
import { ColorBadge } from './color-badge';
import { TranslatePipe } from '../translate-pipe';

@Component({
  selector: 'rw-spell-row',
  imports: [ColorBadge, TranslatePipe],
  host: { 'data-spell-row': '', role: 'listitem', '[attr.data-spell]': 'spell()' },
  templateUrl: './spell-row.html',
  styleUrl: './spell-row.css',
})
export class SpellRow {
  readonly spell = input.required<string>();
  readonly label = input.required<string>();
  readonly color = input.required<string>();
  readonly mana = input<number | null>(null);
}
