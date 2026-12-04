// See step-progress.md.
import { Component, input, output } from '@angular/core';

export const STEP_STATUS = { Todo: 'todo', Problems: 'problems', Done: 'done' } as const;
export type ProgressStep = { key: string; label: string; status: string };

@Component({
  selector: 'rw-step-progress',
  styleUrl: './step-progress.css',
  templateUrl: './step-progress.html',
})
export class StepProgress {
  readonly steps = input.required<readonly ProgressStep[]>();
  readonly open = input.required<string>();
  readonly label = input('Steps');
  readonly pick = output<string>();
  readonly status = STEP_STATUS;

  choose(step: ProgressStep): void {
    if (step.status === STEP_STATUS.Done) this.pick.emit(step.key);
  }
}
