# Checkpoint 11 execution record

Observed through `go run ./cmd/describe` on 2026-09-06 using
`engineering/testdata/profile.json` and the checkpoint-11 vocabulary:

| specimen | inputs | observed result | producer entry order |
| --- | --- | --- | --- |
| `prepared-count.txt` | `inputs.json` | sequence `[4,5]` | `integer-count` |
| `prepared-aggregation.txt` | `inputs.json` | int64 `2` | `integer-count` |
| `multiple.txt` | `multiple.inputs.json` | sequence `[7,8]` | `integer-count`, `integer-sum` |
| `prepared-sum.txt` | `overflow.inputs.json` | `execution_overflow`, exit 1, empty stdout | `integer-sum` before any final collection activity |

The successful commands used `-execute -trace`. Trace inspection confirmed one
definition entry for each listed preparation. Automated tests additionally
assert producer completion precedes collection creation/traversal, returned
binding and activation reuse, and absence of final activity after eager failure.
