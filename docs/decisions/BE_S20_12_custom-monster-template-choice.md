# BE_S20_12_custom-monster-template-choice A custom monster picks its templates and its base (backend)

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** `monster new` and `monster_new` take templates (`slot=key`, one per slot) and overrides, `--from` and `from` take a saved custom monster (`custom:monster/<key>`), and `monster options` and `monster_options` list the choices. [V 2026-12-12, `go test ./...` with `monsters_test.go`, `monsters_test.go` of the CLI, and `mcp_test.go`; `go vet`; literals check]
  - **Composition is the core's.** `monster.Compose` takes the GM's other monsters by key, resolves `custom:monster/<key>` as it resolves `core:monster/<key>` (a derived monster states its level, templates and slots carry through), and seeds its chain with the row's own key, so any cycle is refused with its chain. The library only gathers the saved rows. [A]
  - **`sources` and `filled` come from the core:** `overridden` where the row's overrides set a field, `templated` where a template it holds (its base's too) has the field, else `inherited`; `filled` is each slot's template.
  - **Options are a probe.** The library composes a probe row on the base and the core lists the slots it leaves open, the slots it fills, and the fields of the composed row an override may change (not `key`, `base`, `source`, `templates`, `overrides`). [A]
  - **Templates are written `slot=key`,** and a `core:template/<key>` ref (GD_S20_13) is read as its key; a bare key is refused, since the slot is what the editor chooses by. [A]
- **Differences from the issue:** `--override` takes a JSON object of fields (`--override '{"level": 8}'`) instead of one `field=value` per flag, since a value is any JSON, and the CLI's flags take one value each.
- **Not done here:** the web editor's choice of base, templates, and overrides (`FE_S20_04`), which reads `monster_options`.
