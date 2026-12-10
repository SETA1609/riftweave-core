// See cost-card.md.
import { Component, input } from '@angular/core';

export type SpellCost = { readonly mana: number; readonly cast_threshold: number; readonly craft_threshold: number };

export function costOf(_answer: unknown): SpellCost | null {
  throw new Error('not implemented');
}

@Component({
  selector: 'rw-cost-card',
  templateUrl: './cost-card.html',
  styleUrl: './cost-card.css',
})
export class CostCard {
  readonly cost = input<SpellCost | null>(null);
}
