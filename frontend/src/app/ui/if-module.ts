// See if-module.md.
import { Directive, TemplateRef, ViewContainerRef, effect, inject, input } from '@angular/core';
import { AppContext } from '../context';

@Directive({ selector: '[rwIfModule]' })
export class IfModule {
  readonly rwIfModule = input.required<string>();
  private readonly context = inject(AppContext);
  private readonly template = inject(TemplateRef);
  private readonly container = inject(ViewContainerRef);
  private shown = false;

  constructor() {
    effect(() => {
      const enabled = this.context.modules().includes(this.rwIfModule());
      if (enabled === this.shown) return;
      this.shown = enabled;
      this.container.clear();
      if (enabled) this.container.createEmbeddedView(this.template);
    });
  }
}
