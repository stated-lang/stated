# Checkpoint 29 execution record

The public specimens use this directory's context and vocabulary with
`engineering/testdata/profile.json` through `go run ./cmd/describe -execute
-trace`.

| Source | Inputs | Exit | Exact result / diagnostic | Steps |
|---|---|---:|---|---:|
| `subtraction.txt` | `arithmetic.inputs.json` | 0 | `[8,18]` | 20 |
| `subtraction.txt` | `large.inputs.json` | 0 | `[9223372036854775806]` | 12 |
| `halving.txt` | `halving.inputs.json` | 0 | `[-2,-2,0,0,0,2,2]` | 102 |
| `prepared-arithmetic.txt` | `arithmetic.inputs.json` | 0 | `[14,24]` | 23 |
| `division-branch.txt` | `skipped.inputs.json` | 0 | `[4,7]`; no division | 12 |
| `division-branch.txt` | `reached.inputs.json` | 1 | `execution_division_by_zero`; empty stdout | — |
| `overflow.txt` | `overflow.inputs.json` | 1 | `execution_overflow`; empty stdout | — |

Successful arithmetic trace events include exact left/right values, operand
references, computed source identities and activations where applicable, and
the exact int64 result. JSON runtime inputs and outputs decode directly as
int64; the large specimen does not pass through float64.

Focused tests additionally establish signed subtraction boundaries, every sign
combination and remainder direction for division, zero numerator/divisor,
`MinInt64/1`, `MinInt64/-1`, `MinInt64/MinInt64`, and deterministic seeded
`math/big` oracles. Failed left operand definitions suppress the right operand;
failed right operands suppress validation. A failed pair component prevents
pair publication and accumulator replacement. Prepared quotients execute once
and are reused; duplicated inline quotients execute independently.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-29/halving.txt \
  -context docs/checkpoints/checkpoint-29/context.json \
  -vocabulary docs/checkpoints/checkpoint-29/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-29/halving.inputs.json -trace
```

Final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
