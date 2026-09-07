# Checkpoint 38 execution evidence

Run the public Fibonacci fixture from the repository root:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-38/fibonacci.txt \
  -context docs/checkpoints/checkpoint-38/context.json \
  -vocabulary docs/checkpoints/checkpoint-38/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-38/fibonacci.inputs.json -trace
```

Use `position-addition.txt` with `position.inputs.json` for the second
recurrence. `zero.inputs.json` succeeds without extension;
`insufficient.inputs.json` and `overflow.inputs.json` fail without stdout from
the CLI.

## Recorded observations

| Specimen | Result | Recurrence calls | Length guards | Steps |
| --- | --- | ---: | ---: | ---: |
| Fibonacci, seeds `[0,1]`, length 8 | `[0,1,1,2,3,5,8,13]` | 6 | 7 | 174 |
| position addition, seeds `[10]`, length 5 | `[10,11,13,16,20]` | 4 | 5 | 91 |
| empty seeds, length 0 | `[]` | 0 | 1 | fixture succeeds |

Fibonacci indexed-read positions are exactly
`1,0,2,1,3,2,4,3,5,4,6,5`. Extension appends occur at positions 2 through 7
and steps `33,58,83,108,133,158`; each corresponding definition return occurs
one step earlier, after both reads. Position addition receives parameters
`1,2,3,4`.

Trace assertions identify the one table store and activation used by every
length observation, invocation source binding, and indexed read. They also
identify each returned integer's source activation, its result binder and
binder activation, and the exact binding consumed by append. Each invocation's
scalar parameter equals its preceding observed table length.

Automated evidence independently covers equal and smaller requested lengths,
empty/zero, duplicate seeds, nonpositive requests, insufficient Fibonacci
seeds both reached and guarded away, overflow from `[MaxInt64,1]`, read bounds,
budget interruption during recurrence, interruption after result production
before append, skipped-body preflight, input and returned-result ownership,
trace-disabled execution, source-body replacement, vocabulary-only renaming,
formal-binding reorder, incompatible and ambiguous inputs/recurrences, malformed
extension syntax, caller-local capture rejection, two fresh tabulation-bearing
definition instances, and the checkpoint-37 inner-stop/caller-traversal case.
