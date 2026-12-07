// See stat-grid.md.
import { Component, computed, input } from '@angular/core';
import { StatTile } from './stat-tile';

@Component({ imports: [StatTile], selector: 'rw-stat-grid', templateUrl: './stat-grid.html', styleUrl: './stat-grid.css' })
export class StatGrid {
  readonly entries = input.required<Readonly<Record<string, string | number>>>();
  readonly rows = computed(() => Object.entries(this.entries()));
}
