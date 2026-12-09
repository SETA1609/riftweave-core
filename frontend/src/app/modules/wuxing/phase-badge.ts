// See phase-badge.md.
import { Component, inject, input } from '@angular/core';
import { I18n } from '../../i18n';
import { TranslatePipe } from '../../translate-pipe';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const PHASES = ['wood', 'fire', 'earth', 'metal', 'water'] as const;
export type Phase = (typeof PHASES)[number];

@Component({ selector: 'rw-phase-badge', imports: [TranslatePipe], templateUrl: './phase-badge.html', styleUrl: './phase-badge.css' })
export class PhaseBadge {
  constructor() {
    // The wuxing module's own words: loaded when a badge first shows, which only happens under *rwIfModule.
    inject(I18n).register('wuxing', { en, de, es });
  }

  readonly phase = input.required<string>();
  /** The character's value in the phase; none or zero draws the badge dimmed. */
  readonly value = input<number | null>(null);
}
