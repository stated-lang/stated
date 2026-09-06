# Checkpoint 28 execution record

The public specimens use this directory's context and vocabulary with
`engineering/testdata/profile.json` through `go run ./cmd/describe -execute
-trace`.

| Source | Inputs | Exit | Actual result | Steps |
|---|---|---:|---|---:|
| `final-pair.txt` | `progression.inputs.json` | 0 | pair `[5,8]` | 182 |
| `final-maximum.txt` | `progression.inputs.json` | 0 | integer `8` | 183 |
| `prefix.txt` | `progression.inputs.json` | 0 | `[-3,7,7,8,8]` | 208 |
| `prepared-input.txt` | `progression.inputs.json` | 0 | `[-3,7,7,8,8]` | 229 |
| `final-pair.txt` | `empty.inputs.json` | 0 | pair `[0,-5]` | 20 |
| `prefix.txt` | `empty.inputs.json` | 0 | `[]` | 21 |
| `scalar-composition.txt` | `progression.inputs.json` | 0 | integer `5` | 25 |
| `eager-failure.txt` | `eager-failure.inputs.json` | 1 | none; `execution_overflow` | — |
| `skipped-branch-failure.txt` | `skipped-branch.inputs.json` | 0 | integer `2` | 12 |
| `skipped-branch-failure.txt` | `selected-branch-failure.inputs.json` | 1 | none; `execution_overflow` | — |

For `[-3,7,4,8,7]` from `(0,-5)`, the prepared transition performs five
indexed reads at `0,1,2,3,4`. The trace records five transition entries and
returns, five prepared integer result bindings, five transition comparisons,
five pair constructions, and five replacements. Including the six outer guards
there are eleven comparisons. Each comparison operand carries the indexed
read's semantic identity and activation through its result binding; the
selected pair subtree refers to the same binder. Pair completion and pair result
binding precede replacement.

Switching only `indexed-maximum.txt` to `inline-indexed-maximum.txt` preserves
the definition identity, signature, term metadata, callers, final pair,
observation, and prefixes. The inline source performs eight reads at
`0,0,1,1,2,3,3,4`; the prepared source performs five. The difference follows
the authored preparation, not automatic sharing.

Budget tests interrupt during the indexed read, after its result binding but
before comparison, during selected pair construction, and after completed pair
binding but before replacement. Each cut retains only already-completed trace
work, suppresses downstream comparison/construction/replacement as applicable,
and exposes no final result. A clean later execution is independent. An invalid
reached position fails in preparation before the transition conditional; a
false outer guard enters no transition and performs no read. Marking the
unselected branch-local prepared read deferred fails whole-tree preflight at
zero steps.

Composition tests cover checked addition before a conditional, a unary concept
consuming a prior prepared result, eager preparation before integer and sequence
final computations, and branch-local preparation. They also cover eager unused
overflow, skipped unselected overflow, selected overflow, forward and unresolved
references, two-preparation ambiguity, context collisions, local escape, type
errors, missing clauses, and trailing material.

A prepared copy supplies transition reads through the returned sequence's
identity and activation. Two enclosing ordinary definition instances use
different sequence/state actuals, disjoint nodes and binders, distinct repeated
activations, correct prefixes and read positions, repeatable caller execution,
and mutation-isolated returned sequences. Vocabulary reference forms and
ordinary formal names can be renamed without production-code changes.

Compatibility observations after the conditional lowering repair:

- checkpoint 26 `final-pair.txt`: `[5,30]`, 160 steps (historical cost restored);
- checkpoint 27 `final-pair.txt`: `[5,8]`, 191 steps;
- checkpoint-27 computed conditional tests assert independent integer, sequence,
  and boolean results for both alternatives, plus left-to-right producer order;
- checkpoint-24 repetition guard bindings and budgets remain covered by the full
  suite.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-28/prefix.txt \
  -context docs/checkpoints/checkpoint-28/context.json \
  -vocabulary docs/checkpoints/checkpoint-28/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-28/progression.inputs.json -trace
```

Final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
