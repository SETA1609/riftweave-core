// rw-step-progress (FE_S25_05): every step named with its status; a done step can be opened again.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { StepProgress } from './step-progress';

describe('rw-step-progress', () => {
  function render() {
    const fixture = TestBed.createComponent(StepProgress);
    fixture.componentRef.setInput('steps', [
      { key: 'name', label: 'Name', status: 'done' },
      { key: 'race', label: 'Race', status: 'problems' },
      { key: 'review', label: 'Review', status: 'todo' },
    ]);
    fixture.componentRef.setInput('open', 'race');
    const picked: string[] = [];
    fixture.componentInstance.pick.subscribe((step) => picked.push(step));
    fixture.detectChanges();
    return { picked, buttons: Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('button')) };
  }

  it('names each step with its status and marks the open one', () => {
    const { buttons } = render();
    expect(buttons.map((button) => [button.querySelector('.name')!.textContent!.trim(), button.dataset['status'], button.getAttribute('aria-current')])).toEqual([
      ['Name', 'done', null], ['Race', 'problems', 'step'], ['Review', 'todo', null],
    ]);
  });

  it('opens a done step again, and not one still to do', () => {
    const { buttons, picked } = render();
    buttons[2].click();
    buttons[0].click();
    expect(buttons[2].disabled).toBe(true);
    expect(picked).toEqual(['name']);
  });
});
