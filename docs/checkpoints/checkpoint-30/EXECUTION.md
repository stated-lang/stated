# Checkpoint 30 execution record

These public specimens compile through `cmd/describe` using this directory's
context/vocabulary and `engineering/testdata/profile.json`, then execute with
`-trace`.

| Source | Input focus | Result / diagnostic | Steps | Reads | Authored transitions / outer guards |
|---|---|---|---:|---|---:|
| `duplicate-lower-bound.txt` | `[1,3,3,3,7,9]`, `(0,6)`, target `3` | `1` | 147 | positions `3,1,0`; values `3,3,1` | 3 / 4 |
| `absent-target.txt` | same sequence/interval, target `4` | `4` | 147 | positions `3,5,4`; values `3,9,7` | 3 / 4 |
| `subinterval.txt` | `(2,5)`, target `3` | `2` | 102 | positions `3,2`; values `3,3` | 2 / 3 |
| `empty-interval.txt` | empty sequence, `(0,0)` | `[0,0]` | 15 | none | 0 / 1 |
| `prepared-arguments.txt` | prepared copy, prepared target `4+1` | `2` | 126 | positions `2,1` | 2 / 3 |
| `expected-failure.txt` | `[1]`, invalid caller interval `(1,2)` | `execution_bounds`; empty stdout | — | attempted position `1` | no replacement |

The duplicate specimen publishes interval pairs `(0,3)`, `(0,1)`, `(1,1)`.
The absent specimen publishes `(4,6)`, `(4,5)`, `(4,4)`. The subinterval
specimen publishes `(2,3)`, `(2,2)`. The prepared specimen executes the copy
definition once, computes its target once, and reuses both completed bindings
across its two transition calls.

Operational failure tests additionally interrupt midpoint preparation, after
the read but before pair completion, and after a complete transition result but
before replacement. They cover reached indexed-read bounds failure and checked
subtraction overflow inside the transition. None publishes a replacement or
final result. Whole-tree preflight reaches a deliberately deferred indexed-read
node even for an initially empty interval and fails at zero steps.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-30/duplicate-lower-bound.txt \
  -context docs/checkpoints/checkpoint-30/context.json \
  -vocabulary docs/checkpoints/checkpoint-30/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-30/duplicate.inputs.json -trace
```

The final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
