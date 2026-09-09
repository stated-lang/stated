# Checkpoint 23 execution record

The following commands were run from the repository root with Go 1.24.3. Each
used `docs/checkpoints/checkpoint-23/context.json`,
`docs/checkpoints/checkpoint-23/vocabulary.json`, and
`engineering/testdata/profile.json`, plus `-execute -trace` and the named input
fixture.

| Source | Inputs | Result | Steps | Indexed positions |
|---|---|---:|---:|---|
| `gather.txt` | `gather-inputs.json` | `[30,10,30]` | 25 | `2,0,2` |
| `guarded-gather.txt` | `guarded-inputs.json` | `[20]` | 17 | `1` |
| `computed-positions.txt` | `computed-inputs.json` | `[10,30,50]` | 43 | `0,2,4` |
| `prepared-source.txt` | `prepared-inputs.json` | `[2,9]` | 60 | `1,0` |
| `state-driven.txt` | `state-inputs.json` | `[10,20,30]` | 54 | `0,1,2` |

The successful command shape was:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-23/gather.txt \
  -context docs/checkpoints/checkpoint-23/context.json \
  -vocabulary docs/checkpoints/checkpoint-23/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-23/gather-inputs.json -trace
```

The gather trace recorded three independent reads from `input:reference`, with
positions and values `(2,30)`, `(0,10)`, and `(2,30)`. Each read was followed by
its result binding and append. The guarded trace visited `-1` but emitted no read
or append for that rejected occurrence. The computed trace entered and returned
from `integer-double` exactly once before each read. The prepared trace completed
`stable-integer-collection` once before the input traversal; both reads named the
same returned sequence identity and activation. The state-driven trace repeated
`accumulator_replace`, `indexed_read`, `insert`, `greater_than` for states
`0,1,2`.

`bounds-failure.txt` with `bounds-inputs.json` exited 1 after the successful
read/append at position 0 and diagnosed:

```json
{"category":"execution_bounds","message":"indexed-read position 3 is outside sequence length 3","reference":"body.items[1].items[0].items[0]","at":{"kind":"source","span":{"start":125,"end":183,"line":1,"column":126}}}
```

No result collection was emitted and position 1 never began. The error origin is
the authored indexed-read phrase.

`position-overflow.txt` with `overflow-inputs.json` exited 1 before any indexed
read event and diagnosed `execution_overflow` for checked addition of
`MaxInt64 + 1`.

The final repository verification record is maintained by the checkpoint tests:

```text
go test ./... -count=1
go vet ./...
git diff --check
```

All three gates passed on the final tree. The test run passed
`cmd/stated-expr`, `cmd/describe`, `engineering`, and `language`; vet reported no
findings and the diff check reported no whitespace errors.
