// See creation.md.
import { Component, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { API } from '../api';
import { CHARACTER_STORE, Characters, DRAFT_ID, type CharacterSync } from '../characters';
import { download } from '../files';
import { I18n } from '../i18n';
import { Saves } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { Panel } from '../ui/panel';
import { KeyValueList } from '../ui/key-value-list';
import { PointStepper } from '../ui/point-stepper';
import { StatGrid } from '../ui/stat-grid';
import { STEP_STATUS, StepProgress, type ProgressStep } from '../ui/step-progress';
import { TextField } from '../ui/text-field';
import { ask } from '../unsaved-work-guard';
import { ChoiceList, type Choice } from './choice-list';
import { OPERATION, STEP, shownSteps, stepAfter, stepBefore, toggled, type Check, type Draft, type Rules } from './flow';
import { COLLECTION, CreationOptions, type Row } from './options';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const WIDE = '(min-width: 768px)';
const DERIVED_STAMINA = 'sp';
export const PLAY_ROUTE = '/play/character';

type Listed = 'creation_perks' | 'tag_skills';
type Finished = { name: string; character: CharacterSync };

function keyOf(ref: string): string {
  return ref.slice(ref.lastIndexOf('/') + 1);
}

@Component({
  imports: [Alert, Card, ChoiceList, KeyValueList, Panel, PointStepper, StatGrid, StepProgress, TextField, TranslatePipe],
  selector: 'rw-creation',
  styleUrl: './creation.css',
  templateUrl: './creation.html',
})
export class Creation {
  private readonly api = inject(API);
  private readonly store = inject(CHARACTER_STORE);
  private readonly characters = inject(Characters);
  private readonly saves = inject(Saves);
  private readonly router = inject(Router);
  private readonly i18n = inject(I18n);
  readonly options = inject(CreationOptions);
  readonly step = STEP;

  readonly rules = signal<Rules | null>(null);
  readonly draft = signal<Draft>({});
  readonly check = signal<Check | null>(null);
  readonly open = signal('');
  readonly perks = signal<readonly Row[]>([]);
  readonly finished = signal<Finished | null>(null);
  readonly error = signal('');
  readonly wide = signal(globalThis.matchMedia?.(WIDE).matches ?? false);
  saved: Promise<void> = Promise.resolve();
  private asked = 0;

  readonly shown = computed(() => shownSteps(this.rules()?.flow ?? [], this.open(), this.wide()));
  readonly messages = computed(() => this.check()?.steps.filter((one) => this.shown().includes(one.step)).flatMap((one) => one.messages) ?? []);
  readonly canNext = computed(() => !this.messages().length && stepAfter(this.rules()?.flow ?? [], this.shown(), null) !== undefined);
  /** The rail: a group's steps as one tab on a wide screen (they show on one page), every step on a phone. */
  readonly progress = computed<ProgressStep[]>(() => {
    const steps = this.check()?.steps ?? [];
    if (!this.wide()) return steps.map((one) => ({ key: one.step, label: this.i18n.translate(`creation.step_${one.step}`), status: one.status }));
    const flow = this.rules()?.flow ?? [];
    return flow.filter((one, at) => flow.findIndex((other) => other.group === one.group) === at).map((first) => {
      const mine = steps.filter((one) => flow.find((other) => other.step === one.step)?.group === first.group);
      const status = mine.some((one) => one.status === STEP_STATUS.Problems) ? STEP_STATUS.Problems : mine.every((one) => one.status === STEP_STATUS.Done) ? STEP_STATUS.Done : STEP_STATUS.Todo;
      return { key: first.step, label: this.i18n.translate(`creation.group_${first.group}`), status };
    });
  });
  readonly railOpen = computed(() => (this.wide() ? this.shown()[0] : this.open()));
  readonly sexes = computed<Choice[]>(() => this.rules()?.creation.sexes ?? []);
  readonly races = computed(() => this.choices(this.rules()?.races.map((one) => ({ ref: one.race, label: one.label })), COLLECTION.Races));
  readonly backgrounds = computed(() => this.choices(this.rules()?.backgrounds.map((one) => ({ ref: one.background, label: one.label })), COLLECTION.Backgrounds));
  readonly traits = computed(() => this.choices(this.rules()?.creation_perks.map((one) => ({ ref: one.perk, label: one.label, description: one.description })), COLLECTION.Features));
  readonly skills = computed(() => this.choices(this.rules()?.skills.map((one) => ({ ref: one.skill, label: one.label })), COLLECTION.Skills));
  readonly startingPerks = computed(() => this.choices([...this.perks()], COLLECTION.Features));
  readonly summary = computed(() => {
    const draft = this.draft();
    const named = (refs: readonly (string | undefined)[]) => refs.filter(Boolean).map((ref) => this.options.rows().get(ref!)?.label ?? keyOf(ref!)).join(', ');
    return {
      [this.i18n.translate('creation.step_name')]: draft.name ?? '',
      [this.i18n.translate('creation.step_race')]: named([draft.race]),
      [this.i18n.translate('creation.step_background')]: named([draft.background]),
      [this.i18n.translate('creation.step_creation_perks')]: named(draft.creation_perks ?? []),
      [this.i18n.translate('creation.step_tag_skills')]: named(draft.tag_skills ?? []),
      [this.i18n.translate('creation.step_perks')]: named(draft.perks ?? []),
    };
  });
  readonly attributeLabels = computed(() => Object.fromEntries(Object.entries(this.check()?.attributes ?? {}).map(([ability, value]) => [this.i18n.translate(`abbr.${ability}`), value])));
  /** The derived stats a table plays: no stamina (`sp`), which is for real-time games, and each under its abbreviation. */
  readonly derivedLabels = computed(() => Object.fromEntries(Object.entries(this.check()?.derived ?? {}).filter(([stat]) => stat !== DERIVED_STAMINA).map(([stat, value]) => [this.i18n.translateOr(`abbr.${stat}`, stat), value])));
  readonly sheetSkills = computed(() => Object.fromEntries(Object.entries(this.check()?.skills ?? {}).map(([ref, value]) => [keyOf(ref), value])));

  readonly ready: Promise<void>;

  constructor() {
    this.i18n.register('creation', { en, de, es });
    globalThis.matchMedia?.(WIDE).addEventListener('change', (event) => this.wide.set(event.matches));
    this.ready = this.attempt(() => this.load());
  }

  private async load(): Promise<void> {
    const rules = (await this.api.creation({ operation: OPERATION.Rules } as never)) as unknown as Rules;
    const kept = await this.store.draft();
    this.rules.set(rules);
    this.draft.set((kept?.draft ?? {}) as Draft);
    this.open.set(kept?.open ?? rules.flow[0].step);
    await Promise.all([this.runCheck(), this.options.load()]);
    await this.listPerks();
  }

  private choices(rows: readonly { ref: string; label: string; description?: string }[] | undefined, collection: string): Choice[] {
    return (rows ?? []).map((row) => ({ key: row.ref, label: row.label, description: row.description ?? this.options.rows().get(row.ref)?.description, collection, entry: keyOf(row.ref) }));
  }

  private async attempt(run: () => Promise<void>): Promise<void> {
    this.error.set('');
    try {
      await run();
    } catch (failure) {
      this.error.set(String(failure));
    }
  }

  private async runCheck(): Promise<void> {
    const mine = ++this.asked;
    const answer = (await this.api.creation({ operation: OPERATION.Check, draft: this.draft() } as never)) as unknown as Check;
    if (mine === this.asked) this.check.set(answer);
  }

  private async listPerks(): Promise<void> {
    if (this.shown().includes(STEP.Perks)) this.perks.set(await this.options.eligible(this.draft()));
  }

  private keep(): void {
    const record = { id: DRAFT_ID, draft: this.draft(), open: this.open() };
    this.saved = this.saved.then(() => this.store.saveDraft(record)).catch((failure) => this.error.set(String(failure)));
  }

  change(patch: Draft): Promise<void> {
    this.draft.update((draft) => ({ ...draft, ...patch }));
    this.keep();
    return this.attempt(() => this.runCheck());
  }

  toggle(field: Listed | 'perks', key: string): Promise<void> {
    return this.change({ [field]: toggled(this.draft()[field], key) });
  }

  points(ability: string): number {
    return this.draft().points?.[ability] ?? 0;
  }

  base(ability: string): number {
    return (this.rules()?.creation.attribute_start ?? 0) + this.points(ability);
  }

  total(ability: string): number {
    return this.check()?.attributes[ability] ?? this.base(ability);
  }

  canAdd(ability: string): boolean {
    return this.check()!.points_left > 0 && this.base(ability) < this.rules()!.creation.attribute_max;
  }

  canRemove(ability: string): boolean {
    return this.base(ability) > this.rules()!.creation.attribute_min;
  }

  spend(ability: string, by: number): Promise<void> {
    return this.change({ points: { ...this.draft().points, [ability]: this.points(ability) + by } });
  }

  go(step: string | undefined): void {
    if (step === undefined) return;
    this.open.set(step);
    this.keep();
    void this.attempt(() => this.listPerks());
  }

  next(): void {
    this.go(stepAfter(this.rules()!.flow, this.shown(), this.check()!.next));
  }

  previous(): void {
    this.go(stepBefore(this.rules()!.flow, this.shown()));
  }

  first(): boolean {
    return stepBefore(this.rules()?.flow ?? [], this.shown()) === undefined;
  }

  async discard(): Promise<void> {
    if (!ask.confirm(this.i18n.translate('creation.confirm_discard'))) return;
    this.draft.set({});
    this.open.set(this.rules()!.flow[0].step);
    this.saved = this.saved.then(() => this.store.saveDraft(undefined));
    await this.saved;
    await this.attempt(() => this.runCheck());
  }

  finish(): Promise<void> {
    return this.attempt(async () => {
      const made = (await this.api.creation({ operation: OPERATION.Finish, draft: this.draft() } as never)) as unknown as { name: string; actor: never };
      const character = await this.characters.create(made.name, made.actor);
      await this.saved;
      await this.store.saveDraft(undefined);
      this.finished.set({ name: made.name, character });
    });
  }

  play(): Promise<void> {
    return this.attempt(async () => {
      const finished = this.finished()!;
      await this.characters.select(finished.character.id);
      const saved = await this.store.get(finished.character.id);
      await this.saves.begin(finished.name, await this.api.startSession(saved!.data));
      await this.router.navigateByUrl(PLAY_ROUTE);
    });
  }

  export(): Promise<void> {
    return this.attempt(async () => {
      const file = await this.characters.export(this.finished()!.character.id);
      download(file.name, file.text);
    });
  }

  another(): Promise<void> {
    this.finished.set(null);
    this.draft.set({});
    this.open.set(this.rules()!.flow[0].step);
    return this.attempt(() => this.runCheck());
  }
}
