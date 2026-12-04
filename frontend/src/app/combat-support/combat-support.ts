// See combat-support.md.
import { Component, computed, inject, signal } from '@angular/core';
import { AppContext } from '../context';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';
import { OverwatchBlock } from './overwatch-block';
import { PhaseBlock } from './phase-block';
import { ShareBlock } from './share-block';
import { StanceBlock } from './stance-block';
import { SummonsBlock } from './summons-block';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const BLOCK = { Stance: 'stance', Overwatch: 'overwatch', Summons: 'command_summons', Share: 'share', Wuxing: 'wuxing' } as const;
export const PHASE_MODULE = 'wuxing';

const BLOCKS: readonly { key: string; module?: string }[] = [
  { key: BLOCK.Stance }, { key: BLOCK.Overwatch }, { key: BLOCK.Summons }, { key: BLOCK.Share }, { key: BLOCK.Wuxing, module: PHASE_MODULE },
];

@Component({
  imports: [OverwatchBlock, PhaseBlock, ShareBlock, StanceBlock, SummonsBlock, TranslatePipe],
  selector: 'rw-combat-support',
  styleUrl: './combat-support.css',
  templateUrl: './combat-support.html',
})
export class CombatSupport {
  private readonly context = inject(AppContext);
  readonly block = BLOCK;
  readonly picked = signal<string>(BLOCK.Stance);
  readonly blocks = computed(() => BLOCKS.filter((one) => !one.module || this.context.modules().includes(one.module)));
  readonly shown = computed(() => (this.blocks().some((one) => one.key === this.picked()) ? this.picked() : BLOCK.Stance));

  constructor() {
    inject(I18n).register('combat_support', { en, de, es });
  }
}
