// The attack panels (FE_S28_05): the input each sends its command.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { Ammunition } from './ammunition';
import { ApBudget } from './ap-budget';
import { AttackSequence } from './attack-sequence';

describe('the attack panels', () => {
  const sent: [string, unknown][] = [];
  const answer = (name: string, result: unknown) => async (input: unknown) => (sent.push([name, input]), result);

  beforeEach(() => {
    sent.length = 0;
    TestBed.configureTestingModule({ providers: [{ provide: API, useValue: {
      attackSequence: answer('attack_sequence', { strikes: [], ap: 3 }),
      ammunition: answer('ammunition', { recovered: { arrow: 3 } }),
      actions: answer('actions', { pool: 4, cost: 6, available: -2 }),
    } }] });
  });

  it('send a full attack with a roll per strike', async () => {
    const fixture = TestBed.createComponent(AttackSequence);
    fixture.componentRef.setInput('base', { skill: 60, lck: 0, damageType: 'slashing', foe: { evasion_skill: 20, armor_dr: 2, hp: 30 } });
    const panel = fixture.componentInstance;
    panel.action.set('full_attack');
    panel.main.set('light');
    panel.ap.set(6);
    panel.setRoll(0, 'attack', 30);
    panel.setRoll(0, 'damage', 6);
    panel.addRoll();
    await panel.resolve();
    expect(sent).toEqual([['attack_sequence', {
      action: 'full_attack', loadout: { main: 'light', off: 'empty' }, ap: 6,
      attacker: { skill: 60, attributes: { lck: 0 } }, foes: [{ evasion_skill: 20, armor_dr: 2, hp: 30 }],
      damage: { type: 'slashing' }, rolls: [{ attack: 30, damage: 6 }, { attack: 50, damage: 4 }],
    }]]);
  });

  it('send the rounds carried only when some are', async () => {
    const fixture = TestBed.createComponent(AttackSequence);
    fixture.componentRef.setInput('base', { skill: 60, lck: 0, damageType: 'piercing', foe: { evasion_skill: 20, armor_dr: 0, hp: 30 } });
    fixture.componentInstance.main.set('bow');
    fixture.componentInstance.off.set('two_handed');
    fixture.componentInstance.rounds.set(5);
    await fixture.componentInstance.resolve();
    expect((sent[0][1] as { ammunition: unknown }).ammunition).toEqual({ main: { rounds: 5, loaded: true } });
  });

  it('send the rounds fired, leaving out the kinds with none', async () => {
    const panel = TestBed.createComponent(Ammunition).componentInstance;
    panel.set('arrow', 7);
    panel.set('bolt', 0);
    await panel.recover();
    expect(sent).toEqual([['ammunition', { operation: 'recover', fired: { arrow: 7 } }]]);
  });

  it('send the actions chosen with the actor\'s AGI', async () => {
    const panel = TestBed.createComponent(ApBudget).componentInstance;
    panel.agi.set(6);
    panel.add();
    panel.add();
    await panel.price();
    expect(sent).toEqual([['actions', { actor: { attributes: { agi: 6 } }, actions: ['attack', 'attack'] }]]);
  });
});
