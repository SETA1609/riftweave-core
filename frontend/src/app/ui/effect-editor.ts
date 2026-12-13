// See effect-editor.md.
import { Component, inject, input, model, output } from '@angular/core';
import { TranslatePipe } from '../translate-pipe';
import { I18n } from '../i18n';
import { isInstant, secondsOf, turnsOf } from '../turns';
import { NumberField } from './number-field';
import { type Option, SelectField } from './select-field';
import { TextField } from './text-field';
import de from '../../locales/spells/de.json';
import en from '../../locales/spells/en.json';
import es from '../../locales/spells/es.json';

export const TARGETS = ['self', 'touch', 'ranged', 'area', 'world'] as const;
export const DEFAULT_TARGET = 'ranged';
export const EFFECT_FIELD = { Effect: 'effect', Magnitude: 'magnitude', Target: 'target', Radius: 'radius' } as const;
export type EffectField = (typeof EFFECT_FIELD)[keyof typeof EFFECT_FIELD];
export type AppliedEffect = { effect: string; magnitude?: number; duration?: number; target?: string; radius?: number; [field: string]: unknown };

export function effectTurns(effect: AppliedEffect): number {
  return isInstant(effect.duration) ? 0 : turnsOf(effect.duration as number);
}

export function withTurns(effect: AppliedEffect, turns: number): AppliedEffect {
  const { duration: _seconds, ...rest } = effect;
  return turns > 0 ? { ...rest, duration: secondsOf(turns) } : rest;
}

export function newEffect(ref: string): AppliedEffect {
  return { effect: ref, magnitude: 1, target: DEFAULT_TARGET };
}

@Component({
  selector: 'rw-effect-editor',
  imports: [NumberField, SelectField, TextField, TranslatePipe],
  templateUrl: './effect-editor.html',
  styleUrl: './effect-editor.css',
})
export class EffectEditor {
  readonly number = input.required<number>();
  readonly effect = model.required<AppliedEffect>();
  readonly remove = output<void>();
  protected readonly FIELD = EFFECT_FIELD;
  protected readonly turns = effectTurns;
  protected readonly targetOptions: readonly Option[] = TARGETS.map((target) => ({ value: target, label: target }));

  constructor() {
    inject(I18n).register('spells', { en, de, es });
  }

  set(field: EffectField, value: string | number): void {
    this.effect.set({ ...this.effect(), [field]: value });
  }

  setTurns(turns: number): void {
    this.effect.set(withTurns(this.effect(), turns));
  }
}
