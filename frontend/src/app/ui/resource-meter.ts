// See resource-meter.md.
import { Component, computed, input, model } from '@angular/core';
import { POOL_TONE, type PoolTone } from './pool-bar';

@Component({
  selector: 'rw-resource-meter',
  templateUrl: './resource-meter.html',
  styleUrl: './resource-meter.css',
  host: { '[attr.data-tone]': 'tone()' },
})
export class ResourceMeter {
  readonly label = input.required<string>();
  /** The current value; a model, so a stepper beside it can change it. */
  readonly value = model.required<number>();
  readonly max = input<number | null>(null);
  readonly tone = input<PoolTone>(POOL_TONE.Health);
  /** The filled share, 0 to 100; an unknown maximum fills nothing. */
  readonly share = computed(() => {
    const max = this.max();
    return max ? Math.min(100, Math.max(0, (this.value() / max) * 100)) : 0;
  });
}
