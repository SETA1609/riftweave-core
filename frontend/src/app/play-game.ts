// See play.md.
import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { Characters, WRITE_BACK } from './characters';
import { I18n, type Said } from './i18n';
import { PLAY, Play } from './play';
import { Saves } from './saves';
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
  private readonly saves = inject(Saves);
  readonly error = signal('');
  readonly busy = signal(false);

  readonly profileCharacter = computed(() => {
    const id = this.characters.current()?.character_id;
    return id === undefined ? null : (this.characters.list().find((saved) => saved.character.id === id) ?? null);
  });
  readonly readyCharacter = computed(() => {
    if (this.play.state() !== PLAY.Ready) return null;
    return this.play.character() ?? this.profileCharacter();
  });
  readonly question = computed(() => (this.play.state() === PLAY.Ask ? this.play.question() : null));
  readonly linked = computed(() => {
    const character = this.readyCharacter();
    const profile = this.characters.current()?.character_id;
    return character !== null && profile !== undefined && character.character.id === profile && this.saves.current()?.character?.id === profile;
  });
  readonly outcome = computed((): Said | null => {
    const written = this.play.written();
    if (written === null) return null;
    const name = written.character?.name ?? this.play.character()?.character.name ?? '';
    switch (written.outcome) {
      case WRITE_BACK.Written:
        return { key: 'play.saved', values: { name } };
      case WRITE_BACK.Unchanged:
        return { key: 'play.unchanged', values: { name } };
      case WRITE_BACK.Changed:
        return {
          key: 'play.changed_elsewhere',
          values: { name, who: written.character?.changed_by ?? '', when: written.character ? new Date(written.character.changed_at).toLocaleString() : '' },
        };
      case WRITE_BACK.Gone:
        return { key: 'play.gone' };
    }
  });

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

  async save(): Promise<void> {
    if (this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    try {
      await this.play.save();
    } catch (failure) {
      this.error.set(String(failure));
    } finally {
      this.busy.set(false);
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
