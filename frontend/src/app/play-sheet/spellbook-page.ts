// See spellbook-page.md.
import { Component, computed, signal } from '@angular/core';
import type { SessionStep } from '../api';
import type { SpellCost } from '../ui/cost-card';
import type { AppliedEffect } from '../ui/effect-editor';
import type { Option } from '../ui/select-field';

export const SPELLCRAFT = { Learn: 'learn', Research: 'research', Craft: 'craft' } as const;
export const EFFECT_PREFIX = 'core:effect/';

@Component({
  selector: 'rw-spellbook-page',
  styleUrl: './spellbook-page.css',
  templateUrl: './spellbook-page.html',
})
export class SpellbookPage {
  readonly newSpell = signal('');
  readonly effect = signal('');
  readonly roll = signal(50);
  readonly picked = signal('');
  readonly recipe = signal<readonly AppliedEffect[]>([]);
  readonly result = signal<Record<string, unknown> | null>(null);
  readonly error = signal('');
  readonly busy = signal(false);
  readonly actor = computed<unknown>(() => null);
  readonly unknown = computed<readonly Option[]>(() => []);
  readonly effectOptions = computed<readonly Option[]>(() => []);
  readonly pickedNew = computed(() => '');
  readonly cost = computed<SpellCost | null>(() => null);
  readonly ready: Promise<void> = Promise.resolve();

  rollDice(): void {
    throw new Error('not implemented');
  }

  async learn(): Promise<void> {
    throw new Error('not implemented');
  }

  async research(): Promise<void> {
    throw new Error('not implemented');
  }

  addEffect(): void {
    throw new Error('not implemented');
  }

  setEffect(_index: number, _effect: AppliedEffect): void {
    throw new Error('not implemented');
  }

  removeEffect(_index: number): void {
    throw new Error('not implemented');
  }

  clear(): void {
    throw new Error('not implemented');
  }

  async craft(): Promise<void> {
    throw new Error('not implemented');
  }

  async play(_next: SessionStep): Promise<void> {
    throw new Error('not implemented');
  }
}
