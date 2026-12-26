// Package gojalibs provides ES2020 declarations for synchronous Goja hosts.
// It omits Intl, shared memory, locale overloads and the global values eval,
// Function and Promise. The Function and Promise interfaces remain available
// for type annotations. Hosts must enforce their own runtime restrictions.
package gojalibs

import "embed"

// Libraries contains lib.es2020.d.ts and its dependencies at the filesystem root.
//
//go:embed lib.*.d.ts
var Libraries embed.FS
