// rw-action-menu (FE_S08_16): what the action_menu command lists, by kind, with the AP left; the
// panel holds no rule, so every cost and every reason below is the command's answer.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from './api';
import { ActionMenu, menuPerks } from './action-menu';

const MENU = (ap: number) => ({
  entries: [
    { key: 'move', kind: 'action', ap: 1, stamina: 5, available: ap >= 1 },
    { key: 'attack', kind: 'attack', ap: 3, stamina: 15, available: ap >= 3, ...(ap >= 3 ? {} : { why: 'ap' }) },
    { key: 'full_attack', kind: 'attack', ap: 4, stamina: 20, available: ap >= 4, ...(ap >= 4 ? {} : { why: 'ap' }) },
    { key: 'jab', kind: 'attack', ap: 2, stamina: 10, available: false, why: 'loadout' },
    { key: 'cast', kind: 'spell', ap: 3, stamina: 15, mana: 4, available: ap >= 3, ...(ap >= 3 ? {} : { why: 'ap' }) },
  ],
  end_turn: { held: ap, guard: ap * 5 },
});

describe('the action menu panel', () => {
  const asked: unknown[] = [];

  beforeEach(() => {
    asked.length = 0;
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [{ provide: API, useValue: { actionMenu: async (input: { ap: number }) => (asked.push(input), MENU(input.ap)) } }],
    });
  });

  async function panel(ap = 5) {
    const fixture = TestBed.createComponent(ActionMenu);
    fixture.componentRef.setInput('actor', { attributes: { agi: 5 } });
    fixture.componentRef.setInput('pool', 5);
    fixture.componentRef.setInput('ap', ap);
    fixture.componentRef.setInput('mana', 6);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, element: fixture.nativeElement as HTMLElement };
  }

  it('asks action_menu for the actor, the hands, the AP left, and the mana, and never for stamina', async () => {
    await panel();
    expect(asked[0]).toEqual({ actor: { attributes: { agi: 5 } }, loadout: { main: 'one_handed', off: 'empty' }, ap: 5, mana: 6, turn_start: true });
  });

  it('lists the entries by kind with their costs', async () => {
    const { element } = await panel();
    const groups = [...element.querySelectorAll('[data-kind]')].map((group) => group.getAttribute('data-kind'));
    expect(groups).toEqual(['action', 'attack', 'spell']);
    const attack = element.querySelector('[data-entry="attack"]')!;
    expect(attack.textContent).toContain('3 AP');
    expect(element.querySelector('[data-entry="cast"]')!.textContent).toContain('4 MP');
    expect(element.textContent).not.toContain('stamina');
  });

  it('shows the AP left as a bar and as words', async () => {
    const { element } = await panel(4);
    const bar = element.querySelector('progress')!;
    expect([bar.value, bar.max]).toEqual([4, 5]);
    expect(element.querySelector('[data-ap-left]')!.textContent!.trim()).toBe('4 / 5 AP');
  });

  it('disables an entry that is not available and says why in words', async () => {
    const { element } = await panel(2);
    const full = element.querySelector('[data-entry="full_attack"]') as HTMLButtonElement;
    expect(full.disabled).toBe(true);
    expect(full.textContent).toContain('Not enough AP');
    const jab = element.querySelector('[data-entry="jab"]') as HTMLButtonElement;
    expect(jab.disabled).toBe(true);
    expect(jab.textContent).toContain('The hands hold the wrong things');
    expect((element.querySelector('[data-entry="move"]') as HTMLButtonElement).disabled).toBe(false);
  });

  it('on a pick, tells the page, takes the entry cost off the AP, and asks the menu again', async () => {
    const { fixture, element } = await panel(5);
    const picked: unknown[] = [];
    fixture.componentInstance.picked.subscribe((entry) => picked.push(entry));
    (element.querySelector('[data-entry="attack"]') as HTMLButtonElement).click();
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(picked).toEqual([{ key: 'attack', kind: 'attack', ap: 3 }]);
    expect(element.querySelector('[data-ap-left]')!.textContent!.trim()).toBe('2 / 5 AP');
    expect((asked.at(-1) as { ap: number }).ap).toBe(2);
    expect((element.querySelector('[data-entry="full_attack"]') as HTMLButtonElement).disabled).toBe(true);
  });

  it('turns a stored actor\'s perks, a key to a rank, into the refs the menu reads', () => {
    expect(menuPerks({ small_frame: 1, fencers_measure: 2 })).toEqual([{ perk: 'core:feature/small_frame', rank: 1 }, { perk: 'core:feature/fencers_measure', rank: 2 }]);
    expect(menuPerks(undefined)).toEqual([]);
  });
});
