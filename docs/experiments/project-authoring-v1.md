# Single-document project authoring experiment

This experiment is additive to the preserved PoC v0.1 release. It closes one
specific authoring gap: runtime input declarations now travel in the same
controlled-English document as the computation, while the maintained release
vocabulary, ordinary definitions, profile, and Go backend remain installed
compiler configuration.

## Requirement classification

| Existing compiler requirement | Classification | Experiment treatment |
| --- | --- | --- |
| Context input IDs, reference forms, and types | Project-specific | Declared in the controlled-English preamble; the reference form is deterministically `the NAME`. |
| Vocabulary terms and ordinary definition bodies | Installed compiler/library configuration | Embedded unchanged from `release/library/`. |
| Storage/profile choices | Installed compiler/library configuration | Embedded unchanged from `release/library/profile.json`. |
| Entry-point selection | Project-specific in the old multi-purpose CLI | The single computation following the preamble is the executable entry point, so there is no separate selector. |
| Go emission and `go build` flags | Installed build configuration | Performed by `defdesc-build`. The author supplies only source and output paths. |
| Runtime values | Runtime data, not authoring information | Supplied as one exact JSON object on stdin to the generated executable. |

The compiler does not derive declarations from a natural-language task. It
constructs its context only from the submitted document and rejects a document
without declarations or a computation.

## Added grammar

One or more declarations precede the existing controlled-English computation;
a declaration sentence may coordinate multiple items:

```text
The program accepts an integer named NAME.
The program accepts an integer sequence named NAME.
The program accepts an integer sequence named input, an integer named lower, and another integer named upper.
The program computes the following result.
COMPUTATION
```

`NAME` is one ASCII controlled-English word; internal hyphens are allowed. It
is both the exact, case-normalized runtime JSON key and the suffix of the source
reference `the NAME`. Declaration order is preserved. For example, a name
`limit` is read in the computation as `the limit` and at runtime as the JSON
key `"limit"`.

Coordinated items are all mandatory and retain authored order. They end in
`and`, never `or`; comma lists require that final connector and may use an
Oxford comma. Every item has an explicit type and name. `another` is limited to
a noninitial item whose explicit type already appeared in that list. It creates
an independent declaration and imposes no equality or inequality on values.

The boundary sentence selects the only top-level computation as the executable
entry point. The computation grammar and semantics are otherwise unchanged.

## Source-to-binary interface

Build the compiler once from this repository:

```sh
go build -o /tmp/defdesc-build ./cmd/defdesc-build
```

Then the exact project build command is:

```sh
/tmp/defdesc-build -source PROJECT.ce -output EXECUTABLE
```

The command reads no context, vocabulary, profile, implementation source, or
build configuration from the project directory. The maintained language
package is embedded in the compiler. It deterministically parses the preamble,
compiles the remaining controlled-English computation, emits a temporary
standalone Go main package, and invokes `go build` for the requested output.

## Generated process interface

The executable accepts no positional arguments and only the optional positive
`-steps N` semantic budget (default `100000`). It reads all of stdin and
requires exactly one JSON object. That object must contain every declared key
exactly once and no unknown keys. Integers must be signed 64-bit JSON integers;
integer sequences must be JSON arrays of such integers. Nulls, fractions,
out-of-range integers, wrong shapes, duplicate keys, malformed JSON, and
trailing JSON are rejected.

Success exits zero, writes exactly one JSON object plus a newline to stdout,
and leaves stderr empty. A sequence result has this shape:

```json
{"result_type":"sequence<int64>","result":[1,2],"steps":12}
```

Failure exits nonzero, leaves stdout empty, and writes one JSON diagnostic plus
a newline to stderr. Checked-arithmetic overflow has category
`execution_overflow`; input errors have category `runtime_input`.

The generated program contains its runtime and compiled computation and can be
copied to and run from a clean directory without this repository.
