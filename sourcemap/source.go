// Modified by libtsgo for standalone compiler embedding.

package sourcemap

import (
	"github.com/HyunSeob/libtsgo/core"
	"github.com/HyunSeob/libtsgo/tspath"
)

type Source interface {
	Text() string
	FileName() tspath.RootedFilePath
	ECMALineMap() []core.TextPos
}
