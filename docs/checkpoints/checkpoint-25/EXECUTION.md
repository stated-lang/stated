# Checkpoint 25 execution record

The public CLI specimens use this directory's `context.json` and
`vocabulary.json` with `engineering/testdata/profile.json`. Commands ran from
the repository root with `go run ./cmd/describe`, `-execute`, and the named
input fixture. Trace claims below were collected with `-trace`.

| Source | Inputs | Exit | Result | Steps | Reads `(position,value)` |
|---|---|---:|---|---:|---|
| `final.txt` | `progression.inputs.json` | 0 | `3` | 58 | `(0,2),(2,1),(1,3)` |
| `prefix.txt` | `progression.inputs.json` | 0 | `[2,1,3]` | 65 | `(0,2),(2,1),(1,3)` |
| `prepared-input.txt` | `progression.inputs.json` | 0 | `[2,1,3]` | 80 | `(0,2),(2,1),(1,3)` |
| `prefix.txt` | `zero-updates.inputs.json` | 0 | `[]` | 14 | none |
| `prefix.txt` | `bounds-failure.inputs.json` | 1 | none | — | `(0,1),(1,5)`, then attempted `5` |
| `prefix.txt`, `-steps 80` | `budget-exhaustion.inputs.json` | 1 | none | 80 | repeated position `0` |

The primary traces record `0 -> 2 -> 1 -> 3`, four pre-update guards, three
transition entries/returns, three result bindings, three atomic replacements,
and (for prefixes) three appends. Each update orders guard success, transition
entry, indexed read, transition return, binding, replacement, then optional
append. The fourth guard reads state `3` and exits.

Direct reads name `input:reference`. Prepared reads all name completed copy
`instance1/store2/returned`, activation `9`; the copy enters once before the
first guard. Tests also show preparation completes under an initially false
guard while no transition/read occurs.

For `[1,5]`, state `0`, limit `6`, two transitions publish `1` and `5`; the
later read at position `5` fails. The failing transition publishes no
replacement/append and the CLI emits no successful stdout. The cycle fixture
fails with `execution_budget` at 80 steps and also has empty stdout. Both exit
1.

Tests additionally cover negative/equal-length/empty bounds, failure after
successful replacements, distinct `[2,3,1]` versus copy `[2,3,1,2]`, the
historical mandatory first transition, whole-tree preflight, cleanup, and
independent executions. Replacing only the transition body with “Return the
requested position.” causes no indexed reads and budget exhaustion; restoring
the body restores termination.

An ordinary parameterized sequence definition contains the repetition and
derives its limit through eager count. One caller instantiates it for two actual
sequences. Traces show fresh wrappers, accumulators, stores, scopes, exit
targets, and transition activations; reads name the corresponding actual.
Existing copy-on-return checks protect inputs and later results from mutation.

Diagnostics cover missing/wrong operands, ambiguity before type filtering,
unprepared computed sources, missing/duplicate/unknown/incompatible realization
bindings, incompatible frames/results, sequence arguments on unary transitions,
trailing material, escaped references, and ambient caller capture.

The transition frame's semantic role names `state`, `source`, and `result` are
fixed. Participant declaration order is not significant, and definition
identities, ordinary formal names, and realization binding order are separately
configurable; bindings provide the explicit mapping.

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-25/final.txt \
  -context docs/checkpoints/checkpoint-25/context.json \
  -vocabulary docs/checkpoints/checkpoint-25/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-25/progression.inputs.json -trace
```

Final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
