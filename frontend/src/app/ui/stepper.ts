// See stepper.md.
import { Component, computed, input, model } from '@angular/core';

@Component({ selector: 'rw-stepper', templateUrl: './stepper.html', styleUrl: './stepper.css' })
export class Stepper {
  readonly label = input.required<string>();
  readonly value = model.required<number>();
  readonly min = input<number | null>(null);
  readonly max = input<number | null>(null);
  readonly step = input(1);
  /** The larger step (−5, +5 in the mockups' HP rows); absent, there are no larger buttons. */
  readonly bigStep = input<number | null>(null);

  readonly atMin = computed(() => this.min() !== null && this.value() <= (this.min() as number));
  readonly atMax = computed(() => this.max() !== null && this.value() >= (this.max() as number));

  /** Move the value by an amount, held between the limits. */
  change(amount: number): void {
    const min = this.min();
    const max = this.max();
    const moved = this.value() + amount;
    this.value.set(Math.min(max ?? moved, Math.max(min ?? moved, moved)));
  }

  /** Arrow keys by the step, page keys by the larger step, Home and End to the limits. */
  key(event: KeyboardEvent): void {
    const big = this.bigStep() ?? this.step();
    const moves: Record<string, () => void> = {
      ArrowUp: () => this.change(this.step()),
      ArrowRight: () => this.change(this.step()),
      ArrowDown: () => this.change(-this.step()),
      ArrowLeft: () => this.change(-this.step()),
      PageUp: () => this.change(big),
      PageDown: () => this.change(-big),
      Home: () => this.min() !== null && this.value.set(this.min() as number),
      End: () => this.max() !== null && this.value.set(this.max() as number),
    };
    const move = moves[event.key];
    if (!move) return;
    event.preventDefault();
    move();
  }
}
