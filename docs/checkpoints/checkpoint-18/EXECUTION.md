# Checkpoint 18 execution record

Commands use `docs/checkpoints/checkpoint-18/context.json`, `docs/checkpoints/checkpoint-18/vocabulary.json`, and `engineering/testdata/profile.json` with `go run ./cmd/describe -execute`.

| Source / inputs | Exit | Observed result | Steps / concise update trace |
|---|---:|---|---|
| `final.txt` / `inputs.json` | 0 | `int64 14` | 36; `10→13→11→14→14` |
| `prefix.txt` / `inputs.json` | 0 | `[13,11,14,14]` | 49; same replacements, each followed by insert |
| `doubled-prefix.txt` / `doubled-inputs.json` | 0 | `[1,4,11]` | 56; `0→1→4→11`, nested doubling operands `0,1,4` |
| `doubled-final.txt` / `doubled-inputs.json` | 0 | `int64 11` | 46; `0→1→4→11` |
| `prepared-initial.txt` / `prepared-inputs.json` | 0 | `[4,6]` | 42; prepared count `3` returned once, then `3→4→6` |
| `empty-final.txt` / `empty-inputs.json` | 0 | `int64 7` | 4; initialization and return, no update |
| `producer-consumer.txt` / `doubled-inputs.json` | 0 | `int64 19` | 68; producer prefixes `[4,6,9]`, consumed once by sum |
| `overflow-prefix.txt` / `overflow-inputs.json` | 1 | diagnostic `execution_overflow` | first update fails in `running-addition.txt`; no result JSON |

The traced final command additionally showed exact checked-add operands `(10,3)`, `(13,-2)`, `(11,3)`, `(14,0)`, four update definition entries/returns, each successful return followed by `result_bind` and `accumulator_replace`, and cleanup after final return.

Final verification commands and observed outcomes:

```text
go test ./... -count=1
PASS (cmd/stated-expr, cmd/describe, engineering, language)

go vet ./...
PASS (no output)

git diff --check
PASS (no output)
```
