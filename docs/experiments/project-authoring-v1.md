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
| Entry-point selection | Project-specific in the old multi-purpose CLI | The single computation following the preamble becomes the exported `Compute` function, so there is no separate selector. |
| Go emission | Installed compiler behavior | Performed by `stated`. The author supplies only source and Go output paths. |
| Input values | Call-site data, not authoring information | Supplied as typed arguments when calling the generated `Compute` function. |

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
is the suffix of the source reference `the NAME` and becomes a typed Go
parameter, with hyphens converted to underscores. Declaration order is
preserved. For example, `other-limit` becomes `other_limit`.

Coordinated items are all mandatory and retain authored order. They end in
`and`, never `or`; comma lists require that final connector and may use an
Oxford comma. Every item has an explicit type and name. `another` is limited to
a noninitial item whose explicit type already appeared in that list. It creates
an independent declaration and imposes no equality or inequality on values.

The boundary sentence selects the only top-level computation to compile. The
computation grammar and semantics are otherwise unchanged.

## Source-to-Go interface

Build the compiler once from this repository:

```sh
go build -o /tmp/stated ./cmd/stated
```

Then the exact project compilation command is:

```sh
/tmp/stated -source PROJECT.ce -emit-go generated.go
```

The emitted file is a readable `package generated` containing an exported
`Compute` function. It has no executable wrapper, runtime object, JSON process
protocol, flags, semantic budget, or dependency on this repository. Emission
is currently limited to sequence copying and comparison-filtered, checked
doubling; other resolved operations produce an unsupported diagnostic without
an output artifact.

The command reads no context, vocabulary, profile, implementation source, or
build configuration from the project directory. The maintained language
package is embedded in the compiler. It deterministically parses the preamble,
compiles the remaining controlled-English computation, validates the complete
resolved operation tree, and writes gofmt-formatted Go source.
