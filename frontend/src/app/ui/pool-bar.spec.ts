// rw-pool-bar (FE_S25_05): the value against the maximum, filled by its share.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { POOL_TONE, PoolBar } from './pool-bar';

function bar(inputs: Record<string, unknown>) {
  const fixture = TestBed.createComponent(PoolBar);
  for (const [name, value] of Object.entries(inputs)) fixture.componentRef.setInput(name, value);
  fixture.detectChanges();
  return fixture;
}

describe('rw-pool-bar', () => {
  it('shows the figures and fills by the share, never past full', () => {
    expect(bar({ label: 'HP', value: 20, max: 40 }).componentInstance.share()).toBe(50);
    expect(bar({ label: 'HP', value: 57, max: 40 }).componentInstance.share()).toBe(100);
    expect(bar({ label: 'HP', value: 5, max: null }).componentInstance.share()).toBe(0);
    expect((bar({ label: 'HP', value: 20, max: 40 }).nativeElement as HTMLElement).textContent).toContain('20 / 40');
  });

  it('is a meter named by its label, with a tone of its own', () => {
    const fixture = bar({ label: 'MP', value: 3, max: 6, tone: POOL_TONE.Mana });
    const meter = (fixture.nativeElement as HTMLElement).querySelector('[role="meter"]')!;
    expect([meter.getAttribute('aria-label'), meter.getAttribute('aria-valuenow'), meter.getAttribute('aria-valuemax')]).toEqual(['MP', '3', '6']);
  });
});
