// See spellbook-page.md.
import { Component, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { API, type Session, type SessionStep, type StoredActor } from '../api';
import { I18n } from '../i18n';
import { Saves, rollD100 } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { inTurns } from '../turns';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { CostCard, costOf } from '../ui/cost-card';
import { EffectEditor, newEffect, type AppliedEffect } from '../ui/effect-editor';
import { NumberField } from '../ui/number-field';
import { PanelGrid } from '../ui/panel-grid';
import { RecordView } from '../ui/record';
import { SelectField, type Option } from '../ui/select-field';
import { Spellbook, casterSkills } from './spellbook';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';
import spellsDe from '../../locales/spells/de.json';
import spellsEn from '../../locales/spells/en.json';
import spellsEs from '../../locales/spells/es.json';

export const COMMAND = { Spellcraft: 'spellcraft' } as const;
export const SPELLCRAFT = { Learn: 'learn', Research: 'research', Craft: 'craft' } as const;
export const EFFECT_PREFIX = 'core:effect/';
const SPELL_PREFIX = 'core:spell/';

type Entry = { key: string; ref: string; label: string; color: string };
type Caster = StoredActor & { spells?: string[]; known_effects?: string[] };

function step(command: string, input: Record<string, unknown>): SessionStep {
  return { command, input: input as SessionStep['input'] };
}

function keyOfRef(ref: string, prefix: string): string {
  return ref.startsWith(prefix) ? ref.slice(prefix.length) : ref.slice(ref.lastIndexOf('/') + 1);
}

@Component({
  imports: [Alert, Card, CostCard, EffectEditor, NumberField, PanelGrid, RecordView, RouterLink, SelectField, Spellbook, TranslatePipe],
  selector: 'rw-spellbook-page',
  styleUrl: './spellbook-page.css',
  templateUrl: './spellbook-page.html',
})
export class SpellbookPage {
  private readonly api = inject(API);
  private readonly saves = inject(Saves);
  private readonly i18n = inject(I18n);

  constructor() {
    this.i18n.register('play_sheet', { en, de, es });
    this.i18n.register('spells', { en: spellsEn, de: spellsDe, es: spellsEs });
  }

  readonly newSpell = signal('');
  readonly effect = signal('');
  readonly roll = signal(50);
  readonly picked = signal('');
  readonly recipe = signal<readonly AppliedEffect[]>([]);
  readonly result = signal<Record<string, unknown> | null>(null);
  readonly error = signal('');
  readonly busy = signal(false);
  private readonly crafted = signal<unknown>(null);
  private readonly spells = signal<readonly Entry[]>([]);
  private readonly effects = signal<readonly Entry[]>([]);
  readonly save = computed(() => this.saves.current());
  readonly actor = computed(() => (this.save()?.session.actor ?? null) as Caster | null);
  readonly unknown = computed<readonly Option[]>(() => this.spells()
    .filter((entry) => !this.actor()?.spells?.includes(entry.key))
    .map((entry) => ({ value: entry.key, label: entry.label })));
  readonly effectOptions = computed<readonly Option[]>(() => this.effects().map((entry) => ({ value: entry.ref, label: entry.label })));
  readonly pickedNew = computed(() => {
    const chosen = this.newSpell();
    return this.unknown().some((option) => option.value === chosen) ? chosen : (this.unknown()[0]?.value ?? '');
  });
  readonly cost = computed(() => costOf(this.crafted()));

  readonly ready: Promise<void> = this.attempt(async () => {
    const [spells, effects] = await Promise.all([this.list('spells', SPELL_PREFIX), this.list('effects', EFFECT_PREFIX)]);
    this.spells.set(spells);
    this.effects.set(effects);
    this.effect.set(effects[0]?.ref ?? '');
    this.picked.set(effects[0]?.ref ?? '');
  });

  private async list(collection: string, prefix: string): Promise<Entry[]> {
    const listed = await this.api.catalog({ operation: 'list', collection } as never);
    return (listed.rows ?? []).map(({ ref, row }) => {
      const { label, color } = row as { label?: string; color?: string };
      const key = keyOfRef(ref, prefix);
      return { key, ref, label: label ?? key, color: color ?? '' };
    });
  }

  rollDice(): void {
    this.roll.set(rollD100());
  }

  async learn(): Promise<void> {
    const spell = this.pickedNew();
    if (spell) await this.play(step(COMMAND.Spellcraft, { operation: SPELLCRAFT.Learn, spell, caster: {} }));
  }

  async research(): Promise<void> {
    const entry = this.effects().find((one) => one.ref === this.effect());
    if (!entry) return;
    await this.submit(async () => step(COMMAND.Spellcraft, { operation: SPELLCRAFT.Research, effect: entry.ref, roll: this.roll(), caster: await this.crafter(entry.color) }), false);
  }

  addEffect(): void {
    const ref = this.picked();
    if (ref) this.recipe.update((all) => [...all, newEffect(ref)]);
  }

  setEffect(index: number, effect: AppliedEffect): void {
    this.recipe.update((all) => all.map((one, at) => (at === index ? effect : one)));
  }

  removeEffect(index: number): void {
    this.recipe.update((all) => all.filter((_, at) => at !== index));
  }

  clear(): void {
    this.recipe.set([]);
    this.crafted.set(null);
  }

  async craft(): Promise<void> {
    const first = this.effects().find((one) => one.ref === this.recipe()[0]?.effect);
    if (!first) return;
    await this.submit(async () => step(COMMAND.Spellcraft, { operation: SPELLCRAFT.Craft, spell: { color: first.color, effects: this.recipe() }, caster: await this.crafter(first.color) }), true);
  }

  async play(next: SessionStep): Promise<void> {
    await this.submit(async () => next, false);
  }

  private async crafter(color: string): Promise<Record<string, unknown>> {
    const actor = this.actor();
    if (!actor) throw new Error('no game in play');
    return { known: (actor.known_effects ?? []).map((key) => `${EFFECT_PREFIX}${key}`), skills: await casterSkills(this.api, actor, color), attributes: actor.attributes };
  }

  private async submit(build: () => Promise<SessionStep>, feedsCost: boolean): Promise<void> {
    const session: Session | undefined = this.save()?.session;
    if (!session || this.busy()) return;
    this.busy.set(true);
    this.result.set(null);
    this.error.set('');
    try {
      const answer = await this.api.step(session, await build());
      await this.saves.record(answer.session);
      this.result.set(inTurns(answer.result) as Record<string, unknown>);
      if (feedsCost) this.crafted.set(answer.result);
    } catch (failure) {
      this.error.set(String(failure));
    } finally {
      this.busy.set(false);
    }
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
