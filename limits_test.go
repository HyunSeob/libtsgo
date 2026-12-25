package libtsgo_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/HyunSeob/libtsgo"
	"github.com/HyunSeob/libtsgo/ast"
	"github.com/HyunSeob/libtsgo/checker"
	"github.com/HyunSeob/libtsgo/compiler"
	"github.com/HyunSeob/libtsgo/core"
	"github.com/HyunSeob/libtsgo/evaluator"
	"github.com/HyunSeob/libtsgo/parser"
	"github.com/HyunSeob/libtsgo/printer"
	"github.com/HyunSeob/libtsgo/tsoptions"
	"github.com/HyunSeob/libtsgo/tspath"
	"github.com/HyunSeob/libtsgo/vfs"
	"github.com/HyunSeob/libtsgo/vfs/iovfs"
)

func expectPanic(t *testing.T, want error, f func()) {
	t.Helper()
	defer func() {
		if got := recover(); got != want {
			t.Fatalf("panic = %v, want %v", got, want)
		}
	}()
	f()
}

type cancelAfter struct {
	context.Context
	cancel context.CancelFunc
	polls  int
}

func (c *cancelAfter) Err() error {
	c.polls--
	if c.polls == 0 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestParser(t *testing.T) {
	opts := ast.SourceFileParseOptions{FileName: "/test.ts", PathKey: "/test.ts"}
	parse := func(ctx context.Context, s string, limits parser.ParseLimits) *ast.SourceFile {
		return parser.ParseSourceFileWithLimits(ctx, opts, s, core.ScriptKindTS, limits)
	}
	for _, src := range []string{"type X=Array<Array<number>>", "const x = (((1)))"} {
		expectPanic(t, parser.ErrParseLimit, func() { parse(nil, src, parser.ParseLimits{MaxDepth: 2}) })
	}
	src := strings.Repeat("void 0;\n", 6000)
	expectPanic(t, parser.ErrParseLimit, func() { parse(nil, src, parser.ParseLimits{MaxSteps: 25000}) })
	// Speculation repeatedly rewinds without consuming the remaining tokens.
	expectPanic(t, parser.ErrParseLimit, func() {
		parse(nil, strings.Repeat("a<(b=", 12)+"0"+strings.Repeat(")", 12), parser.ParseLimits{MaxSteps: 1000})
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	expectPanic(t, context.Canceled, func() { parse(&cancelAfter{ctx, cancel, 2}, src, parser.ParseLimits{}) })
	expectPanic(t, context.Canceled, func() { parse(ctx, "0", parser.ParseLimits{}) })
	for _, sf := range []*ast.SourceFile{parser.ParseSourceFile(opts, src, core.ScriptKindTS), parse(nil, src, parser.ParseLimits{})} {
		if len(sf.Statements.Nodes) != 6000 || len(sf.Diagnostics()) != 0 {
			t.Fatal("parser state leaked")
		}
	}
}

// Overlay one source file on the standard ES2020 library.
type files struct {
	vfs.FS
	src string
}

func (f files) FileExists(path tspath.RootedFilePath) bool {
	return path == "/test.ts" || f.FS.FileExists(path)
}
func (f files) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if path == "/test.ts" {
		return f.src, true
	}
	return f.FS.ReadFile(path)
}

func program(t *testing.T, src string, limits core.CheckerLimits) (*compiler.Program, *ast.SourceFile) {
	t.Helper()
	fs := files{iovfs.From(libtsgo.Libraries, tspath.CaseSensitive), src}
	opts := &core.CompilerOptions{Strict: core.TSTrue, SkipLibCheck: core.TSTrue, Lib: []string{"lib.es2020.d.ts"}, Target: core.ScriptTargetES2018, CheckerLimits: limits}
	config := tsoptions.NewParsedCommandLine(opts, []tspath.RootedFilePath{"/test.ts"}, nil, "/", tspath.CaseSensitive)
	p, err := compiler.NewProgram(t.Context(), compiler.ProgramOptions{
		ProgramConfig: compiler.ProgramConfig{Config: config, SingleThreaded: core.TSTrue},
		ProgramHosts:  compiler.ProgramHosts{Host: compiler.NewCompilerHost(fs, "/libs", nil, nil, nil)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ds := p.GetProgramDiagnostics(); len(ds) != 0 {
		t.Fatal(ds)
	}
	sf := p.GetSourceFile("/test.ts")
	if sf == nil || len(sf.Diagnostics()) != 0 {
		t.Fatal("source missing or invalid")
	}
	return p, sf
}

func TestStandardLibraryAndGrammar(t *testing.T) {
	p, sf := program(t, "function f(){\n// @ts-nocheck\nreturn [Promise.resolve(1),Intl.NumberFormat(),Atomics,eval,Function,1n]}", core.CheckerLimits{})
	if len(sf.CommentDirectives) != 0 {
		t.Fatal("body pragma treated as a suppression directive")
	}
	if ds := p.GetSemanticDiagnostics(t.Context(), sf); len(ds) != 1 || ds[0].Code() != 2737 {
		t.Fatalf("want just the ES2018 BigInt diagnostic, got %v", ds)
	}
	if ds := p.GetGlobalDiagnostics(t.Context()); len(ds) != 0 {
		t.Fatal(ds)
	}
}

func TestCheckerLimits(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		limits    core.CheckerLimits
		want      error
	}{
		{"types", "type A<T> = [T,T];type B=A<1>", core.CheckerLimits{MaxTypes: 1}, checker.ErrTypeLimit},
		{"elements", "type K='a'|'b'|'c';type M={[P in K]:P};type A=M[K]", core.CheckerLimits{MaxTypeElements: 1}, checker.ErrTypeLimit},
		{"constant", `const enum E{A="ab"+"cd"}`, core.CheckerLimits{MaxLiteralBytes: 3}, evaluator.ErrLiteralLimit},
		{"template", "const enum E{A='ab',B=\x60x${A}y\x60}", core.CheckerLimits{MaxLiteralBytes: 3}, evaluator.ErrLiteralLimit},
		{"type template", "type T=\x60ab${'cd'}\x60", core.CheckerLimits{MaxLiteralBytes: 3}, evaluator.ErrLiteralLimit},
		{"cumulative", `const enum E{A="a"+"b",B="c"+"d"}`, core.CheckerLimits{MaxTotalLiteralBytes: 3}, evaluator.ErrLiteralLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(limits core.CheckerLimits) {
				p, sf := program(t, tc.src, limits)
				if ds := p.GetSemanticDiagnostics(t.Context(), sf); len(ds) != 0 {
					t.Fatal(ds)
				}
			}
			expectPanic(t, tc.want, func() { check(tc.limits) })
			check(core.CheckerLimits{})
		})
	}
}

func TestBudgetBoundaries(t *testing.T) {
	b := evaluator.LiteralBudget{MaxSingle: 4, MaxTotal: 6}
	b.Charge(0, 2)
	expectPanic(t, evaluator.ErrLiteralLimit, func() { b.Charge(2, 3) })
	b.Charge(0, 4)
	expectPanic(t, evaluator.ErrLiteralLimit, func() { b.Charge(0, 1) })
	a := &core.CompilerOptions{CheckerLimits: core.CheckerLimits{MaxTypes: 20}}
	clone := a.Clone()
	if !a.Equals(clone) || clone.CheckerLimits != a.CheckerLimits {
		t.Fatal("limits lost")
	}
	clone.CheckerLimits.MaxTypes++
	if a.Equals(clone) {
		t.Fatal("distinct limits compared equal")
	}
}

func TestCheckerCancellation(t *testing.T) {
	p, sf := program(t, strings.Repeat("Math.abs(1);", 500), core.CheckerLimits{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p.GetSemanticDiagnostics(&cancelAfter{ctx, cancel, 60}, sf)
	ch, done := p.GetTypeCheckerForFileExclusive(t.Context(), sf)
	defer done()
	if !ch.WasCanceled() {
		t.Fatal("checker did not poll the active context")
	}
}

func TestEmit(t *testing.T) {
	limit := errors.New("output limit")
	for _, mode := range []string{"plain", "limit", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			p, sf := program(t, "const x: number = 123", core.CheckerLimits{})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var js string
			opts := compiler.EmitOptions{TargetSourceFiles: []*ast.SourceFile{sf}, WriteFile: func(_ tspath.RootedFilePath, text string, _ *compiler.WriteFileData) error { js = text; return nil }}
			switch mode {
			case "limit":
				opts.CheckOutput = func(size int) {
					if size > 4 {
						panic(limit)
					}
				}
				expectPanic(t, limit, func() { p.Emit(ctx, opts) })
				if js != "" {
					t.Fatal("partial output")
				}
			case "cancel":
				opts.CheckOutput = func(int) { cancel() }
				p.Emit(ctx, opts)
				ch, done := p.GetTypeCheckerForFileExclusive(t.Context(), sf)
				defer done()
				if !ch.WasCanceled() || js != "" {
					t.Fatal("emit cancellation lost")
				}
			default:
				p.Emit(ctx, opts)
				if !strings.Contains(js, "const x = 123;") {
					t.Fatal(js)
				}
			}
		})
	}
}

func TestWriter(t *testing.T) {
	limit := errors.New("size")
	w := printer.NewCheckedTextWriter("\r\n", 2, func(n int) {
		if n > 4 {
			panic(limit)
		}
	})
	w.IncreaseIndent()
	w.Write("é")
	if w.String() != "  é" {
		t.Fatal(w.String())
	}
	expectPanic(t, limit, func() { w.WriteLine() })
	w.Clear()
	expectPanic(t, limit, func() { w.(interface{ Grow(int) }).Grow(5) })
	expectPanic(t, limit, func() { w.RawWrite("12345") })
	if w.String() != "" {
		t.Fatal("writer grew before checking")
	}
}
