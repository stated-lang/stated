# Checkpoint 15 execution evidence

All commands ran from the repository root. The common CLI prefix was:

```text
go run ./cmd/describe -source SOURCE -context docs/checkpoints/checkpoint-14/context.json -vocabulary docs/checkpoints/checkpoint-11/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs INPUTS -trace
```

Observed records:

| Source / input fixture | Exit | Result | Steps | Concise producer order |
|---|---:|---|---:|---|
| `mixed-integer.txt` / `true.inputs.json` | 0 | `int64 2` | 47 | `integer-count`, `integer-sum` (input) |
| `mixed-integer.txt` / `false.inputs.json` | 0 | `int64 1` | 43 | `integer-count`, `integer-sum` (reference) |
| `mixed-sequence.txt` / `sequence-true.inputs.json` | 0 | `[4,7]` | 69 | `integer-sequence-copy`, `stable-integer-collection`, three membership searches |
| `mixed-sequence.txt` / `sequence-false.inputs.json` | 0 | `[4,7,4]` | 30 | `integer-sequence-copy`; zero distinct/membership activations |
| `mixed-integer.txt` / `skipped-overflow.inputs.json` | 0 | `int64 0` | 31 | `integer-count`, safe input `integer-sum` |
| `mixed-integer.txt` / `overflow.inputs.json` | 1 | `execution_overflow`; no result JSON | — | `integer-count`, selected reference `integer-sum`; no fallback |

The overflow diagnostic was located in `../checkpoint-9/sum.txt` at line 1, column 42. Full trace JSON was inspected to establish source IDs/activations and selected executable identities; tests assert those properties directly rather than storing broad snapshots.

Final gates:

```text
go test ./... -count=1
go vet ./...
git diff --check
```

All three exited 0. Package results were `ok` for `cmd/stated-expr`, `cmd/describe`, `engineering`, and `language`; `go vet` and `git diff --check` produced no diagnostics.
