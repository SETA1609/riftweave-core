// The attack resolver: every combat input is a field, every roll an input, and the result is shown
// in pipeline order (docs/core/combat.md).
import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { API, type CombatInput, type CombatResult, type StoredActor } from './api';
import { I18n } from './i18n';
import { PLAY, Play } from './play';
import { PlayGame } from './play-game';
import { Saves, rollD100 } from './saves';
import { TranslatePipe } from './translate-pipe';
import { Alert } from './ui/alert';
import { Card } from './ui/card';
import { RecordView } from './ui/record';
import { NumberField } from './ui/number-field';
import type { Option } from './ui/select-field';
import { SelectField } from './ui/select-field';
import { TextField } from './ui/text-field';
import { Ammunition } from './attack-panels/ammunition';
import { ApBudget } from './attack-panels/ap-budget';
import { AttackSequence, type Base } from './attack-panels/attack-sequence';
import panelsDe from './attack-panels/locales/de.json';
import panelsEn from './attack-panels/locales/en.json';
import panelsEs from './attack-panels/locales/es.json';
import de from '../locales/attack/de.json';
import en from '../locales/attack/en.json';
import es from '../locales/attack/es.json';

const UNARMED = 'unarmed';
const STEPS = ['outcome', 'target', 'margin', 'crit', 'evasion_rate', 'block_rate', 'evaded', 'blocked', 'damage', 'hp', 'counter', 'stagger_ap'] as const;

@Component({
  selector: 'rw-attack',
  imports: [Alert, Ammunition, ApBudget, AttackSequence, Card, PlayGame, RecordView, NumberField, SelectField, TextField, TranslatePipe],
  templateUrl: './attack.html',
  styleUrl: './attack.css',
})
export class Attack {
  constructor() {
    inject(I18n).register('attack', { en, de, es });
    inject(I18n).register('attack_panels', { en: panelsEn, de: panelsDe, es: panelsEs });
    effect(() => {
      const state = this.play.state();
      const save = this.saves.current();
      if (state !== PLAY.Ready || save === null || save.id === this.prefilled) return;
      this.prefilled = save.id;
      const actor = save.session.actor;
      untracked(() => void this.prefill(actor));
    });
  }

  private readonly api = inject(API);
  private readonly i18n = inject(I18n);
  private readonly play = inject(Play);
  private readonly saves = inject(Saves);
  private prefilled = '';
  readonly typed = { skill: false, luck: false };
  /** The stances by their rule keys, which stay as the data writes them; only "none" is a word of the app. */
  readonly stances = computed<readonly Option[]>(() => [{ value: '', label: this.i18n.translate('attack.no_stance') }, { value: 'dodge', label: 'dodge' }, { value: 'block', label: 'block' }]);
  readonly deliveries = computed<readonly Option[]>(() => [{ value: 'single', label: 'single' }, { value: 'area', label: 'area' }, { value: 'instant', label: 'instant' }]);

  readonly attackerSkill = signal(72);
  readonly attackerRoll = signal(47);
  readonly luck = signal(0);
  readonly evasion = signal(25);
  readonly armor = signal(2);
  readonly hp = signal(30);
  readonly shield = signal(0);
  readonly shields = signal(40);
  readonly stance = signal('');
  readonly damageRoll = signal(8);
  readonly damageType = signal('slashing');
  readonly delivery = signal('single');

  readonly result = signal<CombatResult | null>(null);
  readonly error = signal('');
  /** The result's fields in pipeline order, the ones it has. */
  readonly steps = computed(() => {
    const shown = this.result() as Record<string, unknown> | null;
    return shown ? Object.fromEntries(STEPS.filter((step) => step in shown).map((step) => [step, shown[step]])) : null;
  });

  /** The resolver's fields the attack sequence panel reads. */
  readonly base = computed<Base>(() => ({ skill: this.attackerSkill(), lck: this.luck(), damageType: this.damageType(), foe: { evasion_skill: this.evasion(), armor_dr: this.armor(), hp: this.hp() } }));

  rollAttack(): void {
    this.attackerRoll.set(rollD100());
  }

  private async prefill(actor: StoredActor): Promise<void> {
    try {
      const skill = await this.skillOf(actor);
      const value = await this.api.readSkill(actor, skill);
      // A number the player typed is theirs.
      if (!this.typed.skill) this.attackerSkill.set(value);
      const luck = (actor.attributes as unknown as Record<string, unknown> | undefined)?.lck;
      if (typeof luck === 'number' && !this.typed.luck) this.luck.set(luck);
    } catch {
      // Leave the form's defaults when the core cannot answer.
    }
  }

  /** The equipped weapon's skill, the first by slot name, else unarmed, as a session step reads it. */
  private async skillOf(actor: StoredActor): Promise<string> {
    const { equipped = {}, inventory = [] } = actor as unknown as { equipped?: Record<string, number>; inventory?: readonly { id: number; base: string }[] };
    const held = Object.keys(equipped)
      .sort()
      .map((slot) => inventory.find((item) => item.id === equipped[slot])?.base);
    if (held.length === 0) return UNARMED;
    const listed = await this.api.catalog({ operation: 'list', collection: 'weapons' } as never);
    const skills = new Map((listed.rows ?? []).map(({ ref, row }) => [ref, (row as { weapon?: { skill?: string } }).weapon?.skill]));
    const skill = held.map((base) => (base === undefined ? undefined : skills.get(base))).find((one) => one !== undefined);
    return skill === undefined ? UNARMED : skill.slice(skill.lastIndexOf('/') + 1);
  }

  /** The `combat` input the form describes; a field the form leaves out is left out. */
  input(): CombatInput {
    const defender: CombatInput['defender'] = { evasion_skill: this.evasion(), armor_dr: this.armor(), hp: this.hp() };
    if (this.shield() > 0) {
      defender.shield_dr = this.shield();
      defender.shields_skill = this.shields();
    }
    if (this.stance()) {
      defender.stance = this.stance();
    }
    return {
      attacker: { skill: this.attackerSkill(), roll: this.attackerRoll(), attributes: { lck: this.luck() } },
      defender,
      damage: { roll: this.damageRoll(), type: this.damageType() },
      delivery: this.delivery() as CombatInput['delivery'],
    } as CombatInput;
  }

  async resolve(): Promise<void> {
    this.error.set('');
    try {
      this.result.set(await this.api.combat(this.input()));
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
