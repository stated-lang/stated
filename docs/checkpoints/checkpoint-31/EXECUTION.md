# Checkpoint 31 execution record

All specimens compile publicly through `cmd/describe` with this directory's
vocabulary and execute with `-trace`.

| Source | Context / input focus | Result or diagnostic | Steps | Initialization evidence |
|---|---|---|---:|---|
| `full-lower-bound.txt` | search context; `[1,3,3,3,7,9]`, target `3` | `1` | 178 | count `6`; pair `(0,6)`; reads `3,1,0` |
| `empty-search.txt` | search context; empty, target `3` | `0` | 29 | count `0`; pair `(0,0)`; one accumulator and false guard; no read |
| `prepared-source-search.txt` | search context; `[1,1,3,5]`, target `3` | `2` | 147 | one copy; count `4`; reads `2,1` from copied result |
| `computed-accumulation.txt` | initialization context; `[2,3]`, initial `4` | `10` | 24 | one initializer addition gives `5`; one accumulator; two updates |
| `initialization-failure.txt` | initialization context; initial `MaxInt64` | `execution_overflow`; empty stdout | — | no accumulator, traversal, update, or result |

The full search distinguishes its one source-level initializer pair from three
transition pairs. Its intervals are `(0,6) -> (0,3) -> (0,1) -> (1,1)`. The
initializer pair result binding precedes accumulator creation, which precedes
the first guard. The accumulator event links back to that exact binding and its
underlying pair-construction source.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-31/full-lower-bound.txt \
  -context docs/checkpoints/checkpoint-31/context.json \
  -vocabulary docs/checkpoints/checkpoint-31/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-31/full.inputs.json -trace
```

Final gates are `go test ./... -count=1`, `go vet ./...`, and
`git diff --check`.
