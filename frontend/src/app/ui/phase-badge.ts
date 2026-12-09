// See phase-badge.md.
import { Component, input } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';

export const PHASES = ['wood', 'fire', 'earth', 'metal', 'water'] as const;
export type Phase = (typeof PHASES)[number];

@Component({ selector: 'rw-phase-badge', imports: [TranslatePipe], templateUrl: './phase-badge.html', styleUrl: './phase-badge.css' })
export class PhaseBadge {
  readonly phase = input.required<string>();
  /** The character's value in the phase; none or zero draws the badge dimmed. */
  readonly value = input<number | null>(null);
}
