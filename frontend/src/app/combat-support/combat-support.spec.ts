// The stances and party support screen (FE_S28_06): the input each block sends, and the phase block
// listed only with its module.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { AppContext } from '../context';
import { CombatSupport } from './combat-support';
import { OverwatchBlock } from './overwatch-block';
import { PhaseBlock } from '../modules/wuxing/phase-block';
import { ShareBlock } from './share-block';
import { StanceBlock } from './stance-block';
import { SummonsBlock } from './summons-block';

describe('the party support blocks', () => {
  const sent: [string, unknown][] = [];

  beforeEach(() => {
    sent.length = 0;
    localStorage.clear();
    TestBed.configureTestingModule({ providers: [{ provide: API, useValue: { command: async (name: string, input: unknown) => (sent.push([name, input]), {}) } }] });
  });

  const block = <T>(type: new () => T) => TestBed.createComponent(type).componentInstance;

  it('send each command its input', async () => {
    await block(StanceBlock).send();
    await block(SummonsBlock).send();
    await block(ShareBlock).send();
    await block(PhaseBlock).send();
    const overwatch = block(OverwatchBlock);
    overwatch.addEvent();
    await overwatch.send();
    expect(sent).toEqual([
      ['stance', { loadout: { main: 'light', off: 'empty', main_skill: 'core:skill/piercing' }, perks: ['core:feature/fencers_measure'], events: [{ take: 'fencers_measure' }] }],
      ['command_summons', { commander: { name: 'vela', perk: 'field_command' }, summons: ['wolf', 'hawk'], order: { targets: ['wolf'] } }],
      ['share', { sharers: [{ name: 'mara', attributes: { cha: 8 }, perk: 'bardic_inspiration', rank: 2, distance: 4 }], elapsed_turns: 0 }],
      ['wuxing', { actor_phase: 'wood', recipient_phase: 'earth', actor_magnitude: 10, recipient_magnitude: 10 }],
      ['overwatch', { maneuver: 'pinning_fire', shooter: { perks: [{ perk: 'core:feature/heads_down', rank: 2 }], weapon_properties: ['ammunition', 'two_handed'] }, loadout: { main: 'bow', off: 'two_handed' }, ap: 7, rounds: 10, events: [{ foe: 0, kind: 'move', in_zone: true, in_range: true }] }],
    ]);
  });

  it('list the phase block only with the wuxing module', () => {
    const fixture = TestBed.createComponent(CombatSupport);
    fixture.detectChanges();
    const names = () => fixture.componentInstance.blocks().map((one) => one.key);
    expect(names()).toEqual(['stance', 'overwatch', 'command_summons', 'share']);
    TestBed.inject(AppContext).toggleModule('wuxing');
    expect(names()).toEqual(['stance', 'overwatch', 'command_summons', 'share', 'wuxing']);
  });
});
