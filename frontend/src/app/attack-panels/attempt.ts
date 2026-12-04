// See attack-panels.md.
import { signal } from '@angular/core';

export class Attempt<T> {
  readonly result = signal<T | null>(null);
  readonly error = signal('');

  async run(call: () => Promise<T>): Promise<void> {
    this.error.set('');
    try {
      this.result.set(await call());
    } catch (failure) {
      this.result.set(null);
      this.error.set(String(failure));
    }
  }
}
