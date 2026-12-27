# Callable collection scalar expressions

Baseline `d377e21ae822899e0a1d5bd9462eb202acde26d5` (main). The legacy single-composition interpreter and standalone Go backend support scalar expressions in collections. The named callable backend instead required one recognized doubling pattern under a filter. That was an unnecessary composition boundary.

## Frozen experiment

`quadruple.st`, `shift.st` and `EXPECTATIONS.md` were recorded before changing compiler code. Both use only installed vocabulary and grammar. On the baseline CLI:

| Source | Result before change |
| --- | --- |
| `quadruple.st` | `backend_unsupported`: unsupported resolved collection action (line 5) |
| `shift.st` | `backend_unsupported`: transformation references a value outside checked doubling (line 5) |

Both now compile and run; see `quadruple.generated.go.txt` and `shift.generated.go.txt` for exact separate CLI output. The test additionally compiles a single document containing both functions.

## Implementation

Analyze the resolved collection envelope once, keeping the scalar producer and its occurrence identity rather than reducing the producer to a boolean `double` flag. The named backend lowers the producer using the *same* typed scalar emitter as scalar-returning named functions. Render it inside the traversal, within the retention guard when present, and append its result only after checked operations complete. The error return's zero value is supplied by the enclosing function (`nil` for sequence results, `0` for integers). This is a generalization of an existing backend, not a new source primitive. A constant producer need not consume its occurrence; the emitter explicitly permits the unused local.

The legacy callable API keeps its existing restricted recognition and exact checked-doubling output. The standalone interpreter and standalone Go backend are unchanged. This intentionally does not add division, subtraction, arbitrary scalar nodes, disjunction, new parameter types, or project interpretation.

Rejected alternatives: recognize `quadruple-samples`, special-case nested doubling, add a transform-specific table of named phrases, or silently reorder/combine checked operations. Each would make the callable backend depend more on examples or violate the authored evaluation order. Replacing both callable backends at once would unnecessarily change the separately tested legacy output contract.

## Brevity (mixed evidence)

Count UTF-8 source bytes including whitespace and final newline; both Stated inputs are exactly the frozen files. Go is `gofmt`-formatted `reference.go.txt` with function names normalized to the same names as the Stated programs. Count each function with its signature, excluding package/imports and shared `checkedAdd` in the marginal comparison; the whole-package comparison counts those once. No generated code is used as the handwritten comparator.

| Example | Stated | Handwritten Go function (helper already available) | Handwritten Go including the complete shared helper/package |
| --- | ---: | ---: | ---: |
| Quadruple | 268 | 309 | 538 |
| Shift selected | 371 | 296 | 525 |
| Both (one shared helper/package) | 639 | 605 | 835 |

Stated is 23.5% shorter for the complete two-function package, but 5.6% longer if the Go helper is already available. The shift alone is 25.3% longer on the latter basis. This is weak/mixed evidence for description brevity, not confirmation of a universal compression claim. The supported source is unchanged; the improvement is eliminating a backend composition gap. Do not introduce more syntax based on this result.

## Verification

`go test ./cmd/stated -run TestNamedCollectionScalar -count=1 -v` independently checks 15 frozen-case outcomes using the existing single-composition interpreter and compiles and runs generated named functions against the same expected values and handwritten Go. Cases cover stable order/duplicates, nil and empty results, safe signed extremes, overflow at either addition, skipped/retained errors, and freshness. The generated Go AST checks one range traversal, strict threshold guard surrounding arithmetic, ordered checked additions and append, and immediate nil-on-error returns. Those are separate strategy checks, not proof of arbitrary semantic equivalence. Additional tests cover repeat-byte emission, constant producer, a renamed function and changed ordinary definition body, missing reference, prior call results as scalar and sequence inputs, competing vocabulary terms rejected as ambiguous, and division rejection even within a retention branch. There is no named-project interpreter; the differential oracle deliberately uses the equivalent independent single-composition computation with the same inputs.

Reproduce:

```sh
go test ./cmd/stated -run TestNamedCollectionScalar -count=1 -v
go test ./...
go vet ./...
go run ./release/acceptance
make build
bin/stated -source docs/experiments/callable-collection-scalar/quadruple.st -emit-go /tmp/quadruple.go
diff -u docs/experiments/callable-collection-scalar/quadruple.generated.go.txt /tmp/quadruple.go
```

### Recorded gates (Go 1.24.13, linux/amd64)

| Command | Clean baseline | Modified branch |
| --- | --- | --- |
| `go test ./...` | PASS (engineering 307.883s) | PASS (engineering 266.469s) |
| `go vet ./...` | exit 0 | exit 0 |
| `go run ./release/acceptance` | PASS 10 examples/30 checks + 4 regressions/23 checks | PASS 10 examples/30 checks + 4 regressions/23 checks |
| Fresh named scalar collection tests | both frozen sources rejected by CLI | PASS 3 test groups, including 15 differential cases |

The final test-only additions were checked with a fresh `go test ./cmd/stated`,
`go vet ./...`, and then `go test ./...` (cached packages where applicable).
Baseline testing used a detached worktree at the pinned commit; post-change
full-suite and acceptance runs used the proposed implementation. The author of
both frozen descriptions and the handwritten oracle was the same experimenter;
this is not a fresh independent-authoring trial.

Reproducibility SHA-256 for the delivered frozen input files:

```
c36f4ab10f37bc4f12295ebb88bf198496beb92cb2c7057cff183a6dc213003d  quadruple.st
914256720886db014b885c4291adbaba244799da980c0c5142cf736353aadf81  shift.st
3bdfc492ac65d473684a9d2afe5e02fb997803b06ad6527c397a7de2c51e3a74  EXPECTATIONS.md
```
