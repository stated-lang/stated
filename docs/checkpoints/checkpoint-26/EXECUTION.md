# Checkpoint 26 execution record

Commands use this directory's `context.json` and `vocabulary.json`, plus
`engineering/testdata/profile.json`, through the public `describe` CLI with
`-execute` and `-trace`.

| Source | Inputs | Exit | Actual result | Steps |
|---|---|---:|---|---:|
| `final-pair.txt` | `progression.inputs.json` | 0 | pair `[5,30]` | 160 |
| `final-total.txt` | `progression.inputs.json` | 0 | integer `30` | 161 |
| `prefix.txt` | `progression.inputs.json` | 0 | `[4,11,15,23,30]` | 186 |
| `prepared-input.txt` | `progression.inputs.json` | 0 | `[4,11,15,23,30]` | 207 |
| `final-pair.txt` | `empty.inputs.json` | 0 | pair `[0,10]` | 20 |
| `prefix.txt` | `empty.inputs.json` | 0 | `[]` | 21 |
| `prefix.txt` | `overflow.inputs.json` | 1 | none; empty stdout, `execution_overflow` | — |
| `final-pair.txt` | `bounds-failure.inputs.json` | 1 | none; empty stdout, `execution_bounds` | — |

The primary pair trace records one count preparation returning 5, six guards,
five transition invocations, reads `(0,4),(1,7),(2,4),(3,8),(4,7)`, five pair
constructions, and five atomic replacements. Constructed pairs are
`(1,4),(2,11),(3,15),(4,23),(5,30)`. The first position addition completes as
1 before the first read, but the read position is 0 because both component
expressions use the invocation's immutable input pair.

The prepared specimen enters the copy producer once, then count and all five
transition reads use the completed returned sequence's identity and activation.
No producer reruns. Empty input performs one false guard and no transition or
read.

Tests additionally establish `(2,10)` prefixes `[14,22,29]`, negative values
and cancellation, equal-length zero updates, negative-position ordinary bounds
failure, second-component and direct first-component overflow ordering, bounds
atomicity, and budget interruption in the first component, second component,
and after a complete transition result but before replacement. Failed runs
publish no successful outer result and later executions remain independent.

Replacing only the transition body makes the second component the indexed
value. Positions remain `0..4`, prefixes become `[4,7,4,8,7]`, the final pair
is `(5,7)`, total additions disappear, and position additions remain. Renamed
terms/definitions/formals and reordered metadata behave identically. Nested
ordinary instances bind different sequence/pair actuals, have distinct runtime
scope and activation identities, continue to the caller after the first inner
exit, repeat independently, and return mutation-isolated prefixes.

Example command:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-26/final-pair.txt \
  -context docs/checkpoints/checkpoint-26/context.json \
  -vocabulary docs/checkpoints/checkpoint-26/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-26/progression.inputs.json -trace
```

Final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
