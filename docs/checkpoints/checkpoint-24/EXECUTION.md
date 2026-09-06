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

The basic traces contain four guards and three replacements. The equality and
empty indexed traces contain one false guard and no transition, replacement,
read, or append. The prepared empty case completes its count before entering
the iteration.

Final verification is recorded by:

```text
go test ./... -count=1
go vet ./...
git diff --check
```
