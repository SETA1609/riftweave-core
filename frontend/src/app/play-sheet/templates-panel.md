# templates-panel.ts

Modified: 2026-12-13

`rw-templates-panel` (FE_S20_09), on the play sheet beside the conditions panel: the character's held templates, what each adds, and the take and remove steps. Templates are `nature` templates held at run time ([templates.md](../../../../docs/core/templates.md)).

- **Holds** the templates the character carries, each with how it came: taken outside the rules, or granted by the GM. A held template shows its name, its how, and its additions, and a Remove button.
- **Reads the data file** `ruleset/data/character_templates/core.json` for each template's label and what it adds. The catalog command has no character templates collection, so the panel reads the core's own data, as the play sheet reads the rest rules. The panel holds no rule of its own: a number on the sheet comes from the core.
- **What a template adds** is listed in order: attributes, skills, modifiers (a pool when the target is hp, mp, or ap, else a modifier), perks (with a rank above one), and tags. A number that costs the character is marked as a drawback: a negative add, a multiply below one, a negative attribute or skill. Set, grant, perks, and tags are never drawbacks.
- **Stamina is left out.** A modifier on `sp` is not listed, because the web app shows no stamina.
- **Outside the rules.** The take sits behind a checkbox, off by default, labelled as building outside the rules. In the rules the GM grants a template from a story or a game event; the checkbox is the person's own statement that they build it outside those rules, and the step records `by: player` with `outside_rules: true`.
- **Take form.** The choice lists the core templates not yet held, sorted by label, and defaults to the first one. Choosing one previews its additions. Take on is off until a template is chosen and the box is checked, and the box clears after each take.
- **The steps** are the parent's to run: the panel emits a `character_template` step with `take` or `remove`, and the play sheet saves it and shows the core's refusal, such as a second template of the same family.
- **Busy.** Every button is off while a step runs.

References: [templates.md](../../../../docs/core/templates.md).
