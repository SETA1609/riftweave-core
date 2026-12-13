// The templates panel (FE_S20_09): what a template adds, the steps the panel emits, and the take that
// stays off until the person says they build outside the rules. The rows are the core's own data.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import templates from '../../../../ruleset/data/character_templates/core.json';
import { type SessionStep } from '../api';
import { ADDITION, TemplatesPanel, additionsOf, removeStep, takeStep, type HeldTemplate, type TemplateRow } from './templates-panel';

const row = (key: string) => templates.character_templates.find((candidate) => candidate.key === key) as unknown as TemplateRow;

describe('the template steps', () => {
  it('take a template as a player outside the rules', () => {
    expect(takeStep('core:template/revenant')).toEqual({
      command: 'character_template',
      input: { operation: 'take', template: 'core:template/revenant', by: 'player', outside_rules: true },
    });
  });

  it('remove a template by its ref alone', () => {
    expect(removeStep('core:template/lich')).toEqual({ command: 'character_template', input: { operation: 'remove', template: 'core:template/lich' } });
  });
});

describe('what a template adds', () => {
  it('lists the revenant: attributes, a skill, pools, a resistance, and a perk, with the drawback marked', () => {
    expect(additionsOf(row('revenant'))).toEqual([
      { kind: ADDITION.Attribute, label: 'end', value: '+2', drawback: false },
      { kind: ADDITION.Attribute, label: 'str', value: '+1', drawback: false },
      { kind: ADDITION.Attribute, label: 'cha', value: '-2', drawback: true },
      { kind: ADDITION.Skill, label: 'intimidation', value: '+10', drawback: false },
      { kind: ADDITION.Pool, label: 'hp', value: '+10', drawback: false },
      { kind: ADDITION.Modifier, label: 'poison resistance', value: '+25', drawback: false },
      { kind: ADDITION.Perk, label: 'hardened hide', value: '', drawback: false },
    ]);
  });

  it('leaves out stamina: the web app shows none', () => {
    const labels = additionsOf(row('revenant')).map((addition) => addition.label);
    expect(labels).not.toContain('sp');
    for (const template of templates.character_templates) {
      expect(additionsOf(template as unknown as TemplateRow).map((addition) => addition.label)).not.toContain('sp');
    }
  });

  it('words each operation: add, multiply, set, and grant', () => {
    const made = additionsOf({
      key: 'x', label: 'X',
      modifiers: [
        { target: 'mp', operation: 'add', value: -4 },
        { target: 'speed', operation: 'multiply', value: 0.5 },
        { target: 'carry', operation: 'multiply', value: 2 },
        { target: 'ap', operation: 'set', value: 3 },
        { target: 'night_sight', operation: 'grant' },
      ],
    });
    expect(made).toEqual([
      { kind: ADDITION.Pool, label: 'mp', value: '-4', drawback: true },
      { kind: ADDITION.Modifier, label: 'speed', value: '×0.5', drawback: true },
      { kind: ADDITION.Modifier, label: 'carry', value: '×2', drawback: false },
      { kind: ADDITION.Pool, label: 'ap', value: '=3', drawback: false },
      { kind: ADDITION.Modifier, label: 'night sight', value: '', drawback: false },
    ]);
  });

  it('words a perk rank above one, a tag, and a skill by its key', () => {
    expect(
      additionsOf({ key: 'y', label: 'Y', skills: { 'core:skill/black_magic': -5 }, perks: [{ perk: 'core:feature/dark_pact', rank: 2 }], tags: ['undead'] }),
    ).toEqual([
      { kind: ADDITION.Skill, label: 'black magic', value: '-5', drawback: true },
      { kind: ADDITION.Perk, label: 'dark pact', value: 'rank 2', drawback: false },
      { kind: ADDITION.Tag, label: 'undead', value: '', drawback: false },
    ]);
  });

  it('is empty for a template that adds nothing', () => {
    expect(additionsOf({ key: 'z', label: 'Z' })).toEqual([]);
  });

  it('reads every core template without a throw, each adding something', () => {
    for (const template of templates.character_templates) expect(additionsOf(template as unknown as TemplateRow).length).toBeGreaterThan(0);
  });
});

describe('the templates panel', () => {
  const steps: SessionStep[] = [];

  function panel(held: HeldTemplate[], busy = false) {
    const fixture = TestBed.createComponent(TemplatesPanel);
    fixture.componentRef.setInput('held', held);
    fixture.componentRef.setInput('busy', busy);
    fixture.componentInstance.act.subscribe((step) => steps.push(step));
    fixture.detectChanges();
    return { fixture, element: fixture.nativeElement as HTMLElement };
  }

  const take = (element: HTMLElement) => element.querySelector('button.take') as HTMLButtonElement;
  const box = (element: HTMLElement) => element.querySelector('input[type=checkbox]') as HTMLInputElement;
  const choice = (element: HTMLElement) => element.querySelector('select') as HTMLSelectElement;
  const labelOf = (select: HTMLSelectElement) => [...select.options].map((option) => option.textContent!.trim());

  function choose(element: HTMLElement, label: string) {
    const select = choice(element);
    select.value = [...select.options].find((option) => option.textContent!.trim() === label)!.value;
    select.dispatchEvent(new Event('change'));
  }

  beforeEach(() => {
    steps.length = 0;
    TestBed.configureTestingModule({});
  });

  it('says so when no template is held', () => {
    const { element } = panel([]);
    expect(element.querySelectorAll('li.held-template').length).toBe(0);
    expect(element.querySelector('.none')!.textContent).toContain('No templates held');
  });

  it('shows each held template with its name, how it came, and what it adds', () => {
    const { element } = panel([
      { template: 'core:template/revenant', how: 'outside_rules' },
      { template: 'core:template/lich', how: 'granted' },
    ]);
    const held = [...element.querySelectorAll('li.held-template')];
    expect(held.map((item) => item.querySelector('.template-name')!.textContent!.trim())).toEqual(['Revenant', 'Lich']);
    expect(held[0].querySelector('.how')!.textContent).toContain('Outside the rules');
    expect(held[1].querySelector('.how')!.textContent).toContain('Granted by the GM');
    const additions = [...held[0].querySelectorAll('.additions li')].map((item) => item.textContent!.replace(/\s+/g, ' ').trim());
    expect(additions).toContain('end +2');
    expect(additions).toContain('cha -2');
    expect(additions).toContain('hardened hide');
    expect(held[0].querySelector('.additions li.drawback')!.textContent).toContain('cha');
  });

  it('removes a held template with one step', () => {
    const { element } = panel([{ template: 'core:template/revenant', how: 'outside_rules' }]);
    (element.querySelector('li.held-template button.remove') as HTMLButtonElement).click();
    expect(steps).toEqual([removeStep('core:template/revenant')]);
  });

  it('keeps "Take on" off until a template is chosen AND the outside-the-rules box is checked', () => {
    const { fixture, element } = panel([]);
    expect(box(element).checked).toBe(false);
    expect(box(element).parentElement!.textContent).toContain('Build outside the rules');
    expect(take(element).disabled).toBe(true);
    box(element).click();
    fixture.detectChanges();
    expect(take(element).disabled).toBe(false);
    box(element).click();
    fixture.detectChanges();
    expect(take(element).disabled).toBe(true);
    take(element).click();
    expect(steps).toEqual([]);
  });

  it('takes the chosen template, then clears the box so the next take asks again', () => {
    const { fixture, element } = panel([]);
    choose(element, 'Lich');
    fixture.detectChanges();
    box(element).click();
    fixture.detectChanges();
    take(element).click();
    fixture.detectChanges();
    expect(steps).toEqual([takeStep('core:template/lich')]);
    expect(box(element).checked).toBe(false);
    expect(take(element).disabled).toBe(true);
  });

  it('offers the core templates not yet held', () => {
    const { element } = panel([{ template: 'core:template/ghoul', how: 'granted' }]);
    expect(labelOf(choice(element))).toEqual(['Lich', 'Revenant', 'Vampire']);
  });

  it('previews what the chosen template would add', () => {
    const { fixture, element } = panel([]);
    choose(element, 'Vampire');
    fixture.detectChanges();
    const preview = [...element.querySelectorAll('.preview .additions li')].map((item) => item.textContent!.replace(/\s+/g, ' ').trim());
    expect(preview.length).toBeGreaterThan(0);
    expect(element.querySelector('.preview')!.textContent).toContain('Vampire');
  });

  it('turns every button off while a step is being run', () => {
    const { fixture, element } = panel([{ template: 'core:template/revenant', how: 'outside_rules' }], true);
    box(element).click();
    fixture.detectChanges();
    expect(take(element).disabled).toBe(true);
    expect((element.querySelector('button.remove') as HTMLButtonElement).disabled).toBe(true);
  });
});
