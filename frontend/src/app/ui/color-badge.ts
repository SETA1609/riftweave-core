// See color-badge.md.
import { Component, computed, input } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';

export const COLORS = ['red', 'orange', 'yellow', 'green', 'blue', 'indigo', 'violet', 'white', 'black'] as const;
export type Color = (typeof COLORS)[number];

/** The glyph of each color on a 16 by 16 grid (docs/design/README.md#the-nine-colors-and-the-five-phases). */
export const GLYPHS: Readonly<Record<Color, string>> = {
  red: 'M2 3H14L8 14Z',
  orange: 'M8 1.5L13.5 4.75V11.25L8 14.5L2.5 11.25V4.75Z',
  yellow: 'M8 1.5L14 8L8 14.5L2 8Z',
  green: 'M3 3H13V13H3Z',
  blue: 'M2 8a6 6 0 1 0 12 0a6 6 0 1 0-12 0Z',
  indigo: 'M5.5 2H10.5L14 5.5V10.5L10.5 14H5.5L2 10.5V5.5Z',
  violet: 'M8 1.5L9.8 6.2L14.5 8L9.8 9.8L8 14.5L6.2 9.8L1.5 8L6.2 6.2Z',
  white: 'M8 2L14 13H2Z',
  black: 'M6.5 2H9.5V6.5H14V9.5H9.5V14H6.5V9.5H2V6.5H6.5Z',
};

@Component({ selector: 'rw-color-badge', imports: [TranslatePipe], templateUrl: './color-badge.html', styleUrl: './color-badge.css' })
export class ColorBadge {
  readonly color = input.required<string>();
  readonly glyph = computed(() => GLYPHS[this.color() as Color] ?? '');
}
