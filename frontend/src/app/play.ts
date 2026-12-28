// See play.md.
import { Service, inject, signal } from '@angular/core';
import { API } from './api';
import { Characters, type SavedCharacter } from './characters';
import { Saves, type SaveRecord } from './saves';

export const PLAY = { Opening: 'opening', Ready: 'ready', Ask: 'ask', NoProfile: 'no_profile' } as const;
export type PlayState = (typeof PLAY)[keyof typeof PLAY];

export interface PlayQuestion {
  character: SavedCharacter;
  game: SaveRecord;
}

@Service()
export class Play {
  private readonly characters = inject(Characters);
  private readonly saves = inject(Saves);
  private readonly api = inject(API);

  readonly state = signal<PlayState>(PLAY.Opening);
  readonly question = signal<PlayQuestion | null>(null);
  readonly character = signal<SavedCharacter | null>(null);
  returnTo: string | null = null;

  /** One play operation at a time, so overlapping opens never start two games. */
  private pending: Promise<unknown> = Promise.resolve();

  open(): Promise<PlayState> {
    return this.serial(() => this.openNow());
  }

  newGame(): Promise<void> {
    return this.serial(() => this.startNew());
  }

  resumeGame(): Promise<void> {
    return this.serial(() => this.resumeAsked());
  }

  private serial<T>(run: () => Promise<T>): Promise<T> {
    const next = this.pending.then(run, run);
    this.pending = next.catch(() => undefined);
    return next;
  }

  private profileCharacter(profile: string | undefined): SavedCharacter | null {
    if (profile === undefined) return null;
    return this.characters.list().find((saved) => saved.character.id === profile) ?? null;
  }

  /** Whether a save is linked to the profile's character, so the revision rule applies to it. */
  private belongsTo(save: string, profile: string | undefined): boolean {
    return profile !== undefined && this.saves.list().find((game) => game.id === save)?.character?.id === profile;
  }

  private async openNow(): Promise<PlayState> {
    await this.characters.load().catch(() => undefined);
    const profile = this.characters.current()?.character_id;
    // Opening the same character again keeps the page on screen.
    if (this.state() !== PLAY.Ready || this.character()?.character.id !== profile) this.state.set(PLAY.Opening);
    const chosen = this.saves.chosen();
    if (chosen !== null && chosen.profile === profile && !this.belongsTo(chosen.id, profile)) {
      this.character.set(this.profileCharacter(profile));
      await this.saves.makeCurrent(chosen.id);
      this.question.set(null);
      this.state.set(PLAY.Ready);
      return PLAY.Ready;
    }
    if (chosen !== null) this.saves.chosen.set(null);
    const character = this.profileCharacter(profile);
    if (character === null) {
      this.character.set(null);
      this.question.set(null);
      this.state.set(PLAY.NoProfile);
      return PLAY.NoProfile;
    }
    this.character.set(character);
    await this.saves.load();
    const games = this.saves.list().filter((game) => game.character?.id === character.character.id);
    if (games.length === 0) {
      const session = await this.api.startSession(character.data);
      await this.saves.begin(character.character.name, session, {
        link: { id: character.character.id, revision: character.character.revision },
        choose: false,
      });
      this.question.set(null);
      this.state.set(PLAY.Ready);
      return PLAY.Ready;
    }
    const latest = games[0];
    if (latest.character?.revision === character.character.revision) {
      await this.saves.makeCurrent(latest.id);
      this.question.set(null);
      this.state.set(PLAY.Ready);
      return PLAY.Ready;
    }
    this.question.set({ character, game: latest });
    this.state.set(PLAY.Ask);
    return PLAY.Ask;
  }

  private async startNew(): Promise<void> {
    await this.characters.load().catch(() => undefined);
    const character = this.profileCharacter(this.characters.current()?.character_id);
    if (character === null) return;
    const session = await this.api.startSession(character.data);
    await this.saves.begin(character.character.name, session, {
      link: { id: character.character.id, revision: character.character.revision },
      choose: false,
    });
    this.character.set(character);
    this.question.set(null);
    this.state.set(PLAY.Ready);
  }

  private async resumeAsked(): Promise<void> {
    const question = this.question();
    if (question === null) return;
    const link = { id: question.character.character.id, revision: question.character.character.revision };
    await this.saves.setLink(question.game.id, link);
    await this.saves.makeCurrent(question.game.id);
    this.character.set(question.character);
    this.question.set(null);
    this.state.set(PLAY.Ready);
  }
}
