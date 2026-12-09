// rw-phase-badge and rw-phase-matrix (FE_S22_03): a phase's hue, dimmed when the character holds none of it.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { PHASES, PhaseBadge } from './phase-badge';
import { PhaseMatrix } from './phase-matrix';

describe('rw-phase-badge', () => {
  function badge(inputs: Record<string, unknown>) {
    const fixture = TestBed.createComponent(PhaseBadge);
    for (const [name, value] of Object.entries(inputs)) fixture.componentRef.setInput(name, value);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('knows the five phases', () => {
    expect([...PHASES]).toEqual(['wood', 'fire', 'earth', 'metal', 'water']);
  });

  it('shows the value and is not dimmed when the phase is held', () => {
    const element = badge({ phase: 'fire', value: 3 });
    expect(element.textContent).toContain('3');
    expect(element.querySelector('[data-phase="fire"]')!.classList.contains('dimmed')).toBe(false);
  });

  it('is dimmed with no value, or zero', () => {
    expect(badge({ phase: 'wood' }).querySelector('[data-phase]')!.classList.contains('dimmed')).toBe(true);
    expect(badge({ phase: 'wood', value: 0 }).querySelector('[data-phase]')!.classList.contains('dimmed')).toBe(true);
  });

  it('is named by the phase in the language', () => {
    expect(badge({ phase: 'water', value: 1 }).querySelector('[role="img"]')!.getAttribute('aria-label')).toContain('Water');
  });
});

describe('rw-phase-matrix', () => {
  it('shows the five phases in order, each with its value', () => {
    const fixture = TestBed.createComponent(PhaseMatrix);
    fixture.componentRef.setInput('values', { fire: 2, water: 5 });
    fixture.detectChanges();
    const cells = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('[data-phase]'));
    expect(cells.map((cell) => cell.getAttribute('data-phase'))).toEqual(['wood', 'fire', 'earth', 'metal', 'water']);
    expect(cells.map((cell) => cell.classList.contains('dimmed'))).toEqual([true, false, true, true, false]);
  });
});
