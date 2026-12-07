// See creation.md.
import { Component, inject, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';
import { SelectCard } from '../ui/select-card';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export type Choice = { key: string; label: string; description?: string; collection?: string; entry?: string };

export const COMPENDIUM = '/play/compendium';

@Component({
  imports: [RouterLink, SelectCard, TranslatePipe],
  selector: 'rw-choice-list',
  styleUrl: './choice-list.css',
  templateUrl: './choice-list.html',
})
export class ChoiceList {
  readonly choices = input.required<readonly Choice[]>();
  readonly chosen = input.required<readonly string[]>();
  readonly pick = output<string>();
  readonly compendium = COMPENDIUM;

  constructor() {
    inject(I18n).register('creation', { en, de, es });
  }
}
