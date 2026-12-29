// See agent-confirm-panel.md.
import { Component, ElementRef, effect, inject, viewChild } from '@angular/core';
import { AgentConfirm } from './agent-confirm';
import { I18n } from './i18n';
import { TranslatePipe } from './translate-pipe';
import de from '../locales/agent/de.json';
import en from '../locales/agent/en.json';
import es from '../locales/agent/es.json';

@Component({
  imports: [TranslatePipe],
  selector: 'rw-agent-confirm',
  styleUrl: './agent-confirm-panel.css',
  templateUrl: './agent-confirm-panel.html',
  host: { '(document:keydown.escape)': 'answer(false)' },
})
export class AgentConfirmPanel {
  readonly confirm = inject(AgentConfirm);
  private readonly cancel = viewChild<ElementRef<HTMLButtonElement>>('cancel');

  constructor() {
    inject(I18n).register('agent', { en, de, es });
    effect(() => {
      const pending = this.confirm.pending();
      const cancel = this.cancel();
      if (pending !== null && cancel !== undefined) cancel.nativeElement.focus();
    });
  }

  answer(run: boolean): void {
    this.confirm.answer(run);
  }
}
