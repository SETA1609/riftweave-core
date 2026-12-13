// See templates-panel.md.
import { Component, input, output } from '@angular/core';
import { type SessionStep } from '../api';

export const TEMPLATE_COMMAND = 'character_template';
export const TEMPLATE_OPERATION = { Take: 'take', Remove: 'remove' } as const;
export const TEMPLATE_PREFIX = 'core:template/';
export const HOW = { Granted: 'granted', OutsideRules: 'outside_rules' } as const;
export const ADDITION = { Attribute: 'attribute', Skill: 'skill', Pool: 'pool', Modifier: 'modifier', Perk: 'perk', Tag: 'tag' } as const;

export type How = (typeof HOW)[keyof typeof HOW];
export type AdditionKind = (typeof ADDITION)[keyof typeof ADDITION];
export type HeldTemplate = { template: string; how: How };

/** One thing a template adds: its kind, its words, its value as text, and whether it costs the character. */
export interface Addition {
  kind: AdditionKind;
  label: string;
  value: string;
  drawback: boolean;
}

/** The fields of a character template row the panel reads. */
export type TemplateRow = {
  key: string;
  label: string;
  attributes?: Record<string, number>;
  skills?: Record<string, number>;
  modifiers?: { target: string; operation: string; value?: number | string | boolean }[];
  perks?: { perk: string; rank?: number }[];
  tags?: string[];
};

export function takeStep(_template: string): SessionStep {
  throw new Error('not implemented');
}

export function removeStep(_template: string): SessionStep {
  throw new Error('not implemented');
}

export function additionsOf(_row: TemplateRow): Addition[] {
  throw new Error('not implemented');
}

@Component({
  selector: 'rw-templates-panel',
  templateUrl: './templates-panel.html',
  styleUrl: './templates-panel.css',
})
export class TemplatesPanel {
  readonly held = input.required<readonly HeldTemplate[]>();
  readonly busy = input(false);
  readonly act = output<SessionStep>();
}
