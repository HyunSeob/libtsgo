# libtsgo

Pure Go repackaging of `microsoft/TypeScript/tsc/internal` for embedding the
TypeScript 7 compiler in Go 1.27+. This snapshot tracks
[microsoft/TypeScript at 89f33179f4362995cc4a9d523e49493f52127b31](https://github.com/microsoft/TypeScript/tree/89f33179f4362995cc4a9d523e49493f52127b31/tsc)
(`7.2.0-dev`). It is an independent distribution under the
[Apache License 2.0](LICENSE). See [NOTICE.txt](NOTICE.txt) for attribution.
Pin a module version because the upstream internal APIs can change.

```sh
go get github.com/HyunSeob/libtsgo@v0.2.0
```

The public packages include the parser, AST, binder, checker, compiler,
transformers, printer and Go filesystem adapter. The root package embeds
the original ES2020 library and all its reference dependencies, including
Intl, shared memory and decorators. Import only the subpackages you need
to supply your own declarations. Diagnostics use the generated English
messages. The CLI, language server, IPC, JSON-RPC, external content mapper
process host and translations are excluded.

## Embedding

For a complete in-memory program, see [the tests](limits_test.go). Wrap
`iovfs.From(libtsgo.Libraries, tspath.CaseSensitive)` with your own source
file overlay. Pass it to `compiler.NewCompilerHost` with library directory
`"/libs"` and set `core.CompilerOptions.Lib` to `[]string{"lib.es2020.d.ts"}`.

For synchronous Goja hosts, import [`github.com/HyunSeob/libtsgo/gojalibs`](gojalibs/)
and use `iovfs.From(gojalibs.Libraries, tspath.CaseSensitive)` with library
directory `"/"` and the same `Lib` option. This preset omits Intl, shared
memory, locale overloads and the global values eval, Function and Promise.
Each preset embeds only its own declarations.

Provide an emit `WriteFile` callback for a read-only filesystem.

## Optional resource limits

All added limits default to zero (disabled). Upstream compiler diagnostics
and built-in limits still apply. Set the following values in Go. The checker
limits are excluded from tsconfig and copied by `CompilerOptions.Clone`.

```go
sf := parser.ParseSourceFileWithLimits(ctx, opts, source, core.ScriptKindTS,
    parser.ParseLimits{MaxSteps: 100_000, MaxDepth: 512})

options.CheckerLimits = core.CheckerLimits{
    MaxTypes:             100_000,
    MaxTypeElements:      1_000_000,
    MaxLiteralBytes:      256 << 10,
    MaxTotalLiteralBytes: 8 << 20,
}
```

- **Parsing**. Use the bounded function in your host's `GetSourceFile` for
  each file that needs limits. Steps count token scans, speculative marks
  and finished nodes, including work later rewound. Depth counts nested
  type and assignment parsing. Exhaustion panics with `parser.ErrParseLimit`.
  A non-nil context is checked at entry and every 256 steps and raises
  `ctx.Err()` on cancellation. Ordinary `ParseSourceFile` has no added limits.
- **Type checking**. `MaxTypes` counts types, synthesized symbols and
  instantiations together, including checker initialization. `MaxTypeElements`
  counts mapped members, instantiation lists, type arguments and union
  flattening. Both raise `checker.ErrTypeLimit`. All counters are per checker.
- **Literal expansion**. Constant string addition, template evaluation
  and template literal types share the per-expansion and cumulative byte
  budgets. Unresolved template placeholders cost 24 bytes each. Exhaustion
  raises `evaluator.ErrLiteralLimit`. Standalone evaluators can pass
  `&evaluator.LiteralBudget{MaxSingle: n, MaxTotal: m}` to
  `evaluator.NewEvaluatorWithBudget`. The original constructor stays unlimited.
- **Output**. Set `compiler.EmitOptions.CheckOutput` to a `func(size int)`
  to check prospective bytes before growth or reservation, including
  indentation and newlines. For a standalone writer use
  `printer.NewCheckedTextWriter(newLine, indentSize, checkOutput)`.
  The count resets on writer clear. A nil callback does nothing.
- **Cancellation**. Pass a context to program operations and check
  `ctx.Err()` before consuming results. Semantic checking and single-threaded
  emit scope it to checker work. For direct, exclusive checker use,
  `defer ch.UseContext(ctx)()` restores the previous context on exit.

**Recovery contract.** Set `compiler.ProgramConfig.SingleThreaded` to
`core.TSTrue` before enabling limits or using a callback that can panic.
Use one goroutine per program. Recover expected panics on that goroutine
around the entire operation, including construction, and re-panic unexpected
values. Discard a canceled or interrupted program and its checker. A caller
cannot recover a panic on a parallel compiler worker. These counters bound
specific operations and provide no hard memory, CPU or process isolation.

## Syncing upstream

1. Clone `https://github.com/microsoft/TypeScript.git` on `main`. Record
   `git rev-parse HEAD` and the version in `tsc/internal/core/version.go`.
2. From `tsc/`, run `go list -deps -json ./internal/compiler ./internal/vfs/iovfs`.
   Union the internal production GoFiles across Darwin, Linux, Android and
   Windows. Keep generated Go, remove go:generate lines and files left
   empty. Replace `github.com/microsoft/TypeScript/tsc/internal/` imports
   with `github.com/HyunSeob/libtsgo/`. Mark modified sources with a
   libtsgo modification notice. Exclude ipc, jsonrpc, contentmapper/hostimpl.go
   and diagnostics/loc_generated.go. Retain the English fallback.
3. Copy `tsc/LICENSE` and root `NOTICE.txt` verbatim. Starting at
   `tsc/internal/bundled/libs/lib.es2020.d.ts`, recursively copy every
   reference-lib dependency unmodified to `libs/`. Remove stale files.
4. Review the resource hook diff against the previous plain snapshot,
   including new allocation paths and compiler option cloning and equality.
   Reapply it, update the tests and run `go mod tidy`, `go vet ./...`,
   `go test -race ./...` and
   `CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build ./...`.
