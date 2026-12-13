// See templates-panel.md.
import { Component, computed, inject, input, output, signal } from '@angular/core';
import templates from '../../../../ruleset/data/character_templates/core.json';
import { type SessionStep } from '../api';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';
import { Card } from '../ui/card';
import { SelectField, type Option } from '../ui/select-field';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const TEMPLATE_COMMAND = 'character_template';
export const TEMPLATE_OPERATION = { Take: 'take', Remove: 'remove' } as const;
export const TEMPLATE_PREFIX = 'core:template/';
export const HOW = { Granted: 'granted', OutsideRules: 'outside_rules' } as const;
export const ADDITION = { Attribute: 'attribute', Skill: 'skill', Pool: 'pool', Modifier: 'modifier', Perk: 'perk', Tag: 'tag' } as const;
export const MODIFIER_OPERATION = { Add: 'add', Multiply: 'multiply', Set: 'set', Grant: 'grant' } as const;
export const LEFT_OUT_TARGET = 'sp';
const POOL_TARGETS: ReadonlySet<string> = new Set(['hp', 'mp', 'ap']);
const HOW_KEYS: Readonly<Record<How, string>> = { [HOW.Granted]: 'play_sheet.how_granted', [HOW.OutsideRules]: 'play_sheet.how_outside_rules' };

export type How = (typeof HOW)[keyof typeof HOW];
export type AdditionKind = (typeof ADDITION)[keyof typeof ADDITION];
export type HeldTemplate = { template: string; how: How };

/** One thing a template adds: its kind, its words, its value as text, and whether it costs the character. */
export interface Addition {
  kind: AdditionKind;
  label: string;
  value: string;
  drawback: boolean;
}

/** The fields of a character template row the panel reads. */
export type TemplateRow = {
  key: string;
  label: string;
  attributes?: Record<string, number>;
  skills?: Record<string, number>;
  modifiers?: { target: string; operation: string; value?: number | string | boolean }[];
  perks?: { perk: string; rank?: number }[];
  tags?: string[];
};

const ROWS = templates.character_templates as unknown as TemplateRow[];

function refOf(key: string): string {
  return `${TEMPLATE_PREFIX}${key}`;
}

function tailOf(ref: string): string {
  return ref.slice(ref.lastIndexOf('/') + 1);
}

function wordsOf(text: string): string {
  return text.replaceAll('_', ' ');
}

function signed(value: number): string {
  return value < 0 ? `${value}` : `+${value}`;
}

/** How a modifier's number reads, by its operation; an operation with no entry (grant) reads as nothing. */
const WORDING: Readonly<Record<string, (value: number) => string>> = {
  [MODIFIER_OPERATION.Add]: signed,
  [MODIFIER_OPERATION.Multiply]: (value) => `×${value}`,
  [MODIFIER_OPERATION.Set]: (value) => `=${value}`,
};

/** Whether a modifier's number costs the character, by its operation. */
const COSTS: Readonly<Record<string, (value: number) => boolean>> = {
  [MODIFIER_OPERATION.Add]: (value) => value < 0,
  [MODIFIER_OPERATION.Multiply]: (value) => value < 1,
};

function modifierAddition(modifier: NonNullable<TemplateRow['modifiers']>[number]): Addition {
  const { target, operation, value } = modifier;
  const number = typeof value === 'number' ? value : null;
  return {
    kind: POOL_TARGETS.has(target) ? ADDITION.Pool : ADDITION.Modifier,
    label: wordsOf(target),
    value: number === null ? '' : (WORDING[operation]?.(number) ?? ''),
    drawback: number !== null && (COSTS[operation]?.(number) ?? false),
  };
}

function rankOf(rank: number | undefined): string {
  return rank === undefined || rank === 1 ? '' : `rank ${rank}`;
}

export function takeStep(template: string): SessionStep {
  return { command: TEMPLATE_COMMAND, input: { operation: TEMPLATE_OPERATION.Take, template, by: 'player', outside_rules: true } as unknown as SessionStep['input'] };
}

export function removeStep(template: string): SessionStep {
  return { command: TEMPLATE_COMMAND, input: { operation: TEMPLATE_OPERATION.Remove, template } as unknown as SessionStep['input'] };
}

export function additionsOf(row: TemplateRow): Addition[] {
  const attributes = Object.entries(row.attributes ?? {}).map(([key, value]) => ({ kind: ADDITION.Attribute, label: key, value: signed(value), drawback: value < 0 }));
  const skills = Object.entries(row.skills ?? {}).map(([ref, value]) => ({ kind: ADDITION.Skill, label: wordsOf(tailOf(ref)), value: signed(value), drawback: value < 0 }));
  const modifiers = (row.modifiers ?? []).filter((modifier) => modifier.target !== LEFT_OUT_TARGET).map(modifierAddition);
  const perks = (row.perks ?? []).map((perk) => ({ kind: ADDITION.Perk, label: wordsOf(tailOf(perk.perk)), value: rankOf(perk.rank), drawback: false }));
  const tags = (row.tags ?? []).map((tag) => ({ kind: ADDITION.Tag, label: tag, value: '', drawback: false }));
  return [...attributes, ...skills, ...modifiers, ...perks, ...tags];
}

/** The core's row for a template ref, when the core has one. */
export function rowOf(ref: string): TemplateRow | undefined {
  return ROWS.find((row) => refOf(row.key) === ref);
}

/** A held template's name: its label, or for a ref the core does not know, its key in words. */
export function nameOf(ref: string): string {
  const text = wordsOf(tailOf(ref));
  return rowOf(ref)?.label ?? text.charAt(0).toUpperCase() + text.slice(1);
}

@Component({
  imports: [Card, SelectField, TranslatePipe],
  selector: 'rw-templates-panel',
  templateUrl: './templates-panel.html',
  styleUrl: './templates-panel.css',
})
export class TemplatesPanel {
  private readonly i18n = inject(I18n);
  readonly held = input.required<readonly HeldTemplate[]>();
  readonly busy = input(false);
  readonly act = output<SessionStep>();
  readonly choice = signal('');
  readonly outsideRules = signal(false);

  constructor() {
    this.i18n.register('play_sheet', { en, de, es });
  }

  readonly heldRows = computed(() =>
    this.held().map((item) => {
      const row = rowOf(item.template);
      return { template: item.template, name: nameOf(item.template), howKey: HOW_KEYS[item.how], additions: row ? additionsOf(row) : [] };
    }),
  );

  readonly offered = computed<readonly Option[]>(() => {
    const held = new Set(this.held().map((item) => item.template));
    return ROWS.filter((row) => !held.has(refOf(row.key)))
      .sort((left, right) => left.label.localeCompare(right.label))
      .map((row) => ({ value: refOf(row.key), label: row.label }));
  });

  readonly chosen = computed(() => (this.offered().some((option) => option.value === this.choice()) ? this.choice() : (this.offered()[0]?.value ?? '')));

  readonly preview = computed(() => {
    const row = rowOf(this.chosen());
    return row ? { label: row.label, additions: additionsOf(row) } : null;
  });

  readonly canTake = computed(() => !this.busy() && this.chosen() !== '' && this.outsideRules());

  toggleOutside(event: Event): void {
    this.outsideRules.set((event.target as HTMLInputElement).checked);
  }

  take(): void {
    if (!this.canTake()) return;
    this.act.emit(takeStep(this.chosen()));
    this.outsideRules.set(false);
  }

  remove(template: string): void {
    this.act.emit(removeStep(template));
  }
}
