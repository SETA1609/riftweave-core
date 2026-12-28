// See play.md.
import { Component, inject, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { Characters } from './characters';
import { I18n } from './i18n';
import { Play } from './play';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { Card } from './ui/card';
import de from '../locales/play/de.json';
import en from '../locales/play/en.json';
import es from '../locales/play/es.json';

@Component({
  imports: [Alert, Card, RouterLink, TranslatePipe],
  selector: 'rw-pick-character',
  styleUrl: './pick-character.css',
  templateUrl: './pick-character.html',
})
export class PickCharacter {
  readonly characters = inject(Characters);
  private readonly play = inject(Play);
  private readonly router = inject(Router);
  readonly error = signal('');
  readonly ready: Promise<void>;

  constructor() {
    inject(I18n).register('play', { en, de, es });
    this.ready = this.characters.load().catch(() => undefined);
  }

  async pick(id: string): Promise<void> {
    this.error.set('');
    try {
      await this.characters.select(id);
      const target = this.play.returnTo ?? '/play/character';
      this.play.returnTo = null;
      await this.router.navigateByUrl(target);
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
