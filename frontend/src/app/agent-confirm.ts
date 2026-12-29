// See agent-confirm.md.
import { Injectable, signal } from '@angular/core';

/** A plan step that changes something: its id and the function it calls. */
export interface PlanStep {
  id: string;
  call: string;
}

/** The person's answer to an agent's plan that changes something. */
@Injectable({ providedIn: 'root' })
export class AgentConfirm {
  /** The steps waiting for the person, or null when nothing waits. */
  readonly pending = signal<readonly PlanStep[] | null>(null);

  /** Shows the steps and resolves with the person's answer: true to run. */
  ask(steps: readonly PlanStep[]): Promise<boolean> {
    throw new Error(`not implemented: ${steps.length}`);
  }

  /** The person's answer to what is pending. */
  answer(run: boolean): void {
    throw new Error(`not implemented: ${run}`);
  }
}
