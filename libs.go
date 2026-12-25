// Package libtsgo embeds the standard ES2020 library and its dependencies.
package libtsgo

import "embed"

// Libraries contains the unmodified TypeScript libraries under libs/.
//
//go:embed libs/lib.*.d.ts
var Libraries embed.FS
