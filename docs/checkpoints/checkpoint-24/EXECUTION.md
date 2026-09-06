# Checkpoint 24 execution record

The public CLI examples use the checkpoint 23 context and vocabulary (which
already contain doubling, advancing, checked addition, count, and indexed-read
definitions) with `engineering/testdata/profile.json`.

| Source | Inputs | Result |
| --- | --- | --- |
| `final.txt` | `basic-inputs.json` | `8` |
| `prefix.txt` | `basic-inputs.json` | `[2,4,8]` |
| `prefix.txt` | `equality-inputs.json` | `[]` |
| `indexed.txt` | `indexed-inputs.json` | `[10,20,30]` |
| `prepared-indexed.txt` | `empty-inputs.json` | `[]` after one eager count |
| `skipped-overflow.txt` | `skipped-overflow.inputs.json` | `[]`, exit 0, 14 steps |
| `reached-overflow.txt` | `reached-overflow.inputs.json` | `execution_overflow`, exit 1 |
| `guard-failure.txt` | `guard-failure.inputs.json` | `execution_bounds`, exit 1 |
| `budget-exhaustion.txt` (`-steps 80`) | `budget-exhaustion.inputs.json` | `execution_budget`, exit 1 at 80 steps |

The basic traces contain four guards and three replacements. The equality and
empty indexed traces contain one false guard and no transition, replacement,
read, or append. The prepared empty case completes its count before entering
the iteration.

The skipped-overflow command has an initially false guard, so its overflowing
doubling transition is never entered. Reached overflow fails in the transition
before replacement or append. Guard failure is an indexed read at position
`-1` and suppresses the right guard producer and transition. Budget exhaustion
uses doubling's valid identity-at-zero behavior and stops at its configured
phase boundary. All three failures exited nonzero and wrote zero bytes to
stdout; their JSON diagnostics went to stderr.

The strengthened guard-order test records both operand definitions completing
and binding left-to-right before comparison. Each comparison operand carries
the matching returned source identity and activation. The terminal false guard
independently executes, completes, and binds both operands.

Final verification is recorded by:

```text
go test ./... -count=1
go vet ./...
git diff --check
```
