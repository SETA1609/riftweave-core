// See spellbook.md.
import { Component, computed, inject, input, output, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { API, type Api, type AuthorResult, type SessionStep, type StoredActor } from '../api';
import { I18n } from '../i18n';
import { rollD100 } from '../saves';
import { AUTHOR, SPELL_KIND, authorInput } from '../spells';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { NumberField } from '../ui/number-field';
import { SelectField, type Option } from '../ui/select-field';
import { SpellRow } from '../ui/spell-row';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const COMMAND = { Casting: 'casting', Spellcraft: 'spellcraft' } as const;
export const SPELLCRAFT = { Learn: 'learn', Research: 'research', Craft: 'craft' } as const;
export const ARMOR = ['none', 'light', 'medium', 'heavy'] as const;
export const SHIELDS = ['none', 'buckler', 'standard', 'tower'] as const;
export const EFFECT_PREFIX = 'core:effect/';
export const FEATURE_PREFIX = 'core:feature/';
const SKILL_SUFFIX = '_magic';

export type SpellListRow = { readonly key: string; readonly label: string; readonly color: string; readonly mana: number | null };

export function manaByKey(answer: AuthorResult | null): Readonly<Record<string, number | null>> {
  if (!answer) return {};
  return Object.fromEntries((answer.spells ?? []).map((spell) => [spell.key, spell.cost?.mana ?? null]));
}

export async function casterSkills(api: Api, actor: StoredActor, color: string): Promise<Record<string, number>> {
  if (!color) return { ...actor.skills };
  const key = `${color}${SKILL_SUFFIX}`;
  return { ...actor.skills, [key]: await api.readSkill(actor, key) };
}

type Entry = { key: string; label: string; color: string; row: unknown };
type Caster = StoredActor & { spells?: string[]; flags?: string[]; perks?: Record<string, number>; inventory?: { base: string }[] };

function plain(values: readonly string[]): Option[] {
  return values.map((value) => ({ value, label: value }));
}

function step(command: string, input: Record<string, unknown>): SessionStep {
  return { command, input: input as SessionStep['input'] };
}

@Component({
  imports: [Alert, Card, NumberField, RouterLink, SelectField, SpellRow, TranslatePipe],
  selector: 'rw-spellbook',
  styleUrl: './spellbook.css',
  templateUrl: './spellbook.html',
})
export class Spellbook {
  private readonly api = inject(API);
  private readonly i18n = inject(I18n);
  readonly actor = input.required<unknown>();
  readonly busy = input(false);
  readonly linked = input(true);
  readonly act = output<SessionStep>();

  constructor() {
    this.i18n.register('play_sheet', { en, de, es });
  }

  readonly armors = plain(ARMOR);
  readonly shields = plain(SHIELDS);
  readonly roll = signal(50);
  readonly armor = signal<string>(ARMOR[0]);
  readonly shield = signal<string>(SHIELDS[0]);
  readonly error = signal('');
  private readonly spells = signal<readonly Entry[]>([]);
  private readonly mana = signal<Readonly<Record<string, number | null>>>({});
  private readonly caster = computed(() => this.actor() as Caster);
  private readonly known = computed(() => this.spells().filter((entry) => this.caster().spells?.includes(entry.key)));
  readonly rows = computed<readonly SpellListRow[]>(() =>
    this.known().map((entry) => ({ key: entry.key, label: entry.label, color: entry.color, mana: this.mana()[entry.key] ?? null })));

  readonly ready: Promise<void> = this.attempt(async () => {
    this.spells.set(await this.list());
    if (!this.known().length) return;
    const answer = await this.api.author(authorInput({ kind: SPELL_KIND, operation: AUTHOR.Check, spells: this.known().map((entry) => entry.row) }));
    this.mana.set(manaByKey(answer));
  });

  private async list(): Promise<Entry[]> {
    const listed = await this.api.catalog({ operation: 'list', collection: 'spells' } as never);
    return (listed.rows ?? []).map(({ ref, row }) => {
      const { label, color } = row as { label?: string; color?: string };
      const key = ref.slice(ref.lastIndexOf('/') + 1);
      return { key, label: label ?? key, color: color ?? '', row };
    });
  }

  rollDice(): void {
    this.roll.set(rollD100());
  }

  async cast(key: string): Promise<void> {
    const entry = this.known().find((one) => one.key === key);
    if (!entry) return;
    await this.attempt(async () => {
      const actor = this.caster();
      this.act.emit(step(COMMAND.Casting, {
        spell: entry.key,
        roll: this.roll(),
        caster: {
          skills: await casterSkills(this.api, actor, entry.color),
          flags: actor.flags ?? [],
          perks: Object.keys(actor.perks ?? {}).map((perk) => `${FEATURE_PREFIX}${perk}`),
          reagents: (actor.inventory ?? []).map((instance) => instance.base),
          armor: this.armor(),
          shield: this.shield(),
        },
      }));
    });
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
