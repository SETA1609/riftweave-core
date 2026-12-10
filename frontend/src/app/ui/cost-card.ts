// See cost-card.md.
import { Component, inject, input } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { Card } from './card';
import { RecordView } from './record';
import { I18n } from '../i18n';
import de from '../../locales/spells/de.json';
import en from '../../locales/spells/en.json';
import es from '../../locales/spells/es.json';

export type SpellCost = { readonly mana: number; readonly cast_threshold: number; readonly craft_threshold: number };

export function costOf(answer: unknown): SpellCost | null {
  if (typeof answer !== 'object' || answer === null) return null;
  const { mana, cast_threshold, craft_threshold } = answer as Record<string, unknown>;
  if (typeof mana !== 'number') return null;
  return { mana, cast_threshold: cast_threshold as number, craft_threshold: craft_threshold as number };
}

@Component({
  imports: [Card, RecordView, TranslatePipe],
  selector: 'rw-cost-card',
  templateUrl: './cost-card.html',
  styleUrl: './cost-card.css',
})
export class CostCard {
  readonly cost = input<SpellCost | null>(null);

  constructor() {
    inject(I18n).register('spells', { en, de, es });
  }
}
