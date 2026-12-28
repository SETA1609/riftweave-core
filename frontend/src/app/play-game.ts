// See play.md.
import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { Characters } from './characters';
import { I18n } from './i18n';
import { PLAY, Play } from './play';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import de from '../locales/play/de.json';
import en from '../locales/play/en.json';
import es from '../locales/play/es.json';

@Component({
  imports: [Alert, TranslatePipe],
  selector: 'rw-play-game',
  styleUrl: './play-game.css',
  templateUrl: './play-game.html',
})
export class PlayGame {
  readonly play = inject(Play);
  private readonly characters = inject(Characters);
  readonly error = signal('');
  readonly busy = signal(false);

  readonly readyCharacter = computed(() => (this.play.state() === PLAY.Ready ? this.play.character() : null));
  readonly question = computed(() => (this.play.state() === PLAY.Ask ? this.play.question() : null));

  private readonly profile = computed(() => this.characters.current()?.character_id);
  private seenProfile: string | undefined | null = null;

  constructor() {
    inject(I18n).register('play', { en, de, es });
    effect(() => {
      const id = this.profile();
      if (this.seenProfile === null) {
        this.seenProfile = id;
        return;
      }
      if (id === this.seenProfile) return;
      this.seenProfile = id;
      untracked(() => void this.refresh());
    });
    void this.refresh();
  }

  private async refresh(): Promise<void> {
    this.error.set('');
    try {
      await this.play.open();
    } catch (failure) {
      this.error.set(String(failure));
    }
  }

  async newGame(): Promise<void> {
    if (this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    try {
      await this.play.newGame();
    } catch (failure) {
      this.error.set(String(failure));
    } finally {
      this.busy.set(false);
    }
  }

  async resumeGame(): Promise<void> {
    if (this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    try {
      await this.play.resumeGame();
    } catch (failure) {
      this.error.set(String(failure));
    } finally {
      this.busy.set(false);
    }
  }
}
