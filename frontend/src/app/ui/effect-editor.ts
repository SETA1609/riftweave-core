// See effect-editor.md.
import { Component, model, input, output } from '@angular/core';

export const TARGETS = ['self', 'touch', 'ranged', 'area', 'world'] as const;
export const DEFAULT_TARGET = 'ranged';
export const EFFECT_FIELD = { Effect: 'effect', Magnitude: 'magnitude', Target: 'target', Radius: 'radius' } as const;
export type EffectField = (typeof EFFECT_FIELD)[keyof typeof EFFECT_FIELD];
export type AppliedEffect = { effect: string; magnitude?: number; duration?: number; target?: string; radius?: number; [field: string]: unknown };

export function effectTurns(_effect: AppliedEffect): number {
  throw new Error('not implemented');
}

export function withTurns(_effect: AppliedEffect, _turns: number): AppliedEffect {
  throw new Error('not implemented');
}

export function newEffect(_ref: string): AppliedEffect {
  throw new Error('not implemented');
}

@Component({
  selector: 'rw-effect-editor',
  templateUrl: './effect-editor.html',
  styleUrl: './effect-editor.css',
})
export class EffectEditor {
  readonly number = input.required<number>();
  readonly effect = model.required<AppliedEffect>();
  readonly remove = output<void>();

  set(_field: EffectField, _value: string | number): void {
    throw new Error('not implemented');
  }

  setTurns(_turns: number): void {
    throw new Error('not implemented');
  }
}
