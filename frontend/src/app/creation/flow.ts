// See creation.md.
export const STEP = { Name: 'name', Sex: 'sex', Race: 'race', Background: 'background', Traits: 'creation_perks', Attributes: 'attributes', TagSkills: 'tag_skills', Perks: 'perks', Review: 'review' } as const;
export const OPERATION = { Rules: 'rules', Check: 'check', Finish: 'finish' } as const;

export type Draft = { name?: string; sex?: string; race?: string; background?: string; creation_perks?: string[]; points?: Record<string, number>; tag_skills?: string[]; perks?: string[] };
export type FlowStep = { step: string; group: string; fields: string[] };
export type Rules = {
  creation: { attribute_start: number; attribute_min: number; attribute_max: number; sexes: { key: string; label: string }[] };
  flow: FlowStep[];
  abilities: string[];
  races: { race: string; label: string }[];
  backgrounds: { background: string; label: string }[];
  creation_perks: { perk: string; label: string; description: string }[];
  skills: { skill: string; label: string }[];
};
export type Check = {
  complete: boolean;
  steps: { step: string; status: string; messages: string[] }[];
  next: string | null;
  points_left: number;
  attributes: Record<string, number>;
  skills: Record<string, number>;
  derived: Record<string, number>;
};

export function shownSteps(flow: readonly FlowStep[], open: string, wide: boolean): string[] {
  const group = flow.find((one) => one.step === open)?.group;
  return flow.filter((one) => (wide ? one.group === group : one.step === open)).map((one) => one.step);
}

export function stepAfter(flow: readonly FlowStep[], shown: readonly string[], next: string | null): string | undefined {
  const last = flow.findIndex((one) => one.step === shown.at(-1));
  const asked = flow.findIndex((one) => one.step === next);
  return flow[asked > last ? asked : last + 1]?.step;
}

export function stepBefore(flow: readonly FlowStep[], shown: readonly string[]): string | undefined {
  return flow[flow.findIndex((one) => one.step === shown[0]) - 1]?.step;
}

export function toggled(chosen: readonly string[] | undefined, key: string): string[] {
  return chosen?.includes(key) ? chosen.filter((one) => one !== key) : [...(chosen ?? []), key];
}
