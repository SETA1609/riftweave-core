// *rwIfModule (FE_S22_03): a block that shows only while its module is enabled, and follows the setting.
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { AppContext } from '../context';
import { IfModule } from './if-module';

@Component({ imports: [IfModule], template: `<p *rwIfModule="'wuxing'" id="gated">phases</p><p id="core">core</p>` })
class Host {}

describe('*rwIfModule', () => {
  it('shows its block when the module is enabled and hides it when not, without a reload', () => {
    const context = TestBed.inject(AppContext);
    const fixture = TestBed.createComponent(Host);
    const root = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    expect(root.querySelector('#gated')).toBeNull();
    expect(root.querySelector('#core')).not.toBeNull();

    context.toggleModule('wuxing');
    fixture.detectChanges();
    expect(root.querySelector('#gated')).not.toBeNull();

    context.toggleModule('wuxing');
    fixture.detectChanges();
    expect(root.querySelector('#gated')).toBeNull();
  });
});
