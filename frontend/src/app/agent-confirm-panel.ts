// See agent-confirm-panel.md.
import { Component, ElementRef, effect, inject, viewChild } from '@angular/core';
import { AgentConfirm } from './agent-confirm';
import { I18n } from './i18n';
import { TranslatePipe } from './translate-pipe';
import de from '../locales/agent/de.json';
import en from '../locales/agent/en.json';
import es from '../locales/agent/es.json';

const FOCUSABLE = 'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';
const KEY_ESCAPE = 'Escape';
const KEY_TAB = 'Tab';

@Component({
  imports: [TranslatePipe],
  selector: 'rw-agent-confirm',
  styleUrl: './agent-confirm-panel.css',
  templateUrl: './agent-confirm-panel.html',
  host: { '(keydown)': 'onKeydown($event)' },
})
export class AgentConfirmPanel {
  readonly confirm = inject(AgentConfirm);
  private readonly cancel = viewChild<ElementRef<HTMLButtonElement>>('cancel');
  private readonly dialog = viewChild<ElementRef<HTMLElement>>('dialog');
  private returnFocus: HTMLElement | null = null;

  constructor() {
    inject(I18n).register('agent', { en, de, es });
    effect(() => {
      const pending = this.confirm.pending();
      const cancel = this.cancel();
      if (pending !== null) {
        if (this.returnFocus === null) {
          const active = document.activeElement;
          this.returnFocus = active instanceof HTMLElement ? active : null;
        }
        if (cancel !== undefined) cancel.nativeElement.focus();
        return;
      }
      if (this.returnFocus !== null) {
        const target = this.returnFocus;
        this.returnFocus = null;
        if (target.isConnected) target.focus();
      }
    });
  }

  answer(run: boolean): void {
    this.confirm.answer(run);
  }

  onKeydown(event: KeyboardEvent): void {
    if (this.confirm.pending() === null) return;
    switch (event.key) {
      case KEY_ESCAPE:
        event.preventDefault();
        event.stopPropagation();
        this.answer(false);
        break;
      case KEY_TAB:
        this.trapTab(event);
        break;
    }
  }

  trapTab(event: KeyboardEvent): void {
    if (this.confirm.pending() === null) return;
    const dialog = this.dialog()?.nativeElement;
    if (dialog === undefined) return;
    const controls = Array.from(dialog.querySelectorAll<HTMLElement>(FOCUSABLE));
    if (controls.length === 0) {
      event.preventDefault();
      return;
    }
    const first = controls[0];
    const last = controls[controls.length - 1];
    const active = document.activeElement;
    const outside = active === null || !dialog.contains(active);
    if (event.shiftKey) {
      if (outside || active === first) {
        event.preventDefault();
        last.focus();
      }
      return;
    }
    if (outside || active === last) {
      event.preventDefault();
      first.focus();
    }
  }
}
