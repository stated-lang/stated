# Checkpoint 42 execution evidence

All specimens use `docs/checkpoints/checkpoint-42/vocabulary.json` and
`engineering/testdata/profile.json`. A representative public command is:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-42/construction.txt \
  -context docs/checkpoints/checkpoint-42/construction.context.json \
  -vocabulary docs/checkpoints/checkpoint-42/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-42/construction.inputs.json -trace
```

Substitute the matching source, context, and inputs files for the other rows.

## Recorded successful results

| Fixture | Public result | Steps |
| --- | --- | ---: |
| `empty-construction.txt` | `[]` | 8 |
| `singleton-construction.txt` | `[1]` | 15 |
| `construction.txt` | `[3,8,3]` | 35 |
| `prepared-reuse.txt` | `[3,8,3]` | 43 |
| `fibonacci.txt` | `[0,1,1,2,3,5,8,13]` | 189 |
| `nonadjacent.txt` | `15` | 237 |
| `self-contained.txt`, input `[4,7,4,8,7]` | `15` | 261 |
| `self-contained.txt`, input `[]` | `0` | 66 |
| `self-contained.txt`, input `[-4,-1,-7]` | `0` | 195 |

The self-contained ordinary definition has only its problem sequence formal.
Its body prepares input length plus two, constructs two checked-subtraction zero
seeds, runs the existing external-input tabulation, and returns the final table
entry. The public body prepares that sequence-to-int64 concept and passes its
integer into an ordinary one-element construction consumed by the existing sum
aggregation. Neither seeds nor requested table length occur in its public context
or inputs.

## Ordered trace specimen

For `construction.txt`, the construction store is `store2`, activation 3.
Element bindings/appends occur at steps `5/6`, `14/15`, and `17/18`, producing
`3`, `8`, and `3`. The sole `integer-double` activation lies between the two
initial-value evaluations (enter step 10, return step 14). Every append operand
names its corresponding `constructedElement` binder and binder activation; the
middle append also carries the ordinary definition result source and activation.
The private sequence returns and completes at step 22, and only then does the
outer collection create its destination at step 24.

Prepared-reuse tests prove the later visits name the exact source identity and
activation published by the single prepared sequence binding. Independent
definition-instance tests prove distinct prefixed stores and activations plus
the expected formal-to-actual bindings.

## Failures and placement

`overflow.txt` appends its first element, begins and fails its second element in
checked doubling, never begins the third authored doubling, publishes no result,
and releases its private store. `bounds.txt` similarly fails in its second
element and skips the third. `malformed.txt` rejects a missing expression after
`followed by`.

Automated tests additionally cover budget interruption during an element and
after its completed binding but before append, unselected-branch runtime skipping,
whole-tree preflight rejection in that same branch, non-`int64` elements,
trailing material, unresolved constructed-result references, construction/context
ambiguity, cleanup, and unaffected later execution. Trace-off runs have equal
semantics without snapshots.

## Verification

The checkpoint test suite exercises the public `Compile`/`Execute` API and
`cmd/describe` CLI fixtures. The final repository gates are:

```sh
go test ./... -count=1
go vet ./...
git diff --check
```

Checkpoint 38 through 41 tests, including their recorded unchanged-description
step costs, remain in the full suite and pass without source rewrites.
