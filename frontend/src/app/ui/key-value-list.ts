// A two-column table of named values, such as a sheet's derived stats.
import { Component, computed, input } from '@angular/core';
import { inTurns } from '../turns';

/** Stamina (`sp`) is for real-time games: the core keeps it, and no page of the web app shows it (FE_S25_12). */
const STAMINA = ['sp', 'stamina'];

/** A value without its stamina fields, at any depth. */
export function withoutStamina(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(withoutStamina);
  if (typeof value !== 'object' || value === null) return value;
  return Object.fromEntries(Object.entries(value).filter(([key]) => !STAMINA.includes(key)).map(([key, inner]) => [key, withoutStamina(inner)]));
}

@Component({ selector: 'rw-key-value-list', templateUrl: './key-value-list.html', styleUrl: './key-value-list.css' })
export class KeyValueList {
  readonly entries = input.required<Readonly<Record<string, unknown>>>();
  readonly rows = computed(() => Object.entries(withoutStamina(inTurns(this.entries())) as Record<string, unknown>));

  shown(value: unknown): string {
    return typeof value === 'string' ? value : JSON.stringify(value);
  }
}
