# ES2020 declarations for synchronous Goja hosts

Import `github.com/HyunSeob/libtsgo/gojalibs` to check scripts against the
globals available in a restricted, synchronous Goja environment. This
package only supplies types. The host still controls runtime globals and
whether scripts may use asynchronous syntax.

```go
libs := iovfs.From(gojalibs.Libraries, tspath.CaseSensitive)
host := compiler.NewCompilerHost(libs, "/", nil, nil, nil)
opts := &core.CompilerOptions{
    Target: core.ScriptTargetES2020,
    Lib:    []string{"lib.es2020.d.ts"},
}
```

Overlay your source files on `libs` before constructing the host. See
[the tests](libs_test.go) for a complete in-memory program. The declarations
live at `/` in this filesystem. The [standard preset](../README.md#embedding)
uses `/libs`. Each package embeds its own files independently.

## Origin and modifications (Apache-2.0 §4(b))

These 36 files come from [microsoft/typescript-go at 89d5d5b](https://github.com/microsoft/typescript-go/tree/89d5d5b2849a0db0957065889ca58536fa6d2e4a/internal/bundled/libs)
under the [Apache License 2.0](LICENSE). See the upstream [NOTICE](NOTICE.txt).
This preset preserves the declarations [adapted by DroidPod](https://github.com/HyunSeob/droidpod/tree/b5517155ddd815532db25550a12f9911d2198225/tsfunnel/tslibs)
byte for byte.

DroidPod modified the ES2020 reference graph and declarations as follows.

- Keep both ES5 decorator dependencies. Remove `Intl`, shared memory
  (`SharedArrayBuffer` and `Atomics`) and their library references.
- Remove locale overloads and the locale-only ES2020 date and number
  libraries. Goja interprets the first argument of a number's
  `toLocaleString` as a radix.
- Remove the global function `eval` and the `Function` and `Promise`
  constructor values. Preserve the `Function` and `Promise<T>` interfaces
  for annotations.
