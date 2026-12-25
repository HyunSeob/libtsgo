// Modified by libtsgo for standalone compiler embedding.

package printer

import (
	"github.com/HyunSeob/libtsgo/ast"
	"github.com/HyunSeob/libtsgo/tspath"
)

type SourceFileMetaDataProvider interface {
	GetSourceFileMetaData(path tspath.PathKey) *ast.SourceFileMetaData
}
