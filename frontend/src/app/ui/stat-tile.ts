// See stat-tile.md.
import { Component, input } from '@angular/core';

@Component({ selector: 'rw-stat-tile', templateUrl: './stat-tile.html', styleUrl: './stat-tile.css' })
export class StatTile {
  readonly label = input.required<string>();
  readonly value = input.required<string | number>();
}
