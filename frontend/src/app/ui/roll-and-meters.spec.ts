// rw-roll-target, rw-resource-meter, and rw-stepper (FE_S22_04): a number comes from a response, and
// a value changes by touch and by keyboard.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { ResourceMeter } from './resource-meter';
import { RollTarget } from './roll-target';
import { Stepper } from './stepper';

describe('the resource meter', () => {
  it('shows the label, the bar, and the exact fraction, and follows its value', () => {
    const fixture = TestBed.createComponent(ResourceMeter);
    fixture.componentRef.setInput('label', 'HP');
    fixture.componentRef.setInput('max', 52);
    fixture.componentRef.setInput('value', 48);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.querySelector('.figures')!.textContent!.trim()).toBe('48 / 52');
    const meter = element.querySelector('[role="meter"]')!;
    expect([meter.getAttribute('aria-valuenow'), meter.getAttribute('aria-valuemax'), meter.getAttribute('aria-label')]).toEqual(['48', '52', 'HP']);
    expect((element.querySelector('.fill') as HTMLElement).style.width).toBe(`${(48 / 52) * 100}%`);
    fixture.componentInstance.value.set(10);
    fixture.detectChanges();
    expect(element.querySelector('.figures')!.textContent!.trim()).toBe('10 / 52');
  });
});

describe('the stepper', () => {
  function stepper(extra: Record<string, unknown> = {}) {
    const fixture = TestBed.createComponent(Stepper);
    fixture.componentRef.setInput('label', 'HP');
    fixture.componentRef.setInput('value', 10);
    fixture.componentRef.setInput('min', 0);
    fixture.componentRef.setInput('max', 12);
    for (const [key, value] of Object.entries(extra)) fixture.componentRef.setInput(key, value);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const press = (name: string) => (element.querySelector(`button[aria-label="${name}"]`) as HTMLButtonElement).click();
    return { fixture, element, press };
  }

  it('changes the value by one with the buttons and stops at its limits', () => {
    const { fixture, element, press } = stepper();
    press('HP +');
    press('HP +');
    press('HP +');
    expect(fixture.componentInstance.value()).toBe(12);
    expect((element.querySelector('button[aria-label="HP +"]') as HTMLButtonElement).disabled).toBe(false);
    fixture.detectChanges();
    expect((element.querySelector('button[aria-label="HP +"]') as HTMLButtonElement).disabled).toBe(true);
    press('HP −');
    expect(fixture.componentInstance.value()).toBe(11);
  });

  it('offers the larger step only when asked, and clamps it', () => {
    const plain = stepper();
    expect(plain.element.querySelector('button[aria-label="HP +5"]')).toBeNull();
    const { fixture, press } = stepper({ bigStep: 5 });
    press('HP −5');
    expect(fixture.componentInstance.value()).toBe(5);
    press('HP −5');
    press('HP −5');
    expect(fixture.componentInstance.value()).toBe(0);
  });

  it('changes by keyboard on the value: arrows by one, page keys by the larger step', () => {
    const { fixture, element } = stepper({ bigStep: 5, value: 6 });
    const spin = element.querySelector('[role="spinbutton"]') as HTMLElement;
    const key = (name: string) => spin.dispatchEvent(new KeyboardEvent('keydown', { key: name, bubbles: true }));
    key('ArrowUp');
    expect(fixture.componentInstance.value()).toBe(7);
    key('ArrowDown');
    key('ArrowDown');
    expect(fixture.componentInstance.value()).toBe(5);
    key('PageUp');
    expect(fixture.componentInstance.value()).toBe(10);
    key('Home');
    expect(fixture.componentInstance.value()).toBe(0);
    expect([spin.getAttribute('aria-valuemin'), spin.getAttribute('aria-valuemax')]).toEqual(['0', '12']);
  });
});

describe('the roll target', () => {
  const asked: { roll: number; modifiers: { source: string; value: number }[] }[] = [];

  beforeEach(() => {
    asked.length = 0;
    localStorage.clear();
    // A stand-in core: the target is the skill plus the modifiers; the margin and the tags are its answer.
    TestBed.configureTestingModule({
      providers: [{
        provide: API,
        useValue: {
          resolution: async (input: { actor: { skills: Record<string, number> }; skill: string; modifiers: { source: string; value: number }[]; roll: number }) => {
            asked.push(input);
            const target = input.actor.skills[input.skill] + input.modifiers.reduce((sum, one) => sum + one.value, 0);
            const success = input.roll <= target;
            return { target, success, margin: success ? target - input.roll : null, tags: input.roll === 1 ? ['crit'] : input.roll === 100 ? ['fumble'] : [] };
          },
        },
      }],
    });
  });

  async function target(roll = 30) {
    const fixture = TestBed.createComponent(RollTarget);
    fixture.componentRef.setInput('request', {
      actor: { skills: { lockpick: 40 }, attributes: { lck: 5 } }, skill: 'lockpick',
      modifiers: [{ target: 'lockpick', operation: 'add', value: 10, source: 'item:picks' }],
    });
    fixture.componentRef.setInput('situational', [{ key: 'dark', label: 'Dim light', value: -20 }]);
    fixture.componentRef.setInput('roller', () => roll);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const settle = async () => { fixture.detectChanges(); await fixture.whenStable(); fixture.detectChanges(); };
    return { fixture, element, settle };
  }

  it('shows the core\'s target large, with the base and each modifier and its source', async () => {
    const { element } = await target();
    expect(element.querySelector('[data-target]')!.textContent!.trim()).toBe('≤ 50%');
    expect(element.querySelector('[data-base]')!.textContent).toContain('40');
    expect(element.querySelector('[data-modifier]')!.textContent).toContain('item:picks');
    expect(element.querySelector('[data-modifier]')!.textContent).toContain('+10');
  });

  it('adds a situational modifier when its button is pressed, and asks the core again', async () => {
    const { element, settle } = await target();
    const button = element.querySelector('[data-situation="dark"]') as HTMLButtonElement;
    expect(button.getAttribute('aria-pressed')).toBe('false');
    button.click();
    await settle();
    expect(button.getAttribute('aria-pressed')).toBe('true');
    expect(element.querySelector('[data-target]')!.textContent!.trim()).toBe('≤ 30%');
    expect(asked.at(-1)!.modifiers.map((one) => one.source)).toEqual(['item:picks', 'situation:dark']);
  });

  it('rolls through the core and shows the roll, the margin, and the tag the core gives', async () => {
    const cases: [number, string][] = [[30, 'PASS'], [80, 'FAIL'], [1, 'CRIT'], [100, 'FUMBLE']];
    for (const [roll, tag] of cases) {
      const { element, settle } = await target(roll);
      (element.querySelector('[data-roll-button]') as HTMLButtonElement).click();
      await settle();
      expect(element.querySelector('[data-roll]')!.textContent).toContain(String(roll));
      expect(element.querySelector('[data-tag]')!.textContent!.trim()).toBe(tag);
      if (tag === 'PASS') expect(element.querySelector('[data-margin]')!.textContent).toContain('20');
      expect(asked.at(-1)!.roll).toBe(roll);
    }
  });
});
