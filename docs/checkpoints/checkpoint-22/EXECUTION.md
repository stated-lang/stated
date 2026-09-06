# Checkpoint 22 execution

`repeat` is charged once on entry and once at the start of every iteration.
Every executable child retains its established charge. Thus even an identity
transition makes positive budget progress. Historical traversal charging is
unchanged. Budget exhaustion is an error and publishes no final or prefix
result; internal prefix storage remains private and is released.

The execution order per iteration is transition completion, result binding,
atomic state replacement, optional integer observation and append, stopping
observation/comparison, then targeted exit or the next iteration. The initial
state is never tested. The stopping state is included in a prefix. After exit,
the existing final-state return, final observation, or prefix copy runs once.

Observed with the public `cmd/describe` CLI and the fixtures in this directory:

| application | inputs | result | steps |
| --- | --- | --- | ---: |
| doubling final | initial `1`, limit `5` | `8` | 35 |
| doubling prefix | initial `1`, limit `5` | `[2,4,8]` | 42 |
| Fibonacci prefix | initial `(0,1)`, limit `13` | `[1,1,2,3,5,8,13,21]` | 190 |
| Fibonacci final | initial `(0,1)`, limit `13` | `(21,34)` | 149 |
| initially above | initial `(10,20)`, limit `5` | `[20]` | runtime-recorded by CLI test |
| doubling overflow | initial `4611686018427387904` | `execution_overflow` | first transition |
| zero doubling | initial `0`, limit `5`, budget `40` | `execution_budget` | 40 |

The stop clause is a runtime condition, not evidence of termination. Zero
doubling and source-replaced identity transitions therefore exhaust the caller's
finite budget; neither a hidden iteration count nor a generated sequence exists.

Focused engineering tests also execute an iteration-bearing ordinary definition
twice from an outer two-occurrence traversal. The two successful inner exits are
followed by two caller appends, producing `[8,6]`; separately instantiated graphs
have disjoint state, result-binder, executable, and exit-target identities and
can be run in the order first/second/first with results `8`, `6`, `8`.

Replacing only the Fibonacci definition body with the pair `(second, first)`
changes initial `(2,3)` from `(3,5)` to `(3,2)` while preserving its signature,
concept, and caller. Prefix-return slices, private state stores, runtime inputs,
and repeated executions are mutation-isolated. Tests cover transition overflow,
prefix/stopping/final-observation failures, budget cuts inside a transition and
after replacement/append, full-tree preflight, invalid control targets, malformed
realization roles, incompatible frames, and ordinary dependency cycles.
