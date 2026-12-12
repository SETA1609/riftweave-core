// The action menu panel (FE_S08_16): see action-menu.md.
import { Component, computed, effect, inject, input, model, output, signal } from '@angular/core';
import { API, type ActionMenuInput, type ActionMenuResult } from './api';
import { I18n } from './i18n';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { SelectField, type Option } from './ui/select-field';
import de from '../locales/action-menu/de.json';
import en from '../locales/action-menu/en.json';
import es from '../locales/action-menu/es.json';

/** What a hand may hold (ruleset/schemas/schema.json: mainHand, offHand). */
export const MAIN_HANDS = ['empty', 'light', 'one_handed', 'two_handed', 'bow', 'hand_gun', 'long_gun', 'light_thrown'] as const;
export const OFF_HANDS = ['empty', 'shield', 'buckler', 'light_weapon', 'weapon', 'two_handed', 'hand_gun', 'light_thrown'] as const;
export const FEATURE_PREFIX = 'core:feature/';
export const DEFAULT_LOADOUT = { main: 'one_handed', off: 'empty' } as const;

export type MenuEntry = ActionMenuResult['entries'][number];
/** The entry a pick hands to the page: which, of what kind, and what the menu says it costs. */
export type Picked = { key: string; kind: MenuEntry['kind']; ap: number };
export type Group = { kind: MenuEntry['kind']; entries: readonly MenuEntry[] };

/** The entries in the order the menu gave them, one group per kind. */
export function grouped(entries: readonly MenuEntry[]): Group[] {
  const groups: Group[] = [];
  for (const entry of entries) {
    const last = groups.at(-1);
    if (last?.kind === entry.kind) (last.entries as MenuEntry[]).push(entry);
    else groups.push({ kind: entry.kind, entries: [entry] });
  }
  return groups;
}

/** A stored actor's perks (key to rank) as the menu reads them: a ref with its rank. */
export function menuPerks(held: Record<string, number> | undefined): { perk: string; rank: number }[] {
  return Object.entries(held ?? {}).map(([key, rank]) => ({ perk: `${FEATURE_PREFIX}${key}`, rank }));
}

/** A key as words: `full_attack` is `full attack`. */
export function words(key: string): string {
  return key.replaceAll('_', ' ');
}

const options = (hands: readonly string[]): Option[] => hands.map((hand) => ({ value: hand, label: words(hand) }));

@Component({
  imports: [Alert, SelectField, TranslatePipe],
  selector: 'rw-action-menu',
  styleUrl: './action-menu.css',
  templateUrl: './action-menu.html',
})
export class ActionMenu {
  constructor() {
    inject(I18n).register('action_menu', { en, de, es });
    effect(() => void this.load(this.request()));
  }

  private readonly api = inject(API);
  private asked = 0;

  /** The actor as action_menu reads it: attributes, perks, spells, flags. */
  readonly actor = input.required<ActionMenuInput['actor']>();
  /** The AP a turn starts with: the bar's full length. */
  readonly pool = input.required<number>();
  /** The mana left, when the actor has any to show. */
  readonly mana = input<number | null>(null);
  /** The AP left; the panel takes a picked entry's cost off it. */
  readonly ap = model.required<number>();
  readonly picked = output<Picked>();

  readonly main = signal<string>(DEFAULT_LOADOUT.main);
  readonly off = signal<string>(DEFAULT_LOADOUT.off);
  readonly mainOptions = options(MAIN_HANDS);
  readonly offOptions = options(OFF_HANDS);
  readonly menu = signal<ActionMenuResult | null>(null);
  readonly error = signal('');
  readonly groups = computed(() => grouped(this.menu()?.entries ?? []));

  /** The menu's question: no stamina, and the turn has just started so a stance costs its start price. */
  private readonly request = computed<ActionMenuInput>(() => {
    const mana = this.mana();
    return { actor: this.actor(), loadout: { main: this.main(), off: this.off() }, ap: this.ap(), ...(mana === null ? {} : { mana }), turn_start: true };
  });

  private async load(input: ActionMenuInput): Promise<void> {
    const turn = ++this.asked;
    try {
      const answer = await this.api.actionMenu(input);
      if (turn !== this.asked) return;
      this.menu.set(answer);
      this.error.set('');
    } catch (failure) {
      if (turn === this.asked) this.error.set(String(failure));
    }
  }

  pick(entry: MenuEntry): void {
    this.picked.emit({ key: entry.key, kind: entry.kind, ap: entry.ap });
    this.ap.update((left) => Math.max(0, left - entry.ap));
  }
}
