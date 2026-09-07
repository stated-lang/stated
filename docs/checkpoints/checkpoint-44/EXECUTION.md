# Checkpoint 44 execution evidence

The integration suite emits gofmt-formatted source, writes only that source to a
fresh temporary directory, invokes `go build` there, and runs the resulting
binary as a subprocess. The generated source uses only the Go standard library
and neither imports nor locates this repository.

## Required programs

| Resolved specimen | Runtime input | Standalone result | Exact successful budget |
| --- | --- | --- | ---: |
| checkpoint-42 self-contained nonadjacent optimum | `{"input":[4,7,4,8,7]}` | `{"result_type":"int64","result":15,"steps":261}` | 261 |
| same | `{"input":[]}` | result `0` | 66 |
| same | `{"input":[-4,-1,-7]}` | result `0` | 195 |
| source-seeded Fibonacci | `{"length":8}` | sequence `[0,1,1,2,3,5,8,13]` | 189 |
| ordered construction | `{"initial":3,"increment":4}` | sequence `[3,8,3]` | 35 |

For every row, the exact budget succeeds with the shown step count and the
immediately lower budget reports `execution_budget` with no stdout result. A
Fibonacci run at budget 60 terminates inside the guarded tabulation work with
`execution_budget`, establishing that generated Go loop instructions are not the
budget unit.

Exact decoding is exercised with `-9223372036854775808`; ordered construction
returns that value unchanged in both authored positions. An integer above
`MaxInt64`, a missing input, an unknown input, null elements, and malformed JSON
report `runtime_input` without a partial result.

## Ordering and failure evidence

A construction whose first element doubles `MaxInt64` and whose later element
would perform a negative indexed read reports `execution_overflow` in both the
interpreter and generated binary. The later bounds error is not reached. The
emitted direct calls also preserve position-before-computed-source, recurrence-
before-append, branch skipping, eager preparations, and final-read-after-exit
relationships represented by the resolved tree.

Checkpoint-43 provenance assertions now match each indexed read's actual
position reference and activation to the exact `result_bind` value. For computed
row sources, that occurrence-specific bind is proved earlier than row selection,
which is in turn earlier than the indexed read. The lower-bound values in that
checkpoint are documented as fixture choices, not authored wording changes.

Whole-tree validation mutates an unselected alternative to an unsupported kind
and observes `backend_unsupported`, a precise `.else` tree reference, zero source
bytes, and no runtime fallback. Source inspection rejects repository imports,
`Execute` calls, and runtime node-kind dispatch.

## Definitions, replacement, and ownership

Replacing only the ordinary nonadjacent recurrence body with the established
current-input-value recurrence changes the standalone result for
`[4,7,4,8,7]` from `15` to `7`. The same test renames the recurrence definition
identity, its vocabulary phrase, and all three formal identities while updating
metadata bindings; the backend needs no change.

Two independently resolved `integer-double` instances receive inputs 3 and 4
and publish `[6,8]`, exercising both result paths and fresh definition frames.
Construction destinations are private append slices. Sequence publication uses
the resolved copy-on-return operation, including one semantic charge per copied
element, so input slices are never writable stores and returned values do not
alias private storage.

## Verification

The repository gates are:

```sh
go test ./... -count=1
go vet ./...
git diff --check
```

`engineering/gobackend_test.go` contains the real isolated builds and subprocess
corpus. `cmd/describe/main_test.go` separately exercises the public `-emit-go`
interface, builds its artifact, and checks ordered construction and its 35-step
budget.
