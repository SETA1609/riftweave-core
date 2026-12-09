// The character sheet: attributes and level in, every derived stat out, and a session to play,
// saved in this browser as it starts (docs/backend/frontend.md#saves).
import { Component, computed, inject, signal } from '@angular/core';
import { JsonPipe } from '@angular/common';
import { API, type Attributes } from './api';
import { Saves } from './saves';
import { AppContext } from './context';
import { PRINT_STATE, download, encodeFile, makeFile, printPage, sheetPrint, type PrintState } from './files';
import { MODULE_VERSIONS } from './settings-screens';

/** The rules this build ships (angular.json `define`). */
declare const RIFTWEAVE_RULES_VERSION: string;
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { Card } from './ui/card';
import { withoutStamina } from './ui/key-value-list';
import { RecordView } from './ui/record';
import { NumberField } from './ui/number-field';
import { I18n } from './i18n';
import de from '../locales/sheet/de.json';
import en from '../locales/sheet/en.json';
import es from '../locales/sheet/es.json';

const KEYS = ['str', 'per', 'end', 'int', 'wil', 'agi', 'cha', 'lck'] as const;
type Key = (typeof KEYS)[number];

@Component({
  selector: 'rw-sheet',
  imports: [JsonPipe, Alert, Card, RecordView, NumberField, TranslatePipe],
  templateUrl: './sheet.html',
  styleUrl: './sheet.css',
})
export class Sheet {
  constructor() {
    inject(I18n).register('sheet', { en, de, es });
  }

  private readonly api = inject(API);
  private readonly saves = inject(Saves);
  private readonly context = inject(AppContext);
  readonly keys = KEYS;
  readonly attributes = signal<Attributes>({ str: 6, per: 5, end: 6, int: 5, wil: 4, agi: 5, cha: 4, lck: 5 });
  readonly level = signal(1);
  /** The stored actor as a table sees it, without stamina (FE_S25_12). */
  readonly withoutStamina = withoutStamina;
  /** The form as it was when the page opened or a character was last created from it. */
  private readonly kept = signal(JSON.stringify([this.attributes(), this.level()]));
  /** Whether the form holds edits no character was created from (unsaved-work-guard.ts). */
  readonly unsaved = computed(() => JSON.stringify([this.attributes(), this.level()]) !== this.kept());
  readonly stats = signal<Record<string, unknown> | null>(null);
  /** The game in play: the one just created, or the save a reload resumed. */
  readonly session = computed(() => this.saves.current()?.session ?? null);
  readonly error = signal('');

  hasUnsavedWork(): boolean {
    return this.unsaved();
  }

  set(key: Key, value: number): void {
    this.attributes.update((current) => ({ ...current, [key]: value }));
  }

  async compute(): Promise<void> {
    await this.run(async () => this.stats.set(await this.api.derived({ attributes: this.attributes(), level: this.level() })));
  }

  async create(): Promise<void> {
    await this.run(async () => {
      const session = await this.api.startSession(await this.api.newCharacter(this.attributes()));
      await this.saves.begin(`Character ${new Date().toLocaleString()}`, session);
      this.kept.set(JSON.stringify([this.attributes(), this.level()]));
    });
  }

  /** The character as a file both apps open (APP-30): its stored actor, the rules its session
   * runs, and the enabled modules. */
  exportText(): string | null {
    const session = this.session();
    if (session === null) return null;
    const modules = MODULE_VERSIONS.filter((module) => this.context.modules().includes(module.id));
    return encodeFile(makeFile('character', session.actor, session.rules_version ?? RIFTWEAVE_RULES_VERSION, modules));
  }

  readonly printState = PRINT_STATE;

  /** The `print` input for the character in play, as it is now or fresh; none before one is. */
  printInput(state: PrintState) {
    const session = this.session();
    return session === null ? null : sheetPrint(session.actor, state);
  }

  async print(state: PrintState): Promise<void> {
    const input = this.printInput(state);
    if (input === null) return;
    await this.run(async () => printPage((await this.api.print(input)).html));
  }

  exportCharacter(): void {
    const text = this.exportText();
    if (text !== null) download('character.riftweave.json', text);
  }

  private async run(call: () => Promise<void>): Promise<void> {
    this.error.set('');
    try {
      await call();
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
