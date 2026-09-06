# Checkpoint 37 execution evidence

Run the public FIFO specimen from the repository root:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-37/fifo.txt \
  -context docs/checkpoints/checkpoint-37/context.json \
  -vocabulary docs/checkpoints/checkpoint-37/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-37/graph.inputs.json -trace
```

Use `lifo.txt`, `prepared-target.txt`, or the other input fixtures for the
remaining public specimens. `reached-bounds.inputs.json` is expected to fail.

## Recorded results

| Policy / specimen | Result | Expanded / row-read vertices | Steps |
| --- | --- | --- | ---: |
| FIFO, target 3 | `[0,1,2,3]` | `0,1,2` | 212 |
| LIFO, target 3 | `[0,2,4,3]` | `0,2,4` | 186 |
| FIFO, target 0 | `[0]` | none | 30 |
| FIFO, target 9 | `[0,1,2,3,4]` | `0,1,2,3,4` | 266 |
| LIFO, target 9 | `[0,2,4,3,1]` | `0,2,4,3,1` | 266 |
| skipped invalid expansion, target 7 | `[0,7]` | `0` | 70 |
| prepared target 3 | `[0,1,2,3]` | `0,1,2` | 215 |
| reached invalid expansion, target 8 | no result; `execution_bounds` | successful row 0, then failed row 7 | failure |

The target-3 FIFO trace has four removals, four result appends, four target
comparisons, three neighbor-definition invocations, and row positions `0,1,2`.
The target-3 LIFO trace has the same event counts and row positions `0,2,4`.
In both, the final comparison is true and is immediately followed by an
`iteration_exit`; no neighbor definition is entered for vertex 3.

Each append and target comparison names the same occurrence, worklist source,
and source activation as its corresponding removal. Prepared-target traces have
one `sequence_length` before seed admission, and all comparisons name the same
prepared binder and activation.

Automated coverage additionally includes empty seeds, duplicate seeds, cycles,
no-admission duplicate occurrences, seed `[7]` with no rows, admission-before-
processing order, preflight of skipped children, removal/append/pre-expansion
budget boundaries, cleanup and subsequent execution, malformed and repeated
clauses, unresolved/ambiguous/incompatible targets, escaped removed references,
specific invalid-exit diagnostics at zero steps, no-stop checkpoint-36 trace and
cost stability, and independently freshened worklist definitions with caller
continuation, binding checks, control isolation, repeatability, and result
ownership.
