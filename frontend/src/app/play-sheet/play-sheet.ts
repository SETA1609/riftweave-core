// See play-sheet.md.
import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { RouterLink } from '@angular/router';
import { API, type Session, type SessionStep } from '../api';
import { I18n } from '../i18n';
import { PLAY, Play } from '../play';
import { PlayGame } from '../play-game';
import { Saves } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { inTurns } from '../turns';
import { Alert } from '../ui/alert';
import { POOL_TONE, PoolBar, type PoolTone } from '../ui/pool-bar';
import { Card } from '../ui/card';
import { RecordView } from '../ui/record';
import { NumberField } from '../ui/number-field';
import { SelectField, type Option } from '../ui/select-field';
import rules from '../../../../ruleset/data/rest/core.json';
import { PanelGrid } from '../ui/panel-grid';
import { ConditionsPanel } from './conditions-panel';
import { TemplatesPanel, type HeldTemplate } from './templates-panel';
import { Spellbook } from './spellbook';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';
import { ConditionNamePipe } from './condition-name';
import { CHANGE, type Change, changes } from './changes';

export const COMMAND = { Derived: 'derived', Rest: 'rest', Consume: 'consume' } as const;
export const POOLS = ['hp', 'mp', 'ap'] as const;
export const POOL_TONES: Record<(typeof POOLS)[number], PoolTone> = { hp: POOL_TONE.Health, mp: POOL_TONE.Mana, ap: POOL_TONE.Action };
export const DURATIONS = ['turns', 'uses', 'while_equipped', 'while_applied', 'permanent'] as const;
export const FOOD = 'food';

type Pool = (typeof POOLS)[number];
type Pools = Partial<Record<Pool, number>>;
type Item = { key: string; label: string; type: string };
type Actor = {
  attributes: unknown;
  level: number;
  resources?: Pools;
  conditions?: readonly { key: string; stacks: number }[];
  templates?: readonly { template: string; how: string }[];
  equipped?: Record<string, number>;
  inventory?: readonly { id: number; base: string }[];
};

function keyOfRef(ref: string): string {
  return ref.slice(ref.lastIndexOf('/') + 1);
}

function step(command: string, input: Record<string, unknown>): SessionStep {
  return { command, input: input as SessionStep['input'] };
}

export function restStep(occasion: string, durations: Readonly<Record<string, string>>, meal: string): SessionStep {
  const conditions = Object.entries(durations).filter(([, duration]) => duration).map(([key, duration]) => ({ key, duration }));
  return step(COMMAND.Rest, { occasion, ...(conditions.length ? { conditions } : {}), ...(meal ? { meal } : {}) });
}

export function passStep(turns: number): SessionStep {
  return step(COMMAND.Consume, { events: [{ turns }] });
}

export function consumeStep(item: string, turns: number): SessionStep {
  return step(COMMAND.Consume, { events: [{ item }, ...(turns > 0 ? [{ turns }] : [])] });
}

@Component({
  imports: [Alert, Card, ConditionNamePipe, PanelGrid, PlayGame, PoolBar, ConditionsPanel, TemplatesPanel, RecordView, NumberField, RouterLink, SelectField, Spellbook, TranslatePipe],
  selector: 'rw-play-sheet',
  styleUrl: './play-sheet.css',
  templateUrl: './play-sheet.html',
})
export class PlaySheet {
  private readonly api = inject(API);
  private readonly saves = inject(Saves);
  private readonly i18n = inject(I18n);
  private readonly playService = inject(Play);

  readonly occasions: readonly Option[] = rules.rest.map((row) => ({ value: row.key, label: row.label }));
  readonly occasion = signal(rules.rest[0].key);
  readonly meal = signal('');
  readonly item = signal('');
  readonly turns = signal(0);
  readonly passing = signal(1);
  readonly durations = signal<Readonly<Record<string, string>>>({});
  readonly result = signal<Record<string, unknown> | null>(null);
  readonly changed = signal<readonly Change[] | null>(null);
  readonly error = signal('');
  readonly busy = signal(false);
  private readonly rows = signal<readonly Item[]>([]);
  private readonly maxima = signal<Pools>({});

  readonly save = computed(() => this.saves.current());
  readonly game = computed(() => (this.playService.state() === PLAY.Ready ? this.save() : null));
  readonly noGame = computed(() => this.playService.state() === PLAY.NoProfile || (this.playService.state() === PLAY.Ready && this.save() === null));
  readonly actor = computed(() => (this.game()?.session.actor ?? null) as Actor | null);
  readonly pools = computed(() => POOLS.map((key) => ({ key, value: this.actor()?.resources?.[key] ?? 0, max: this.maxima()[key] ?? null, tone: POOL_TONES[key] })));
  readonly conditions = computed(() => this.actor()?.conditions ?? []);
  readonly templates = computed(() => (this.actor()?.templates ?? []) as readonly HeldTemplate[]);
  readonly equipped = computed(() => {
    const actor = this.actor();
    const held = new Map((actor?.inventory ?? []).map((instance) => [instance.id, keyOfRef(instance.base)]));
    return Object.entries(actor?.equipped ?? {}).map(([slot, id]) => ({ slot, item: held.get(id) ?? String(id) }));
  });
  readonly items = computed<readonly Option[]>(() => this.rows().map((row) => ({ value: row.key, label: row.label })));
  readonly meals = computed<readonly Option[]>(() => [
    { value: '', label: this.i18n.translate('play_sheet.no_meal') },
    ...this.rows().filter((row) => row.type === FOOD).map((row) => ({ value: row.key, label: row.label })),
  ]);
  readonly durationOptions = computed<readonly Option[]>(() => [
    { value: '', label: this.i18n.translate('play_sheet.duration_unknown') },
    ...DURATIONS.map((duration) => ({ value: duration, label: this.i18n.translate(`play_sheet.duration.${duration}`) })),
  ]);

  readonly ready: Promise<void>;

  constructor() {
    this.i18n.register('play_sheet', { en, de, es });
    this.ready = this.start();
    effect(() => {
      const id = this.game()?.id;
      untracked(() => {
        if (id) void this.readMaxima();
      });
    });
  }

  private async start(): Promise<void> {
    await this.playService.open().catch((failure) => this.error.set(String(failure)));
    await this.attempt(async () => {
      const listed = await this.api.catalog({ operation: 'list', collection: 'consumables' } as never);
      const rows = (listed.rows ?? []).map((entry) => {
        const row = entry.row as { label?: string; type?: string };
        return { key: keyOfRef(entry.ref), label: row.label ?? keyOfRef(entry.ref), type: row.type ?? '' };
      });
      this.rows.set(rows);
      this.item.set(rows[0]?.key ?? '');
    });
    await this.readMaxima();
  }

  private async readMaxima(): Promise<void> {
    const session = this.game()?.session;
    if (!session) return;
    await this.attempt(async () => this.maxima.set((await this.api.step(session, step(COMMAND.Derived, {}))).result as Pools));
  }

  setDuration(key: string, duration: string): void {
    this.durations.update((all) => ({ ...all, [key]: duration }));
  }

  async rest(): Promise<void> {
    const held = new Set(this.conditions().map((condition) => condition.key));
    const durations = Object.fromEntries(Object.entries(this.durations()).filter(([key]) => held.has(key)));
    await this.play(restStep(this.occasion(), durations, this.meal()));
  }

  async use(): Promise<void> {
    await this.play(consumeStep(this.item(), this.turns()));
  }

  async pass(): Promise<void> {
    await this.play(passStep(Math.max(1, Math.floor(this.passing()) || 1)));
  }

  /** One change in words, in the language, from the keys and numbers the core answered. */
  changeText(change: Change): string {
    const name = (key: string) => this.i18n.translateOr(`play_sheet.condition.${key}`, key);
    switch (change.kind) {
      case CHANGE.Pool:
        return this.i18n.translate('play_sheet.change.pool', { pool: this.i18n.translate(`abbr.${change.pool}`), from: change.from, to: change.to });
      case CHANGE.Gained:
        return this.i18n.translate('play_sheet.change.gained', { name: name(change.key), stacks: change.stacks });
      case CHANGE.Lost:
        return this.i18n.translate('play_sheet.change.lost', { name: name(change.key) });
      case CHANGE.Stacks:
        return this.i18n.translate('play_sheet.change.stacks', { name: name(change.key), from: change.from, to: change.to });
    }
  }

  async play(next: SessionStep): Promise<void> {
    const game = this.game();
    const session: Session | undefined = game?.session;
    if (!session || this.busy()) return;
    const id = game?.id;
    this.busy.set(true);
    this.result.set(null);
    this.changed.set(null);
    await this.attempt(async () => {
      const answer = await this.api.step(session, next);
      if (id) await this.saves.record(id, answer.session);
      this.changed.set(changes(session.actor as Actor, answer.session.actor as Actor));
      this.result.set(inTurns(answer.result) as Record<string, unknown>);
    });
    this.busy.set(false);
  }

  private async attempt(run: () => Promise<void>): Promise<void> {
    this.error.set('');
    try {
      await run();
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
