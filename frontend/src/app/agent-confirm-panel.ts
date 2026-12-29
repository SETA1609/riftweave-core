// See agent-confirm-panel.md.
import { Component, inject } from '@angular/core';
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
})
export class AgentConfirmPanel {
  readonly confirm = inject(AgentConfirm);

  constructor() {
    inject(I18n).register('agent', { en, de, es });
  }

  answer(run: boolean): void {
    this.confirm.answer(run);
  }
}
