// Modified by libtsgo to use the built-in English messages only.
package diagnostics

import "golang.org/x/text/language"

var matcher = language.NewMatcher([]language.Tag{language.English})
var localeFuncs = []func() map[Key]string{nil}
