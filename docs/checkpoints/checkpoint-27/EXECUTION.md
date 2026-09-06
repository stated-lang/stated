# Checkpoint 27 execution record

These public specimens use this directory's context and vocabulary with
`engineering/testdata/profile.json` through `go run ./cmd/describe -execute
-trace`.

| Source | Inputs | Exit | Actual result | Steps |
|---|---|---:|---|---:|
| `final-pair.txt` | `progression.inputs.json` | 0 | pair `[5,8]` | 191 |
| `final-maximum.txt` | `progression.inputs.json` | 0 | integer `8` | 192 |
| `prefix.txt` | `progression.inputs.json` | 0 | `[-3,7,7,8,8]` | 217 |
| `prepared-input.txt` | `progression.inputs.json` | 0 | `[-3,7,7,8,8]` | 238 |
| `final-pair.txt` | `empty.inputs.json` | 0 | pair `[0,-5]` | 20 |
| `prefix.txt` | `empty.inputs.json` | 0 | `[]` | 21 |
| `prefix.txt` | `condition-failure.inputs.json` | 1 | none; empty stdout, `execution_bounds` | — |
| `selected-alternative-failure.txt` | matching failure inputs | 1 | none; empty stdout, `execution_overflow` | — |

The primary trace records one count preparation, six outer guards, five
transition calls, five transition comparisons, five position increments, five
pair constructions, and five atomic replacements. Outer and inner comparisons
have different semantic IDs and activations. States are
`(1,-3),(2,7),(3,7),(4,8),(5,8)`.

Read `(position,value)` order is
`(0,-3),(0,-3),(1,7),(1,7),(2,4),(3,8),(3,8),(4,7)`.
Replacing alternatives therefore rerun their branch-local indexed reads rather
than reuse the condition result. Equality and values below the maximum select
the preserving alternative.

Tests also cover all-negative values, repeated maxima, an initial maximum above
all inputs, equality, nonzero starting positions, and empty input. Computed
conditional operands execute and bind left-to-right for boolean, integer, and
sequence alternatives. Eager outer preparations and selected-only branch
preparations retain their placement; repeated expressions instantiate twice.

Failure evidence covers left and right operand suppression, transition-condition
bounds failure, selected-alternative overflow, skipped unselected overflow,
whole-tree preflight of an unselected deferred alternative, and budget cuts in
condition evaluation, selected-alternative evaluation, and after completed pair
binding but before replacement. None publishes a successful partial result.

Replacing only the maximum definition body with indexed summation yields
prefixes `[-8,-1,3,11,18]`, five reads, and no transition-level comparisons;
restoring it recovers `[-3,7,7,8,8]`. Prepared reads use the completed copy's
identity and activation. Renaming terms, definitions, and formals and reordering
participants does not change behavior. Nested ordinary instances have disjoint
guard/branch binders, stores, scopes, and exit targets, distinct runtime
activations, correct actual sources, caller continuation, repeatability, and
mutation-isolated returned prefixes.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-27/final-pair.txt \
  -context docs/checkpoints/checkpoint-27/context.json \
  -vocabulary docs/checkpoints/checkpoint-27/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-27/progression.inputs.json -trace
```

Final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
