# Checkpoint 43 execution evidence

All specimens use `context.json`, the checkpoint-33 vocabulary, and the public
profile at `engineering/testdata/profile.json`.

| Specimen | Result | Producer evidence |
|---|---:|---|
| `constructed-indexed.txt` | `[20,10,20]` | positions `1,0,1`; three construction activations, each between its position binder and read |
| `distinct-length.txt` | `[2,2]` | two distinct invocations return `[9,2]`; each precedes one length observation of `2` |
| `copied-lower-bound.txt` | `[0,1,4]` | three independent copies and three searches; every search reads its corresponding returned copy |
| `prepared-lower-bound.txt` | `[0,1,4]` | one prepared copy and three searches of the same binding |
| `row-indexed.txt` | `[20,10]` | two row selections and two reads; each read names `input:rows/row/1` and the row activation |
| `skipped-failure.txt` | `[]` | rejected occurrence performs no doubling or construction |
| `competing-failure.txt` | `execution_overflow` | valid negative position completes, source doubling fails, and no outer read occurs |

Tests also cover position overflow suppressing source production, source failure
preceding negative-position bounds failure, successful source production before
bounds failure, a failing parameter suppressing copy and definition invocation,
empty traversal, an unselected conditional alternative, whole-tree preflight,
and interruption after scalar completion, during production, and after sequence
completion. Every failed/interrupted execution publishes no collection; a later
execution succeeds independently.

Verification commands:

```text
go test ./... -count=1
go vet ./...
git diff --check
```
