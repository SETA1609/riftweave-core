# BE_S02_11_go-monster-readers-read-collection-files The Go readers of monsters and the catalog read every file of a collection

Date: 2026-12-15
Modified: 2026-12-16

- **Decision:** `data.CollectionRows(fileSystem, file, array)` is the one merge: a directory named like the array reads every file that holds it, in file-name order (`MergeCollection`); any other collection reads the one file. `loadTable` (`readRows`), the monster levels and loot (`loadMonsterLevelsAndLoot`), `monster.Compose`'s base lookup, and the catalog's `readRows` call it. A ruleset with `monsters/core.json` split in two files loads with the same `MonsterLevel` and `MonsterLoot`, composes a monster from a base in the other file, and lists the same catalog rows. [V 2026-12-15: `go vet`, `go test ./...`, the literals and complexity checks; tests in `internal/data`, `internal/monster`, `internal/catalog`, with `internal/datatest` building the split]
- **Equipment is read per file:** the `equipment/` directory holds six arrays (`weapons.json`, `armor.json`, ...) and the directory is named like the array `equipment` of none of them; the catalog's equipment entries use `data.FileRows`, the one-file read, so a merge never mixes them. [V]
- **Test change:** my first loot assertion compared two `MonsterLoot` maps with `fmt.Sprint`, which prints the pointer fields of `DropRow` as addresses, so it could never pass. It now uses `reflect.DeepEqual`; the worker found it and the base was rebased. [V]
- **Left:** the other one-file readers (effects refs, conditions, spells, hazards, items, loot tables) and the Python scripts (`GD_S02_10`) are not changed. The error for a split monsters directory with a repeated key names both files, as `MergeCollection` does. [A]
