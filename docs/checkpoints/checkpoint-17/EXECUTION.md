# Observed CLI execution

All commands used `go run ./cmd/describe`, `docs/checkpoints/checkpoint-17/context.json`, `docs/checkpoints/checkpoint-17/vocabulary.json`, `engineering/testdata/profile.json`, `-execute`, and `-trace`.

| Source / inputs | Exit | Observed result | Producer entry order |
|---|---:|---|---|
| `unconditional.txt` / `inputs.json` | 0 | `[6,-4,6,0]`, 48 steps | `integer-double` ×4 |
| `retained.txt` / `retained-inputs.json` | 0 | `[6,6]`, 38 steps | `integer-double` ×2 |
| `quadrupling.txt` / `inputs.json` | 0 | `[12,-8,12,0]`, 88 steps | four `integer-quadruple` activations, each containing two `integer-double` activations |
| `prepared-sum.txt` / `inputs.json` | 0 | `8`, 66 steps | `doubled-sequence`, then `integer-double` ×4 |
| `skipped-overflow.txt` / `overflow-inputs.json` | 0 | `[]`, 8 steps | none |
| `reached-overflow.txt` / `overflow-inputs.json` | 1 | no stdout bytes | `execution_overflow` on checked signed-int64 addition |

Example command (substitute the source and inputs from the table):

```sh
go run ./cmd/describe -source docs/checkpoints/checkpoint-17/unconditional.txt -context docs/checkpoints/checkpoint-17/context.json -vocabulary docs/checkpoints/checkpoint-17/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs docs/checkpoints/checkpoint-17/inputs.json -trace
```
