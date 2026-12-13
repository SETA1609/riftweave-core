// The character list (FE_S07_04, docs/backend/files.md#the-character-list): the characters saved in
// this browser with who changed them last, and the hand-off between a player and the GM as files.
// An import follows the sync rule; a lower revision is refused and a diverged one asks, in the page.
import { Component, PendingTasks, computed, effect, inject, signal } from '@angular/core';
import { faUser } from '@fortawesome/free-solid-svg-icons';
import { DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { AUTHOR, Characters, OUTCOME, SIDE, SUMMARY_SORT, type ImportReport, type SavedCharacter, type Side, type SummarySort } from './characters';
import { API, type Api } from './api';
import { portraitFrom, portraitSource } from './portrait';
import { EntityCard, type EntityNumber } from './ui/entity-card';
import { PRINT_STATE, download, printPage, sheetPrint, type PrintState } from './files';
import { I18n, type Said } from './i18n';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { Card } from './ui/card';
import { TextField } from './ui/text-field';
import { NumberField } from './ui/number-field';
import { SelectField } from './ui/select-field';
import { type Option } from './ui/select-field';
import { NO_ROSTER_FILTER, refWord, rosterOptions, rosterRows, type RosterField, type RosterFilter } from './roster';
import entityDe from '../locales/entity/de.json';
import entityEn from '../locales/entity/en.json';
import entityEs from '../locales/entity/es.json';
import de from '../locales/characters/de.json';
import en from '../locales/characters/en.json';
import es from '../locales/characters/es.json';

/** Words that come from the store or the core, shown as they came. */
function asIs(text: string): Said {
  return { key: 'characters.as_is', values: { text } };
}

type Derived = Awaited<ReturnType<Api['derived']>>;

/** The attributes in the sheet's order, and how many skills a card shows. */
const ATTRIBUTES = ['str', 'per', 'end', 'int', 'wil', 'agi', 'cha', 'lck'] as const;
const SHOWN_SKILLS = 6;

/** The locale key of each sort's name in the filter bar. */
const SORT_LABEL: Record<SummarySort, string> = {
  [SUMMARY_SORT.Name]: 'characters.sort_name',
  [SUMMARY_SORT.Level]: 'characters.sort_level',
  [SUMMARY_SORT.ChangedAt]: 'characters.sort_changed',
};

/** The numbers of a derived result under their abbreviations. */
function numbersOf(derived: Derived | undefined, fields: readonly (keyof Derived)[]): EntityNumber[] | null {
  return derived ? fields.map((field) => ({ label: `abbr.${field}`, value: derived[field] as number })) : null;
}

@Component({
  imports: [DatePipe, Alert, Card, EntityCard, NumberField, RouterLink, SelectField, TextField, TranslatePipe],
  selector: 'rw-character-list',
  styleUrl: './character-list.css',
  templateUrl: './character-list.html',
})
export class CharacterList {
  readonly characters = inject(Characters);
  private readonly api = inject(API);
  readonly printState = PRINT_STATE;
  /** For the template: the sides a divergence keeps, and who changed a character. */
  readonly side = SIDE;
  readonly author = AUTHOR;
  /** What went wrong: a failed action names the file, or the store's or the core's words as they came. */
  readonly error = signal<Said | null>(null);
  /** What the last action did, in the language shown, and the store's own notes after it, as it wrote them. */
  readonly notice = signal<Said | null>(null);
  readonly notes = signal('');
  /** A diverged import waiting for the person to keep one side, and the file it came from. */
  readonly diverged = signal<{ report: ImportReport; text: string } | null>(null);
  /** The one card open (FE_S08_20), by the character's id. */
  readonly opened = signal<string | null>(null);
  /** Each character's derived stats from the core, at the revision they were worked out for. */
  readonly derived = signal<ReadonlyMap<string, { revision: number; result: Derived }>>(new Map());
  readonly silhouette = faUser;
  readonly refWord = refWord;
  private readonly i18n = inject(I18n);
  /** Loads and writes count as pending work, so a test (and the page's own change detection) waits for them. */
  private readonly pending = inject(PendingTasks);
  /** The roster's filter and sort (FE_S25_06), and the one character whose delete is being asked about. */
  readonly filter = signal<RosterFilter>(NO_ROSTER_FILTER);
  readonly sort = signal<SummarySort>(SUMMARY_SORT.Name);
  readonly confirming = signal<string | null>(null);
  /** The cards shown: the saved characters that pass the filter, in the sort's order. */
  readonly rows = computed(() => rosterRows(this.characters.list(), this.filter(), this.sort()));
  readonly raceOptions = computed(() => this.optionsOf('race'));
  readonly backgroundOptions = computed(() => this.optionsOf('background'));
  readonly sortOptions = computed((): Option[] => {
    this.i18n.language();
    return Object.values(SUMMARY_SORT).map((value) => ({ value, label: this.i18n.translate(SORT_LABEL[value]) }));
  });

  constructor() {
    inject(I18n).register('characters', { en, de, es });
    inject(I18n).register('entity', { en: entityEn, de: entityDe, es: entityEs });
    void this.track(() => this.characters.load()).catch((failure: unknown) => this.error.set(asIs(String(failure))));
    effect(() => {
      for (const saved of this.characters.list()) {
        if (this.derived().get(saved.character.id)?.revision !== saved.character.revision) void this.derive(saved);
      }
    });
  }

  private async derive(saved: SavedCharacter): Promise<void> {
    const { id, revision } = saved.character;
    try {
      const result = await this.api.derived({ attributes: saved.data.attributes, level: saved.data.level } as never);
      this.derived.update((known) => new Map(known).set(id, { revision, result }));
    } catch (failure) {
      this.error.set(asIs(failure instanceof Error ? failure.message : String(failure)));
    }
  }

  /** One field of the filter form changes; the others keep their values. */
  setFilter<K extends keyof RosterFilter>(key: K, value: RosterFilter[K]): void {
    this.filter.update((current) => ({ ...current, [key]: value }));
  }

  /** The sort picker gives one of SUMMARY_SORT's values as text. */
  setSort(value: string): void {
    this.sort.set(value as SummarySort);
  }

  /** The options of a ref field: "Any" first (value ''), then each ref the characters have, worded by refWord. */
  private optionsOf(field: RosterField): Option[] {
    this.i18n.language();
    return [{ value: '', label: this.i18n.translate('characters.any') }, ...rosterOptions(this.characters.list(), field).map((ref) => ({ value: ref, label: refWord(ref) }))];
  }

  isCurrent(saved: SavedCharacter): boolean {
    return this.characters.current()?.character_id === saved.character.id;
  }

  /** Makes the character the profile (the current character). */
  async selectProfile(saved: SavedCharacter): Promise<void> {
    await this.run(() => this.characters.select(saved.character.id), saved.character.name);
  }

  /** Asks before a delete: one card at a time. */
  askDelete(saved: SavedCharacter): void {
    this.confirming.set(saved.character.id);
  }

  /** The confirmed delete: removes the character and closes the question. */
  async confirmRemove(saved: SavedCharacter): Promise<void> {
    await this.remove(saved);
    this.confirming.set(null);
  }

  toggle(id: string): void {
    this.opened.update((open) => (open === id ? null : id));
  }

  portrait(saved: SavedCharacter): string | null {
    return portraitSource(saved.character.portrait);
  }

  numbers(saved: SavedCharacter): EntityNumber[] | null {
    return numbersOf(this.derived().get(saved.character.id)?.result, ['hp', 'ap', 'initiative']);
  }

  pools(saved: SavedCharacter): EntityNumber[] | null {
    return numbersOf(this.derived().get(saved.character.id)?.result, ['hp', 'mp']);
  }

  attributes(saved: SavedCharacter): EntityNumber[] {
    const values = saved.data.attributes as Record<string, number>;
    return ATTRIBUTES.filter((key) => key in values).map((key) => ({ label: `abbr.${key}`, value: values[key] }));
  }

  /** The tag skills first, then the highest. */
  skills(saved: SavedCharacter): EntityNumber[] {
    const tagged = new Set<string>((saved.data.tags as string[] | undefined) ?? []);
    return Object.entries((saved.data.skills as Record<string, number> | undefined) ?? {})
      .sort(([a, x], [b, y]) => Number(tagged.has(b)) - Number(tagged.has(a)) || y - x || a.localeCompare(b))
      .slice(0, SHOWN_SKILLS)
      .map(([key, value]) => ({ label: key.replaceAll('_', ' '), value }));
  }

  /** A picked image becomes the character's portrait, scaled to 256×256 WebP before it is stored. */
  async pickPortrait(saved: SavedCharacter, event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (file) await this.run(async () => void (await this.characters.setPortrait(saved.character.id, await portraitFrom(file))), file.name);
  }

  level(saved: SavedCharacter): number {
    return saved.data.level;
  }

  async pick(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (file) {
      await this.read(file.name, await file.text());
    }
  }

  async exportFile(saved: SavedCharacter): Promise<void> {
    const file = await this.characters.export(saved.character.id);
    download(file.name, file.text);
  }

  /** Prints the character as saved (BE_S09_03): its session state, or fresh. */
  async print(saved: SavedCharacter, state: PrintState): Promise<void> {
    await this.run(async () => printPage((await this.api.print(sheetPrint(saved.data, state))).html), saved.character.name);
  }

  async duplicate(saved: SavedCharacter): Promise<void> {
    await this.run(async () => {
      const copy = await this.characters.duplicate(saved.character.id);
      this.notice.set({ key: 'characters.duplicated', values: { name: copy.name } });
    });
  }

  async remove(saved: SavedCharacter): Promise<void> {
    await this.run(async () => {
      await this.characters.remove(saved.character.id);
      this.notice.set({ key: 'characters.deleted', values: { name: saved.character.name } });
    });
  }

  /** Keep one side of a divergence; the other is dropped, never merged. */
  async keep(side: Side): Promise<void> {
    const pending = this.diverged();
    if (pending !== null) {
      await this.read('', pending.text, side);
    }
  }

  private async read(name: string, text: string, keep?: Side): Promise<void> {
    await this.run(async () => {
      const report = await this.characters.import(text, { keep });
      this.diverged.set(report.outcome === OUTCOME.Diverged ? { report, text } : null);
      const values = { name: report.character.name, revision: report.character.revision };
      const said: Record<string, Said> = {
        [OUTCOME.Added]: { key: 'characters.added', values },
        [OUTCOME.Replaced]: { key: 'characters.replaced', values },
        [OUTCOME.Unchanged]: { key: 'characters.unchanged', values },
        [OUTCOME.Kept]: { key: 'characters.kept', values },
      };
      switch (report.outcome) {
        case OUTCOME.Refused:
          this.error.set(asIs(report.note ?? ''));
          break;
        case OUTCOME.Diverged:
          this.notes.set(report.note ?? '');
          break;
        default:
          this.notice.set(said[report.outcome]);
          this.notes.set(report.warnings.join(' '));
      }
    }, name);
  }

  /** Work that a test, and the page's stability, waits for until it has finished. */
  private async track<T>(work: () => Promise<T>): Promise<T> {
    const done = this.pending.add();
    try {
      return await work();
    } finally {
      done();
    }
  }

  private async run(action: () => Promise<void>, name = ''): Promise<void> {
    this.error.set(null);
    this.notice.set(null);
    this.notes.set('');
    try {
      await this.track(action);
    } catch (failure) {
      const message = failure instanceof Error ? failure.message : String(failure);
      this.error.set(name ? { key: 'characters.failed', values: { name, reason: message } } : asIs(message));
    }
  }
}
