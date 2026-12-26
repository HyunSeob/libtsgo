package gojalibs_test

import (
	"io/fs"
	"testing"

	"github.com/HyunSeob/libtsgo/compiler"
	"github.com/HyunSeob/libtsgo/core"
	"github.com/HyunSeob/libtsgo/gojalibs"
	"github.com/HyunSeob/libtsgo/tsoptions"
	"github.com/HyunSeob/libtsgo/tspath"
	"github.com/HyunSeob/libtsgo/vfs"
	"github.com/HyunSeob/libtsgo/vfs/iovfs"
)

// Overlay one script on the embedded declarations.
type files struct {
	vfs.FS
	script string
}

func (f files) FileExists(path tspath.RootedFilePath) bool {
	return path == "/script.ts" || f.FS.FileExists(path)
}

func (f files) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if path == "/script.ts" {
		return f.script, true
	}
	return f.FS.ReadFile(path)
}

func program(t *testing.T, script string) *compiler.Program {
	t.Helper()
	ctx := t.Context()
	fs := files{iovfs.From(gojalibs.Libraries, tspath.CaseSensitive), script}
	opts := &core.CompilerOptions{Strict: core.TSTrue, Target: core.ScriptTargetES2020, Lib: []string{"lib.es2020.d.ts"}}
	config := tsoptions.NewParsedCommandLine(opts, []tspath.RootedFilePath{"/script.ts"}, nil, "/", tspath.CaseSensitive)
	p, err := compiler.NewProgram(ctx, compiler.ProgramOptions{
		ProgramConfig: compiler.ProgramConfig{Config: config, SingleThreaded: core.TSTrue},
		ProgramHosts:  compiler.ProgramHosts{Host: compiler.NewCompilerHost(fs, "/", nil, nil, nil)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ds := p.GetProgramDiagnostics(); len(ds) != 0 {
		t.Fatal(ds)
	}
	if ds := p.GetSyntacticDiagnostics(ctx, nil); len(ds) != 0 {
		t.Fatal(ds)
	}
	if p.GetSourceFile("/script.ts") == nil {
		t.Fatal("script missing from program")
	}
	return p
}

func TestES2020(t *testing.T) {
	p := program(t, `const f: Function = () => 1
		declare const pending: Promise<number>
		const values: bigint[] = [BigInt(f()), 2n]`)
	names, err := fs.Glob(gojalibs.Libraries, "lib.*.d.ts")
	if err != nil || len(names) != 36 {
		t.Fatalf("expected 36 libraries, got %d: %v", len(names), err)
	}
	for _, name := range names {
		data, err := gojalibs.Libraries.ReadFile(name)
		if err != nil || len(data) == 0 {
			t.Errorf("reading %s: got %d bytes, error %v", name, len(data), err)
		}
		if p.GetSourceFile(tspath.RootedFilePath("/"+name)) == nil {
			t.Errorf("%s is unreachable from lib.es2020.d.ts", name)
		}
	}
	if ds := p.GetSemanticDiagnostics(t.Context(), nil); len(ds) != 0 {
		t.Fatal(ds)
	}
	if ds := p.GetGlobalDiagnostics(t.Context()); len(ds) != 0 {
		t.Fatal(ds)
	}
}

func TestUnavailableValues(t *testing.T) {
	for _, src := range []string{
		"Intl.NumberFormat()", "new SharedArrayBuffer(4)", "Atomics.wait",
		"Promise.resolve(1)", "new Function()", "eval('1')", "(1).toLocaleString('en-US')",
	} {
		t.Run(src, func(t *testing.T) {
			p := program(t, src)
			if ds := p.GetSemanticDiagnostics(t.Context(), p.GetSourceFile("/script.ts")); len(ds) == 0 {
				t.Errorf("expected a type error for %s", src)
			}
		})
	}
}
