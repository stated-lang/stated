# Checkpoint 21 execution record

Commands use `docs/checkpoints/checkpoint-21/context.json`, `docs/checkpoints/checkpoint-20/vocabulary.json`, and `engineering/testdata/profile.json` with `go run ./cmd/describe -execute`.

| Source / inputs | Exit | Observed result | Steps |
|---|---:|---|---:|
| `final.txt` / `sum-inputs.json` | 0 | `int64 30` | 75 |
| `prefix.txt` / `fibonacci-inputs.json` | 0 | `sequence<int64> [1,1,2,3,5]` | 100 |
| `stopped.txt` / `sum-inputs.json` | 0 | `sequence<int64> [4,11,15]` | 81 |
| `computed.txt` / `computed-inputs.json` | 0 | `sequence<int64> [2,6]` | 57 |
| `final.txt` / `empty-inputs.json` | 0 | `int64 10` | 5 |
| `overflow.txt` / `overflow-inputs.json` | 1 | `execution_overflow`; no result JSON | failure in ordinary `double.txt` after replacement, before append/stop |

Representative command:

```text
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-21/stopped.txt \
  -context docs/checkpoints/checkpoint-21/context.json \
  -vocabulary docs/checkpoints/checkpoint-20/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-21/sum-inputs.json -trace
```

The engineering trace assertions record five sum/count updates plus one final observation, per-occurrence replacement/observation/append ordering, prefix-before-stop ordering, successful targeted exit before final observation, independent unary-definition activations, result-binding provenance, and absence of public partial results on failure.

Final verification:

```text
go test ./... -count=1
PASS (cmd/stated-expr, cmd/describe, engineering, language)

go vet ./...
PASS (no output)

git diff --check
PASS (no output)
```
