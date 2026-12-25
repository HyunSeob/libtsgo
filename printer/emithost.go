// Modified by libtsgo for standalone compiler embedding.

package printer

import (
	"github.com/HyunSeob/libtsgo/ast"
	"github.com/HyunSeob/libtsgo/core"
	"github.com/HyunSeob/libtsgo/tspath"
)

// NOTE: EmitHost operations must be thread-safe
type EmitHost interface {
	Options() *core.CompilerOptions
	SourceFiles() []*ast.SourceFile
	ContentMapperExtensionRewrites() []tspath.ExtensionRewrite
	ContentMapperExtensionForFileName(fileName tspath.RootedFilePath) string
	CaseSensitivity() tspath.CaseSensitivity
	CommonSourceDirectory() tspath.RootedDirectoryPath
	IsEmitBlocked(file tspath.RootedFilePath) bool
	WriteFile(fileName tspath.RootedFilePath, text string) error
	GetEmitModuleFormatOfFile(file ast.HasFileName) core.ModuleKind
	NewEmitResolver(emitContext *EmitContext) EmitResolver
	IsSourceFileFromExternalLibrary(file *ast.SourceFile) bool
}
