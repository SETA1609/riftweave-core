// See phase-badge.md.
import { Component, input } from '@angular/core';
import { PHASES, PhaseBadge } from './phase-badge';

@Component({ selector: 'rw-phase-matrix', imports: [PhaseBadge], templateUrl: './phase-matrix.html', styleUrl: './phase-matrix.css' })
export class PhaseMatrix {
  readonly values = input<Readonly<Record<string, number>>>({});
  readonly phases = PHASES;
}
