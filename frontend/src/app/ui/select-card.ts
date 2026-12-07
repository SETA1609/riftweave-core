// See select-card.md.
import { Component, input, output } from '@angular/core';

@Component({ selector: 'rw-select-card', templateUrl: './select-card.html', styleUrl: './select-card.css' })
export class SelectCard {
  readonly label = input.required<string>();
  readonly description = input('');
  readonly selected = input(false);
  readonly pick = output<void>();
}
