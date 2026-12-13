// Skill resolution: one d100 check through the `resolution` command (docs/core/resolution.md), rolled
// by rw-roll-target. A roll is sent as an input, so the check can be replayed with the agent CLI.
import { Component, computed, inject, signal } from '@angular/core';
import { TranslatePipe } from './translate-pipe';
import { Card } from './ui/card';
import { NumberField } from './ui/number-field';
import { RollTarget, type Request } from './ui/roll-target';
import { TextField } from './ui/text-field';
import { I18n } from './i18n';
import de from '../locales/resolution/de.json';
import en from '../locales/resolution/en.json';
import es from '../locales/resolution/es.json';

@Component({
  selector: 'rw-resolution',
  imports: [Card, NumberField, RollTarget, TextField, TranslatePipe],
  templateUrl: './resolution.html',
  styleUrl: './resolution.css',
})
export class Resolution {
  constructor() {
    inject(I18n).register('resolution', { en, de, es });
  }

  readonly skill = signal('lockpick');
  readonly value = signal(40);
  readonly luck = signal(5);
  readonly bonus = signal(0);

  /** The `resolution` input without its roll: the skill at its value, LCK, and one target modifier. */
  readonly request = computed<Request>(() => {
    const skill = this.skill().trim();
    return {
      actor: { skills: { [skill]: this.value() }, attributes: { lck: this.luck() } },
      skill,
      modifiers: this.bonus() ? [{ target: skill, operation: 'add', value: this.bonus(), source: 'situation:gm' }] : [],
    } as Request;
  });
}
