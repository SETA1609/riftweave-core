// Package contract is backend/contract/ built into the binary: one JSON file per command
// (docs/backend/README.md#commands), so an adapter can list and describe the commands
// without the repository.
package contract

import "embed"

// Files holds every <command>.json, with command.schema.json, common.json, the settings
// file format (settings.schema.json), the file envelope both apps trade (file.json), and the
// menu tree both apps show (menu.json), and the plan `execute` takes (plan.schema.json).
//
//go:embed *.json
var Files embed.FS

// Locales holds the words the app and the CLI both say (BE_S11_05): one folder per area, a file
// per language, `locales/<area>/<language>.json`, read by internal/i18n and by the frontend.
//
//go:embed locales
var Locales embed.FS
