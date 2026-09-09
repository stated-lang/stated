# Checkpoint 19 execution record

Commands use `docs/checkpoints/checkpoint-19/context.json`, `docs/checkpoints/checkpoint-19/vocabulary.json`, and `engineering/testdata/profile.json` with `go run ./cmd/describe -execute -trace`.

| Source / inputs | Exit | Observed result | Steps / trace evidence |
|---|---:|---|---|
| `final.txt` / `inputs.json` | 0 | `int64 7` | 25; two visits, replacements, comparisons; one traversal exit; final return follows |
| `prefix.txt` / `inputs.json` | 0 | `[3,7]` | 32; two appends before their comparisons; `100` unvisited |
| `prefix.txt` / `equality-inputs.json` | 0 | `[2,5,6]` | 45; comparison at `5` is false |
| `prefix.txt` / `initial-above-inputs.json` | 0 | `[-10,20]` | 32; first comparison uses `-10`, not initial `10` |
| `doubled-prefix.txt` / `doubled-inputs.json` | 0 | `[1,4,11]` | 63; fourth occurrence unvisited |
| `prefix.txt` / `skipped-overflow-inputs.json` | 0 | `[1]` | 19; second overflowing update unvisited |
| `prefix.txt` / `reached-overflow-inputs.json` | 1 | `execution_overflow`, no result JSON | equality at `1` continues; second update fails before replace/append/compare |
| `prefix.txt` / `empty-inputs.json` | 0 | `[]` | 5; no update or comparison |
| `prefix.txt` / `no-match-inputs.json` | 0 | `[1,3]` | 31; exhaustive traversal, no exit |
| `prefix.txt` / `last-inputs.json` | 0 | `[1,3]` | 32; successful exit on final occurrence |
| `prepared-limit.txt` / `prepared-limit-inputs.json` | 0 | `[3,7]` | 53; prepared count `5` returned once and reused twice |
| `producer-consumer.txt` / `producer-consumer-inputs.json` | 0 | `int64 10` | 59; producer returns `[3,7]` once; sum consumes both returned values |

Representative command:

```text
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-19/prefix.txt \
  -context docs/checkpoints/checkpoint-19/context.json \
  -vocabulary docs/checkpoints/checkpoint-19/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-19/inputs.json -trace
```

Final verification:

```text
go test ./... -count=1
PASS (cmd/stated-expr, cmd/describe, engineering, language)

go vet ./...
PASS (no output)

git diff --check
PASS (no output)
```
