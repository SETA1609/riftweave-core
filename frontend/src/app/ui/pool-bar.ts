// See pool-bar.md.
import { Component, computed, input } from '@angular/core';

export const POOL_TONE = { Health: 'health', Mana: 'mana', Action: 'action' } as const;
export type PoolTone = (typeof POOL_TONE)[keyof typeof POOL_TONE];

@Component({ selector: 'rw-pool-bar', templateUrl: './pool-bar.html', styleUrl: './pool-bar.css' })
export class PoolBar {
  readonly label = input.required<string>();
  readonly value = input.required<number>();
  readonly max = input<number | null>(null);
  readonly tone = input<PoolTone>(POOL_TONE.Health);
  /** The filled share, 0 to 100; an unknown maximum fills nothing. */
  readonly share = computed(() => {
    const max = this.max();
    return max ? Math.min(100, Math.max(0, (this.value() / max) * 100)) : 0;
  });
}
