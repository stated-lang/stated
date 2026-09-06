# Checkpoint 35 execution record

The public CLI reuses checkpoint 7's vocabulary/profile because both the
`values-above` expansion and `linear search` membership realization are existing
ordinary definitions.

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-35/fifo.txt \
  -context docs/checkpoints/checkpoint-35/context.json \
  -vocabulary docs/checkpoints/checkpoint-7/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-35/finite.inputs.json -trace
```

The same command accepts `lifo.txt`, `duplicate-seeds.inputs.json`,
`initial-order.inputs.json`, and `empty-seeds.inputs.json`. The cyclic source-body
replacement is directly runnable by changing `-vocabulary` to
`docs/checkpoints/checkpoint-35/cyclic-vocabulary.json` and `-inputs` to
`cyclic.inputs.json`; that vocabulary changes only `integer-selection`'s body
path and keeps its identity, signature, term metadata, binding, and caller.
`expected-failure.txt` is a public compile-failure specimen for the incomplete
recording clause. Budget failure boundaries are reusable public `Compile` and
`Execute` specimens in `engineering/checkpoint35_test.go`.

The admission-disabled cyclic contrast is directly runnable and is expected to
exit with `execution_budget` after 250 steps:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-34/fifo.txt \
  -context docs/checkpoints/checkpoint-35/context.json \
  -vocabulary docs/checkpoints/checkpoint-35/cyclic-vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-35/cyclic.inputs.json -steps 250
```

Recorded finite evidence:

| Source / inputs | Result | Operations |
| --- | ---: | --- |
| FIFO / finite | `[1,2,3]` (151 steps) | 4 membership attempts, 3 records, 3 enqueues, 3 removals, 3 expansions |
| LIFO / finite | `[1,3,2]` (151 steps) | 4 membership attempts, 3 records, 3 enqueues, 3 removals, 3 expansions |
| FIFO / duplicate seeds | `[1]` (53 steps) | second seed rejected before removal |
| FIFO / empty expansion | `[1,2]` (70 steps) | two admitted seeds |
| LIFO / empty expansion | `[2,1]` (70 steps) | two admitted seeds |
| either / empty seeds | `[]` (11 steps) | no membership or expansion call |
| either / cyclic replacement | `[1,2]` (167 steps) | all generated repeats rejected; terminates |
| no admission / cyclic replacement | budget error | work continues; no final collection |

FIFO post-operation pending contents are `[1]`, `[]`, `[2]`, `[2,3]`, `[3]`,
`[]`; LIFO contents are `[1]`, `[]`, `[2]`, `[2,3]`, `[2]`, `[]`. Discovered
contents after successful recordings are `[1]`, `[1,2]`, `[1,2,3]`. Linear
membership comparisons for candidate attempts are independently asserted as
`(1,2)`, `(1,3)`, `(2,3)`, `(1,3)`, `(2,3)`, `(3,3)`. Tests also assert the
membership-decision → discovered-record → enqueue ordering by exact candidate
source identity and activation, and cleanup/failure boundaries by exact steps.
