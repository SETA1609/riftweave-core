// rw-color-badge (FE_S22_03): a glyph and a name for each of the nine colors, never color alone.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { AppContext } from '../context';
import { COLORS, ColorBadge } from './color-badge';

function badge(color: string) {
  const fixture = TestBed.createComponent(ColorBadge);
  fixture.componentRef.setInput('color', color);
  fixture.detectChanges();
  return fixture.nativeElement as HTMLElement;
}

describe('rw-color-badge', () => {
  it('knows the nine colors of the schema', () => {
    expect([...COLORS]).toEqual(['red', 'orange', 'yellow', 'green', 'blue', 'indigo', 'violet', 'white', 'black']);
  });

  it('draws a glyph of its own for each color, hidden from a screen reader', () => {
    const shapes = new Set<string>();
    for (const color of COLORS) {
      const svg = badge(color).querySelector('svg')!;
      expect(svg.getAttribute('aria-hidden')).toBe('true');
      shapes.add(svg.innerHTML);
    }
    expect(shapes.size).toBe(9);
  });

  it('is named by the color in the language, so a screen reader reads it', () => {
    const element = badge('violet');
    expect(element.querySelector('[role="img"]')!.getAttribute('aria-label')).toBe('Violet');
    TestBed.inject(AppContext).locale.set('de');
    TestBed.inject(AppContext);
    expect(badge('violet').querySelector('[role="img"]')!.getAttribute('aria-label')).toBe('Violett');
  });

  it('carries its color for the stylesheet', () => {
    expect(badge('red').querySelector('[data-color="red"]')).not.toBeNull();
  });
});
