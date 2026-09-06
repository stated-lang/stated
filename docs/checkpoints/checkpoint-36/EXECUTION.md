# Checkpoint 36 execution evidence

Use the public CLI from the repository root:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-36/fifo.txt \
  -context docs/checkpoints/checkpoint-36/context.json \
  -vocabulary docs/checkpoints/checkpoint-36/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-36/graph.inputs.json -trace
```

Replace `fifo.txt` with `lifo.txt`, or use `empty.inputs.json`,
`cycle.inputs.json`, `duplicate-neighbors.inputs.json`, and
`isolated.inputs.json`. `bounds.inputs.json` is the expected failure specimen.

## Recorded results

| Policy / specimen | Result | Row access order |
| --- | --- | --- |
| FIFO graph | `[0,1,2,3,4]` (256 steps) | `0,1,2,3,4` |
| LIFO graph | `[0,2,4,3,1]` (256 steps) | `0,2,4,3,1` |
| empty seeds | `[]` (11 steps) | none |
| two-vertex cycle | `[0,1]` (98 steps) | `0,1` |
| duplicate neighbors | `[0,1]` (101 steps) | `0,1` |
| isolated vertex | `[0]` (43 steps) | `0` |
| bounds failure | no result; `execution_bounds` | successful row 0, then failed row 2 |

For FIFO the exact admission candidates/results are
`0/F,1/F,2/F,3/F,3/T,4/F,0/T`; pending snapshots after each successful insert
or removal are `[0],[],[1],[1,2],[2],[2,3],[3],[3,4],[4],[]`; discovered
snapshots are `[0]`, `[0,1]`, `[0,1,2]`, `[0,1,2,3]`, `[0,1,2,3,4]`.

For LIFO they are `0/F,1/F,2/F,3/F,4/F,0/T,3/T`; pending snapshots are
`[0],[],[1],[1,2],[1],[1,3],[1,3,4],[1,3],[1],[]`; discovered order is the
same. There are five accepted vertices, five removals, and five ordinary
neighbor-definition calls. Duplicate 3 and the edge back to 0 are rejected;
row 4 causes no admission attempt.

Tests additionally cover exact-int64 nested decoding, ownership after returned
mutation, duplicate seeds, self-loops, disconnected vertices, multiple seeds,
source-only body replacement (the independently calculated specimen changes
from `[2,0,3,1]` to `[2,3]` when only neighbors greater than the requested
vertex are retained), vocabulary/formal renaming and binding reorder,
position overflow, budget interruption during neighbor result production,
failure after earlier expansions, empty-path preflight, independently freshened
nested worklist instances, continuation, repeatability, and trace-off zero
snapshot construction.
