// The playthrough runner: ruleset/tests/vectors/playthrough.json as session steps, then a replay. Every
// step is saved in this browser before the next one runs (docs/backend/frontend.md#saves).
import { Component, DestroyRef, inject, signal } from '@angular/core';
import { JsonPipe } from '@angular/common';
import playthrough from '../../../ruleset/tests/vectors/playthrough.json';
import { API, type Session } from './api';
import { Saves } from './saves';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { Card } from './ui/card';
import { I18n } from './i18n';
import de from '../locales/playthrough/de.json';
import en from '../locales/playthrough/en.json';
import es from '../locales/playthrough/es.json';

type Vector = { name: string; function: string; expect: Record<string, unknown> } & Record<string, unknown>;
type Row = { name: string; input: Record<string, unknown>; result: Record<string, unknown>; matches: boolean };

@Component({
  selector: 'rw-playthrough',
  imports: [JsonPipe, Alert, Card, TranslatePipe],
  templateUrl: './playthrough.html',
  styleUrl: './playthrough.css',
})
export class Playthrough {
  private stopped = false;

  constructor() {
    inject(I18n).register('playthrough', { en, de, es });
    inject(DestroyRef).onDestroy(() => {
      this.stopped = true;
    });
  }

  private readonly api = inject(API);
  private readonly saves = inject(Saves);
  readonly rows = signal<Row[]>([]);
  readonly replayed = signal<boolean | null>(null);
  readonly error = signal('');
  readonly running = signal(false);

  async run(): Promise<void> {
    if (this.running()) return;
    this.error.set('');
    this.rows.set([]);
    this.replayed.set(null);
    this.running.set(true);
    try {
      const actor = await this.api.newCharacter({ str: 6, per: 5, end: 6, int: 5, wil: 4, agi: 5, cha: 4, lck: 5 });
      if (this.stopped) return;
      let session: Session = await this.api.startSession(actor);
      if (this.stopped) return;
      const id = (await this.saves.begin('Playthrough', session, { choose: false })).id;
      if (this.stopped) return;
      for (const vector of playthrough as Vector[]) {
        const { name, function: command, expect, ...input } = vector;
        const answer = await this.api.step(session, { command, input: input as Record<string, never> });
        if (this.stopped) return;
        session = answer.session;
        await this.saves.record(id, session);
        if (this.stopped) return;
        const result = (answer.result ?? {}) as Record<string, unknown>;
        const matches = Object.entries(expect).every(([field, value]) => JSON.stringify(result[field]) === JSON.stringify(value));
        this.rows.update((rows) => [...rows, { name, input, result, matches }]);
      }
      const replay = await this.api.replay(session);
      if (this.stopped) return;
      this.replayed.set(replay.matches ?? false);
    } catch (failure) {
      if (!this.stopped) this.error.set(String(failure));
    } finally {
      if (!this.stopped) this.running.set(false);
    }
  }
}
