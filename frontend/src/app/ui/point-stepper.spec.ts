// rw-point-stepper (FE_S25_05): only − and +, each stopped when the page says so.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { PointStepper } from './point-stepper';

describe('rw-point-stepper', () => {
  it('shows the value, and stops + and − where it is told to', () => {
    const fixture = TestBed.createComponent(PointStepper);
    for (const [name, value] of Object.entries({ label: 'STR', value: 6, canAdd: false, canRemove: true })) fixture.componentRef.setInput(name, value);
    const sent: string[] = [];
    fixture.componentInstance.add.subscribe(() => sent.push('add'));
    fixture.componentInstance.remove.subscribe(() => sent.push('remove'));
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const [less, more] = Array.from(element.querySelectorAll('button'));
    expect([less.getAttribute('aria-label'), more.getAttribute('aria-label')]).toEqual(['STR −', 'STR +']);
    expect(element.querySelector('output')!.textContent!.trim()).toBe('6');
    expect(element.querySelector('input')).toBeNull();
    more.click();
    less.click();
    expect(sent).toEqual(['remove']);
  });
});
