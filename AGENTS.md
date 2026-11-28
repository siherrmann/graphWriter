# Rules for agents working on graphWriter

These rules apply to every change. Check new and changed code against them before finishing.
They are the project's form of the general Go project rules (the `go-project` skill); where this
file is silent, those apply.

## Code

- As simple as possible, simplify before adding. One clean path: no fallbacks, no migration paths,
  no backwards compatibility (not in production yet), no feature flags, no env switches that change
  behaviour, no debug leftovers.
- Structure and README follow [queuer](https://github.com/siherrmann/queuer). Go best practices,
  utmost security. Mirror existing patterns.
- Errors wrapped with `%w`, checked with `errors.Is` / `errors.As`.
- Doc comment on every exported and every non obvious unexported identifier, starting with the name.
  Package doc on every package. Comments say why, not what, and are true.
- The module depends on nothing but the standard library (and testify in tests): it is imported by
  [miner](https://github.com/siherrmann/miner) and must stay small.

## Layout

graphWriter is a library whose packages are its public API: miner imports the root package,
`model` and `parser`. An import path is part of the contract: renaming or moving a package, or
changing the text format, changes its users too.

- root package `graphWriter`: `Parse` (text to `model.Graph`), `Write` (`model.Graph` to text) and
  the builders (`NewGraph`, `AddNode`, `AddEdge`, ...) that make a graph from plain Go data.
- `model/`: the graph (`Graph`, `Node`, `Edge`, groups, attributes), the token types and
  `ErrInvalid`, the sentinel every parse error wraps.
- `parser/`: the lexer and parser of the text format, and its escaping (`UnescapeText`).
- No `helper`, `util`, `common` package: a function lives next to its callers.

## Format

- One graph has exactly one text: `Write` is deterministic, and `Parse(Write(g))` gives back `g`.
  Every change of the format keeps that round trip and has a test for it.
- An id names one node or one group: `D` and `M` lines refer to it by id alone, so a second
  declaration of an id is a parse error. Carriage returns carry no meaning and are dropped.
- The text is untrusted input (it comes back from an LLM or a frontend): the parser never panics,
  and sizes stay bounded by the input.

## Tests

- One `<source>_test.go` per source file; fakes and helpers live in the test file of the code they
  serve.
- One test function per function and method, unexported ones too: `TestFunc`, `TestType_method`
  (receiver with an upper case first letter, method as written).
- Every case is a subtest (`t.Run`); no `assert` outside subtests (`require` for setup is fine).
  testify only. Case names say the behaviour. Comments only where something is unexpected.
- No `t.Skip`, no env switch that changes what runs.
- `Parse`, the lexer and the escaping have `Fuzz` functions checking that nothing panics and that a
  parsed graph writes and parses back to itself; `make fuzz` fuzzes all of them, a crasher stays in
  `testdata/fuzz` as a seed.
- `make check` must report `0 problems` from `.agents/skills/check-test-rules`.
- Performance work has a `Benchmark` with `b.ReportAllocs()`. A change that does not show in it is
  not made.

## Before finishing

```bash
make check    # gofmt, vet, go test ./..., check-test-rules
make fuzz     # every fuzz target for FUZZTIME (default 30s)
```
