# Checkpoint 34 execution record

The public `cmd/describe` CLI uses the checkpoint-7 vocabulary because
checkpoint 34 intentionally reuses its existing `values-above` concept and
ordinary `integer-selection` definition unchanged.

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-34/fifo.txt \
  -context docs/checkpoints/checkpoint-34/context.json \
  -vocabulary docs/checkpoints/checkpoint-7/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-34/finite.inputs.json -trace
```

Recorded successful specimens:

| Source / inputs | Result | Required schedule |
| --- | ---: | --- |
| FIFO / finite | `[1,2,3,3]` (117 steps) | 4 removals, 4 result appends, 4 expansion calls, 4 total worklist insertions |
| LIFO / finite | `[1,3,2,3]` (117 steps) | 4 removals, 4 result appends, 4 expansion calls, 4 total worklist insertions |
| FIFO / initial order | `[1,2]` (46 steps) | both seeds loaded before removal |
| LIFO / initial order | `[2,1]` (46 steps) | both seeds loaded before removal |
| either / empty seeds | `[]` (10 steps) | no removal or expansion call |

For finite FIFO, post-operation pending contents are `[1]`, `[]`, `[2]`,
`[2,3]`, `[3]`, `[3,3]`, `[3]`, `[]`. For finite LIFO they are `[1]`, `[]`,
`[2]`, `[2,3]`, `[2]`, `[]`, `[3]`, `[]`. These sequences were specified in
tests independently of the resolved graph.
