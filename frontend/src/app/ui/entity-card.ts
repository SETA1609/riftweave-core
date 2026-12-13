// The expandable entity card (FE_S08_20): see entity-card.md.
import { Component, inject, input, output } from '@angular/core';
import { FaIconComponent } from '@fortawesome/angular-fontawesome';
import { type IconDefinition, faUser } from '@fortawesome/free-solid-svg-icons';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';
import de from '../../locales/entity/de.json';
import en from '../../locales/entity/en.json';
import es from '../../locales/entity/es.json';

/** One number the card shows: its label is a locale key (or a word shown as it is) and its value. */
export type EntityNumber = { readonly label: string; readonly value: number | string };

let cards = 0;

@Component({
  imports: [FaIconComponent, TranslatePipe],
  selector: 'rw-entity-card',
  styleUrl: './entity-card.css',
  templateUrl: './entity-card.html',
})
export class EntityCard {
  readonly name = input.required<string>();
  readonly level = input<number | null>(null);
  /** The portrait as an image source; without one the icon shows. */
  readonly portrait = input<string | null>(null);
  readonly icon = input<IconDefinition>(faUser);
  /** The closed line: HP, AP, initiative. Absent when the viewer may not see them. */
  readonly numbers = input<readonly EntityNumber[] | null>(null);
  readonly pools = input<readonly EntityNumber[] | null>(null);
  readonly attributes = input<readonly EntityNumber[] | null>(null);
  readonly skills = input<readonly EntityNumber[] | null>(null);
  readonly tags = input<readonly string[]>([]);
  readonly open = input(false);
  /** A click, Enter, or Space on the name; the list decides which card is open. */
  readonly toggled = output<void>();
  readonly id = `rw-entity-${++cards}`;

  constructor() {
    inject(I18n).register('entity', { en, de, es });
  }
}
