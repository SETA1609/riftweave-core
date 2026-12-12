// The character page (FE_S08_21): see character-page.md.
import { Component, computed, effect, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { Title } from '@angular/platform-browser';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { faUser } from '@fortawesome/free-solid-svg-icons';
import { API, type Api } from './api';
import { Characters, type SavedCharacter } from './characters';
import { I18n } from './i18n';
import { portraitSource } from './portrait';
import { Saves } from './saves';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { Card } from './ui/card';
import { EntityCard, type EntityNumber } from './ui/entity-card';
import { RecordView } from './ui/record';
import de from '../locales/entity/de.json';
import en from '../locales/entity/en.json';
import es from '../locales/entity/es.json';

export const CHARACTER_ID = 'id';
export const PLAY_ROUTE = '/play/character';
/** The attributes in the sheet's order. */
const ATTRIBUTES = ['str', 'per', 'end', 'int', 'wil', 'agi', 'cha', 'lck'] as const;
/** What the sheet shows of a stored actor, in this order. */
export const SHEET_PARTS = ['skills', 'perks', 'spells', 'equipment'] as const;
type Derived = Awaited<ReturnType<Api['derived']>>;

/** The parts of a stored actor the sheet shows, left out when the actor has none. */
export function sheetOf(data: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(SHEET_PARTS.filter((part) => data[part] !== undefined).map((part) => [part, data[part]]));
}

@Component({
  imports: [Alert, Card, EntityCard, RecordView, RouterLink, TranslatePipe],
  selector: 'rw-character-page',
  styleUrl: './character-page.css',
  templateUrl: './character-page.html',
})
export class CharacterPage {
  constructor() {
    inject(I18n).register('entity', { en, de, es });
    effect(() => void this.load(this.params()?.get(CHARACTER_ID) ?? ''));
  }

  private readonly api = inject(API);
  private readonly characters = inject(Characters);
  private readonly saves = inject(Saves);
  private readonly router = inject(Router);
  private readonly title = inject(Title);
  private readonly route = inject(ActivatedRoute);

  readonly params = toSignal(this.route.paramMap, { initialValue: this.route.snapshot.paramMap });
  readonly saved = signal<SavedCharacter | null | undefined>(undefined);
  readonly derived = signal<Derived | null>(null);
  readonly error = signal('');
  readonly silhouette = faUser;

  readonly missing = computed(() => this.saved() === null);
  readonly portrait = computed(() => portraitSource(this.saved()?.character.portrait));
  readonly sheet = computed(() => sheetOf((this.saved()?.data ?? {}) as Record<string, unknown>));
  readonly attributes = computed<EntityNumber[]>(() => {
    const values = (this.saved()?.data.attributes ?? {}) as Record<string, number>;
    return ATTRIBUTES.filter((key) => key in values).map((key) => ({ label: `abbr.${key}`, value: values[key] }));
  });
  readonly numbers = computed<EntityNumber[] | null>(() => this.fields(['hp', 'ap', 'initiative']));
  readonly pools = computed<EntityNumber[] | null>(() => this.fields(['hp', 'mp']));

  private fields(keys: readonly (keyof Derived)[]): EntityNumber[] | null {
    const derived = this.derived();
    return derived ? keys.map((key) => ({ label: `abbr.${key}`, value: derived[key] as number })) : null;
  }

  /** The character by the id in the URL, from the saved characters; an id none has is not found. */
  private async load(id: string): Promise<void> {
    await this.characters.load().catch(() => undefined);
    const found = this.characters.list().find((one) => one.character.id === id) ?? null;
    this.saved.set(found);
    if (!found) return;
    this.title.setTitle(found.character.name);
    try {
      this.derived.set(await this.api.derived({ attributes: found.data.attributes, level: found.data.level } as never));
    } catch (failure) {
      this.error.set(String(failure));
    }
  }

  /** Begin a game as this character and go to its sheet. */
  async playAs(): Promise<void> {
    const saved = this.saved();
    if (!saved) return;
    try {
      await this.saves.begin(saved.character.name, await this.api.startSession(saved.data));
      await this.router.navigateByUrl(PLAY_ROUTE);
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
