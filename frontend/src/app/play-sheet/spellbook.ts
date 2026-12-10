// See spellbook.md.
import { Component, computed, inject, input, output, signal } from '@angular/core';
import { API, type Api, type AuthorResult, type SessionStep, type StoredActor } from '../api';
import { rollD100 } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { NumberField } from '../ui/number-field';
import { SelectField, type Option } from '../ui/select-field';

export const COMMAND = { Casting: 'casting', Spellcraft: 'spellcraft' } as const;
export const SPELLCRAFT = { Learn: 'learn', Research: 'research', Craft: 'craft' } as const;
export const ARMOR = ['none', 'light', 'medium', 'heavy'] as const;
export const SHIELDS = ['none', 'buckler', 'standard', 'tower'] as const;
export const TARGETS = ['ranged', 'self', 'touch', 'area', 'world'] as const;
export const EFFECT_PREFIX = 'core:effect/';
export const FEATURE_PREFIX = 'core:feature/';
const SKILL_SUFFIX = '_magic';

export type SpellListRow = { readonly key: string; readonly label: string; readonly color: string; readonly mana: number | null };

export function manaByKey(_answer: AuthorResult | null): Readonly<Record<string, number | null>> {
  throw new Error('not implemented');
}

export function casterSkills(_api: Api, _actor: StoredActor, _color: string): Promise<Record<string, number>> {
  throw new Error('not implemented');
}

type Entry = { key: string; ref: string; label: string; color: string };
type Crafted = { effect: string; magnitude: number; target: string };
type Caster = StoredActor & { spells?: string[]; known_effects?: string[]; flags?: string[]; perks?: Record<string, number>; inventory?: { base: string }[] };

function plain(values: readonly string[]): Option[] {
  return values.map((value) => ({ value, label: value }));
}

function step(command: string, input: Record<string, unknown>): SessionStep {
  return { command, input: input as SessionStep['input'] };
}

@Component({
  imports: [Alert, Card, NumberField, SelectField, TranslatePipe],
  selector: 'rw-spellbook',
  styleUrl: './spellbook.css',
  templateUrl: './spellbook.html',
})
export class Spellbook {
  private readonly api = inject(API);
  readonly actor = input.required<unknown>();
  readonly busy = input(false);
  readonly linked = input(true);
  readonly act = output<SessionStep>();

  readonly armors = plain(ARMOR);
  readonly shields = plain(SHIELDS);
  readonly targets = plain(TARGETS);
  readonly spell = signal('');
  readonly newSpell = signal('');
  readonly effect = signal('');
  readonly roll = signal(50);
  readonly armor = signal<string>(ARMOR[0]);
  readonly shield = signal<string>(SHIELDS[0]);
  readonly magnitude = signal(1);
  readonly target = signal<string>(TARGETS[0]);
  readonly recipe = signal<readonly Crafted[]>([]);
  readonly error = signal('');
  private readonly spells = signal<readonly Entry[]>([]);
  private readonly effects = signal<readonly Entry[]>([]);
  private readonly caster = computed(() => this.actor() as Caster);
  readonly rows = computed<readonly SpellListRow[]>(() => []);

  readonly known = computed(() => this.options(this.spells().filter((entry) => this.caster().spells?.includes(entry.key))));
  readonly unknown = computed(() => this.options(this.spells().filter((entry) => !this.caster().spells?.includes(entry.key))));
  readonly effectOptions = computed<readonly Option[]>(() => this.effects().map((entry) => ({ value: entry.ref, label: entry.label })));
  /** The spell picked, or the first known one. */
  readonly picked = computed(() => this.choice(this.spell(), this.known()));
  readonly pickedNew = computed(() => this.choice(this.newSpell(), this.unknown()));

  readonly ready: Promise<void> = this.attempt(async () => {
    const [spells, effects] = await Promise.all([this.list('spells'), this.list('effects')]);
    this.spells.set(spells);
    this.effects.set(effects);
    this.effect.set(effects[0]?.ref ?? '');
  });

  private async list(collection: string): Promise<Entry[]> {
    const listed = await this.api.catalog({ operation: 'list', collection } as never);
    return (listed.rows ?? []).map(({ ref, row }) => {
      const { label, color } = row as { label?: string; color?: string };
      const key = ref.slice(ref.lastIndexOf('/') + 1);
      return { key, ref, label: label ?? key, color: color ?? '' };
    });
  }

  private options(entries: readonly Entry[]): Option[] {
    return entries.map((entry) => ({ value: entry.key, label: entry.label }));
  }

  private choice(chosen: string, options: readonly Option[]): string {
    return options.some((option) => option.value === chosen) ? chosen : (options[0]?.value ?? '');
  }

  rollDice(): void {
    this.roll.set(rollD100());
  }

  async cast(key?: string): Promise<void> {
    const entry = this.spells().find((one) => one.key === (key ?? this.picked()));
    if (!entry) return;
    await this.attempt(async () => {
      const actor = this.caster();
      this.act.emit(step(COMMAND.Casting, {
        spell: entry.key,
        roll: this.roll(),
        caster: {
          skills: await this.skills(entry.color),
          flags: actor.flags ?? [],
          perks: Object.keys(actor.perks ?? {}).map((key) => `${FEATURE_PREFIX}${key}`),
          reagents: (actor.inventory ?? []).map((instance) => instance.base),
          armor: this.armor(),
          shield: this.shield(),
        },
      }));
    });
  }

  learn(): void {
    if (this.pickedNew()) this.act.emit(step(COMMAND.Spellcraft, { operation: SPELLCRAFT.Learn, spell: this.pickedNew(), caster: {} }));
  }

  async research(): Promise<void> {
    const entry = this.effects().find((one) => one.ref === this.effect());
    if (!entry) return;
    await this.attempt(async () => {
      this.act.emit(step(COMMAND.Spellcraft, { operation: SPELLCRAFT.Research, effect: entry.ref, roll: this.roll(), caster: await this.crafter(entry.color) }));
    });
  }

  add(): void {
    this.recipe.update((all) => [...all, { effect: this.effect(), magnitude: this.magnitude(), target: this.target() }]);
  }

  clear(): void {
    this.recipe.set([]);
  }

  async craft(): Promise<void> {
    const first = this.effects().find((one) => one.ref === this.recipe()[0]?.effect);
    if (!first) return;
    await this.attempt(async () => {
      this.act.emit(step(COMMAND.Spellcraft, { operation: SPELLCRAFT.Craft, spell: { color: first.color, effects: this.recipe() }, caster: await this.crafter(first.color) }));
    });
  }

  private async crafter(color: string): Promise<Record<string, unknown>> {
    const actor = this.caster();
    return { known: (actor.known_effects ?? []).map((key) => `${EFFECT_PREFIX}${key}`), skills: await this.skills(color), attributes: actor.attributes };
  }

  /** The actor's written skills, with the color's skill as the core reads it. */
  private async skills(color: string): Promise<Record<string, number>> {
    const actor = this.caster();
    if (!color) return { ...actor.skills };
    const key = `${color}${SKILL_SUFFIX}`;
    return { ...actor.skills, [key]: await this.api.readSkill(actor, key) };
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
