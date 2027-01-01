// See agent-confirm.md.
import { Injectable, signal } from '@angular/core';

/** A plan step that changes something: its id and the function it calls. */
export interface PlanStep {
  id: string;
  call: string;
  saveName?: string;
  command?: string;
}

interface Waiting {
  steps: readonly PlanStep[];
  resolve: (run: boolean) => void;
}

/** The person's answer to an agent's plan that changes something. */
@Injectable({ providedIn: 'root' })
export class AgentConfirm {
  /** The steps waiting for the person, or null when nothing waits. */
  readonly pending = signal<readonly PlanStep[] | null>(null);
  private readonly waiting: Waiting[] = [];

  /** Shows the steps and resolves with the person's answer: true to run. */
  ask(steps: readonly PlanStep[], signal?: AbortSignal): Promise<boolean> {
    return new Promise((resolve) => {
      this.waiting.push({ steps, resolve });
      if (this.waiting.length === 1) this.pending.set(steps);
    });
  }

  /** The person's answer to what is pending. */
  answer(run: boolean): void {
    const next = this.waiting.shift();
    if (next === undefined) return;
    this.pending.set(this.waiting[0]?.steps ?? null);
    next.resolve(run);
  }
}
