// See gm-world.md.
import { Component, computed, input, model, signal } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { TextField } from '../ui/text-field';

export type Entry = { key: string; label: string };

export function matching(rows: readonly Entry[], search: string): readonly Entry[] {
  const wanted = search.trim().toLowerCase();
  return wanted ? rows.filter((row) => row.key.toLowerCase().includes(wanted) || row.label.toLowerCase().includes(wanted)) : rows;
}

@Component({
  imports: [TextField, TranslatePipe],
  selector: 'rw-roster',
  styleUrl: './gm-world.css',
  templateUrl: './roster.html',
})
export class Roster {
  readonly rows = input.required<readonly Entry[]>();
  readonly picked = model.required<string>();
  readonly search = signal('');
  readonly shown = computed(() => matching(this.rows(), this.search()));
}
