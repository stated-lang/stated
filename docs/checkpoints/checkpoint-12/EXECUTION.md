# Checkpoint 12 CLI execution record

Observed with `go run ./cmd/describe`, `-execute -trace`, the checkpoint-12
vocabulary, and `engineering/testdata/profile.json` on 2026-09-06:

| source | runtime inputs | result | definition-entry order |
| --- | --- | --- | --- |
| `prepared-membership.txt` | `inputs.json` | boolean `true` | `integer-count` |
| `prepared-parameter.txt` | `inputs.json` | sequence `[4,5]` | `integer-count`, `integer-selection` |
| `dependent.txt` | `inputs.json` | sequence `[]` | `integer-count`, `integer-selection`, `integer-sum` |
| `ordered-failure.txt` | `failure.inputs.json` | `execution_overflow`; exit 1; zero stdout bytes | `integer-count`, then failing `integer-sum`; no final collection |

Automated trace assertions cover the false membership case, singleton reference,
empty final input, separately instantiated definition inputs, successful rerun
after overflow, comparison sequences, producer return values, formal bindings,
and activation provenance.
