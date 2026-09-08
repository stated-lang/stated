# Stated

The public learning site is authored in [`website/`](website/README.md). It takes
new readers from a first self-declaring project through collections, search,
worklists, tabulation, library authoring, and diagnostics. Build it locally with
`npm ci && npm run docs:dev`; the preferred beginner compiler is
`go build -o /tmp/defdesc-build ./cmd/defdesc-build`.

The executable and package names still use the historical `defdesc`/`defdesc2`
names. “Stated” is the public language name.

## Implementation repository

A small deterministic controlled-English compiler and interpreter, implemented in
Go using only its standard library. Functions obtain meaning from their declared
bodies. The compiler does not attach behavior to familiar names.

The maintained PoC v0.1 release-candidate authoring surface starts at
[`release/README.md`](release/README.md). Its complete differential acceptance
command is:

```sh
go run ./release/acceptance
```

The repository also contains two related historical implementation surfaces: the original expression
language under `language/` and the progressively extended engineering composition
model under `engineering/`. See the [documentation index](docs/README.md) for
the specifications, chronological checkpoint handoffs, execution notes, and
historical proposals.

The top-level `examples/` directory contains runnable source programs for the original
expression-language CLI. Checkpoint-specific prose, metadata, sources, and runtime
inputs live together under `docs/checkpoints/`; historical designs live under
`docs/proposals/`.

Requires Go 1.24 or later. Run from the repository root:

```sh
go test ./...
go vet ./...
go run ./cmd/defdesc examples/choose.ce 'choose among three' boolean:true boolean:false integer:10 integer:20 integer:30
go run ./cmd/defdesc examples/choose.ce 'choose among three' boolean:false boolean:true integer:10 integer:20 integer:30
go run ./cmd/defdesc examples/choose.ce 'choose among three' boolean:false boolean:false integer:10 integer:20 integer:30
go run ./cmd/defdesc examples/boolean.ce decision
```

The four runs print `integer:10`, `integer:20`, `integer:30`, and `boolean:true`,
respectively. General syntax is:

```text
defdesc SOURCE ENTRY [integer:DECIMAL|boolean:true|boolean:false ...]
```

Quote entry names containing spaces; omit their source backticks. Integer tokens
must fit signed 64-bit range, without a leading plus. No floating-point conversion
occurs. Success prints one typed value to stdout and exits 0. Errors print a JSON
diagnostic (`Category`, `Message`, `Location` with `Offset`, `Line`, `Column`) to
stderr and exit nonzero. CLI usage and file errors add `usage` and `io` categories
to the language diagnostic categories in [SPEC.md](docs/checkpoints/checkpoint-1/SPEC.md).

`language.Compile(source)` parses and checks the whole document, including both
branches and all call-graph components. `Program.Run(entry, []language.Value)`
validates the entry and arguments, then interprets private typed nodes with resolved
definition/parameter indices. Use `language.Int` and `language.Bool` to construct
arguments; results expose `Type()` and a precision-preserving `String()`.

To compose another function, append this ordinary source to `examples/choose.ce`
(or a copy), then run it with entry `'fresh caller'` and no arguments:

```text
define `fresh caller` accepting () returning integer.
Its result is the result of `choose among three` with (false, false, 101, 202, 303).
```

It returns `integer:303` with no compiler changes; an automated test checks this
addition. Other tests cover renaming, changed callee bodies, forward references,
independent declaration order, composition forms, invalid programs, runtime input,
and int64 boundaries. Generated payload tests use seed `20260905` and explicit
truth-table expectations.

The evaluator's conditional case evaluates its condition and returns from exactly
one branch. Its call case traverses the argument slice in order, evaluates each
argument once into a new value slice, then evaluates the resolved callee body.
This is a source-review finding; returned values in this pure terminating language
alone do not prove evaluation order or evaluation counts.

## Original expression-language boundary

The commands and API above describe checkpoint 1's expression language. That
language has no arithmetic, comparisons, collections, mutation, loops, recursion,
generics, effects, optimizer, code generator, or grammar extensions. Parsing,
checking, and evaluation use recursive Go functions; there is no resource quota
for adversarially deep or expensive inputs. See the
[checkpoint 1 handoff](docs/checkpoints/checkpoint-1/CHECKPOINT-1.md) and [language specification](docs/checkpoints/checkpoint-1/SPEC.md).

Later checkpoint documents describe the separate engineering composition model;
the [checkpoint 47 handoff](docs/checkpoints/checkpoint-47/CHECKPOINT-47.md) is the latest record.
