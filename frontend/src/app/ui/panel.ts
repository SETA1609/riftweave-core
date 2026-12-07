// See panel.md.
import { Component, input } from '@angular/core';

@Component({ selector: 'rw-panel', templateUrl: './panel.html', styleUrl: './panel.css' })
export class Panel {
  readonly heading = input('');
}
