// rw-entity-card (FE_S08_20): closed, the name and the key numbers; open, the rest; the list opens it.
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { EntityCard } from './entity-card';

function card(open: boolean) {
  const fixture = TestBed.createComponent(EntityCard);
  fixture.componentRef.setInput('name', 'Mira Vell');
  fixture.componentRef.setInput('level', 3);
  fixture.componentRef.setInput('numbers', [{ label: 'abbr.hp', value: 23 }]);
  fixture.componentRef.setInput('attributes', [{ label: 'abbr.str', value: 6 }]);
  fixture.componentRef.setInput('open', open);
  fixture.detectChanges();
  return { fixture, element: fixture.nativeElement as HTMLElement };
}

describe('the entity card', () => {
  it('closed, shows the name and numbers and says it is collapsed', () => {
    const { element } = card(false);
    const toggle = element.querySelector('button.toggle')!;
    expect(toggle.getAttribute('aria-expanded')).toBe('false');
    expect(toggle.textContent!.trim()).toBe('Mira Vell');
    expect(element.querySelector('.numbers')!.textContent).toContain('23');
    expect(element.querySelector('.body')).toBeNull();
  });

  it('open, shows the attributes under the body the button controls', () => {
    const { element } = card(true);
    const toggle = element.querySelector('button.toggle')!;
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    const body = element.querySelector('.body')!;
    expect(body.id).toBe(toggle.getAttribute('aria-controls'));
    expect(body.querySelector('.attributes')!.textContent).toContain('6');
  });

  it('asks the list to toggle it rather than opening itself', () => {
    const { fixture, element } = card(false);
    let asked = 0;
    fixture.componentInstance.toggled.subscribe(() => asked++);
    (element.querySelector('button.toggle') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(asked).toBe(1);
    expect(element.querySelector('.body')).toBeNull();
  });

  it('shows an icon without a portrait, and the portrait as the thumbnail with one', () => {
    const { fixture, element } = card(false);
    expect(element.querySelector('.thumb fa-icon')).not.toBeNull();
    fixture.componentRef.setInput('portrait', 'data:image/webp;base64,AA==');
    fixture.detectChanges();
    expect(element.querySelector('img.thumb')!.getAttribute('src')).toBe('data:image/webp;base64,AA==');
  });
});
