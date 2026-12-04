// See combat-support.md.
import { inject } from '@angular/core';
import { API } from '../api';
import { Attempt } from '../attack-panels/attempt';
import type { Option } from '../ui/select-field';

export const PERK_PREFIX = 'core:feature/';
export const SKILL_PREFIX = 'core:skill/';

export function plain(values: readonly string[]): Option[] {
  return values.map((value) => ({ value, label: value }));
}

export function listed(text: string): string[] {
  return text.split(',').map((one) => one.trim()).filter(Boolean);
}

export abstract class Block {
  private readonly api = inject(API);
  readonly answer = new Attempt<Record<string, unknown>>();
  abstract readonly command: string;
  abstract request(): Record<string, unknown>;

  send(): Promise<void> {
    return this.answer.run(() => this.api.command(this.command, this.request()));
  }
}
