# Checkpoint 22: state-driven repetition

Checkpoint 22 admits a bounded state-to-state repetition form that does not
consume an input sequence. A unary ordinary definition computes each complete
next state, result binding makes that value available to atomic accumulator
replacement, optional observation appends an integer prefix value, and a
mandatory post-update comparison may perform a targeted successful exit.

Accepted applications are:

* `Iterate from the initial value using doubling. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value.`
* `Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Collect the first component of the accumulated value after each update into a fresh sequence.`
* `Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Return the final accumulated value.`

The ordinary definitions are independent of those phrases. Their realization
metadata explicitly binds the iteration `state` role to each definition's
read-only formal. `doubling` is deliberately distinct from the historical
binary `doubled accumulation`; no arity-based lexical collision is required.
No approved wording was changed.

The new `repeat` node is general control machinery. Its executable children are
the bound transition/replacement, optional observation/append, and stopping
branch, in that order. `exit_iteration` uses the existing targeted-flow channel
and is caught only by its enclosing repeat activation. A definition instance is
a control boundary, so caller, sibling, and nonexistent iteration targets are
invalid during preflight.

See [EXECUTION.md](EXECUTION.md) for charging and observed runs.

## Restrictions

State is limited to `int64` and `pair<int64,int64>`; collected observations are
limited to integers. The stop relation is mandatory strict greater-than and is
checked only after a successful transition. There are no arbitrary loop bodies,
pre-update tests, `continue`, user-authored targets, recursion, indexing, cycle
detection, optimization, or static termination proof.
