// See roll-target.md.
import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { API, type ResolutionInput, type ResolutionResult } from '../api';
import { I18n } from '../i18n';
import { rollD100 } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { NumberField } from './number-field';
import de from '../../locales/roll-target/de.json';
import en from '../../locales/roll-target/en.json';
import es from '../../locales/roll-target/es.json';

/** The roll the page asks the core with only to read the target; it is never shown as a roll. */
export const TARGET_PROBE_ROLL = 50;
/** The tags the core gives that outrank a pass or a fail, strongest first. */
export const OUTCOME_TAGS = ['fumble', 'crit'] as const;
export const OUTCOME = { Pass: 'pass', Fail: 'fail' } as const;
export const SITUATION_SOURCE = 'situation:';

export type Situational = { readonly key: string; readonly label: string; readonly value: number };
export type Request = Omit<ResolutionInput, 'roll'>;
export type Rolled = ResolutionResult & { roll: number };
export type Outcome = (typeof OUTCOME)[keyof typeof OUTCOME] | (typeof OUTCOME_TAGS)[number];

/** The word under a result: a tag the core gave, else pass or fail by its success. */
export function outcomeOf(result: { success?: boolean; tags?: readonly string[] }): Outcome {
  const tag = OUTCOME_TAGS.find((one) => result.tags?.includes(one));
  return tag ?? (result.success ? OUTCOME.Pass : OUTCOME.Fail);
}

@Component({
  imports: [NumberField, TranslatePipe],
  selector: 'rw-roll-target',
  styleUrl: './roll-target.css',
  templateUrl: './roll-target.html',
})
export class RollTarget {
  constructor() {
    inject(I18n).register('roll_target', { en, de, es });
    effect(() => void this.probe(this.body()));
  }

  private readonly api = inject(API);
  private asked = 0;

  /** The check as the `resolution` command reads it, without the roll. */
  readonly request = input.required<Request>();
  /** Modifiers a table may press on or off; each adds a `situation:<key>` modifier to the request. */
  readonly situational = input<readonly Situational[]>([]);
  /** Where a roll comes from; the browser's generator unless a spec gives one. */
  readonly roller = input<() => number>(rollD100);
  readonly resolved = output<Rolled>();

  readonly active = signal<readonly string[]>([]);
  readonly target = signal<number | null>(null);
  readonly rolled = signal<Rolled | null>(null);
  readonly manual = signal(50);
  readonly error = signal('');

  readonly base = computed(() => (this.request().actor as { skills?: Record<string, number> }).skills?.[this.request().skill ?? ''] ?? 0);
  readonly modifiers = computed(() => (this.request().modifiers ?? []) as readonly { value: number; source?: string }[]);
  /** The request with the pressed situations added: what the core is asked. */
  readonly body = computed<Request>(() => {
    const pressed = this.situational().filter((one) => this.active().includes(one.key)).map((one) => ({ target: this.request().skill, operation: 'add', value: one.value, source: `${SITUATION_SOURCE}${one.key}` }));
    return { ...this.request(), modifiers: [...(this.request().modifiers ?? []), ...pressed] } as Request;
  });
  readonly shown = computed(() => this.body().modifiers as readonly { value: number; source?: string }[]);
  readonly outcome = computed(() => (this.rolled() ? outcomeOf(this.rolled() as Rolled) : null));

  isActive(key: string): boolean {
    return this.active().includes(key);
  }

  toggle(key: string): void {
    this.active.update((all) => (all.includes(key) ? all.filter((one) => one !== key) : [...all, key]));
  }

  /** The target for the check as it stands, from the core; an older answer that comes late is dropped. */
  private async probe(body: Request): Promise<void> {
    const turn = ++this.asked;
    this.rolled.set(null);
    try {
      const answer = await this.api.resolution({ ...body, roll: TARGET_PROBE_ROLL } as ResolutionInput);
      if (turn !== this.asked) return;
      this.target.set(answer.target);
      this.error.set('');
    } catch (failure) {
      if (turn === this.asked) this.error.set(String(failure));
    }
  }

  /** Roll the check: the browser's d100, or the one given, through the core. */
  async roll(value: number = this.roller()()): Promise<void> {
    const turn = ++this.asked;
    try {
      const answer = await this.api.resolution({ ...this.body(), roll: value } as ResolutionInput);
      if (turn !== this.asked) return;
      const result: Rolled = { ...answer, roll: value };
      this.target.set(answer.target);
      this.rolled.set(result);
      this.resolved.emit(result);
    } catch (failure) {
      if (turn === this.asked) this.error.set(String(failure));
    }
  }
}
