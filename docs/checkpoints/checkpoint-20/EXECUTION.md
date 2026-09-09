# Checkpoint 20 execution record

Commands use `docs/checkpoints/checkpoint-20/context.json`, `docs/checkpoints/checkpoint-20/vocabulary.json`, and `engineering/testdata/profile.json` with `go run ./cmd/describe -execute -trace`.

| Source / inputs | Exit | Observed result | Steps / evidence |
|---|---:|---|---|
| `fibonacci.txt` / `fibonacci-inputs.json` | 0 | `pair<int64,int64> [5,8]` | 69; five complete pair constructions and replacements |
| `sum-count.txt` / `sum-count-inputs.json` | 0 | `pair<int64,int64> [30,5]` | 74; additions and pair construction occur first-component then second-component |
| `sum-count.txt` / `empty-inputs.json` | 0 | `pair<int64,int64> [9,-2]` | 4; no update activation |
| `sum-count.txt` / `first-overflow-inputs.json` | 1 | `execution_overflow`, no result JSON | failure in the first component expression; second does not execute |
| `sum-count.txt` / `second-overflow-inputs.json` | 1 | `execution_overflow`, no result JSON | first component returns `1`; second fails; no pair construction/replacement |

Representative command:

```text
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-20/fibonacci.txt \
  -context docs/checkpoints/checkpoint-20/context.json \
  -vocabulary docs/checkpoints/checkpoint-20/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-20/fibonacci-inputs.json -trace
```

Verification:

```text
go test ./... -count=1
PASS (cmd/stated-expr, cmd/describe, engineering, language)

go vet ./...
PASS (no output)

git diff --check
PASS (no output)
```
