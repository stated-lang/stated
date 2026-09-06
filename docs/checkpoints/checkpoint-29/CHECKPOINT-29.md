# Checkpoint 29: checked subtraction and integer division

Checkpoint 29 adds two general int64 scalar expressions to the existing
recursive scalar grammar:

- `the difference of LEFT and RIGHT using checked subtraction`
- `the quotient of LEFT and RIGHT using checked division`

Both operands are ordinary scalar expressions. They execute once, in authored
left-to-right order. Only after both complete does a second arithmetic-node
charge admit validation and successful event publication. Subtraction checks
bounds without negating the right operand. Division rejects zero with
`execution_division_by_zero`, rejects `MinInt64 / -1` with
`execution_overflow`, and otherwise uses Go's signed integer division, which
rounds toward zero. No floating point, wrapping, saturation, constant folding,
or altered arithmetic domain is involved.

The nodes lower beside checked addition and therefore compose in ordinary
scalar returns, transformations, preparations, conditional operands,
accumulation/repetition observations, and pair components. Existing
reference-only positions were not broadened.

## Source-defined composition

`half.txt` is an ordinary unary int64 definition:

> Return the quotient of the input value and the sum of one and one using
> checked addition using checked division.

The authored addition remains in the runtime trace for every invocation. The
public `halving.txt` transformation maps `[-5,-4,-1,0,1,4,5]` to
`[-2,-2,0,0,0,2,2]`.

The signature-focused midpoint test uses an ordinary two-formal definition
whose body is:

> Return the sum of the lower bound and the halved value of the difference of
> the upper bound and the lower bound using checked subtraction using checked
> addition.

The trace order is subtraction, the authored `one + one`, division in the
ordinary halving instance, then final addition. Results are `(0,10) -> 5`,
`(0,9) -> 4`, `(7,8) -> 7`, `(5,5) -> 5`, `(-5,0) -> -3`, and
`(MaxInt64-4,MaxInt64) -> MaxInt64-2`. The last succeeds even though
`lower + upper` would overflow. `(MinInt64,MaxInt64)` fails at the authored
difference; this checkpoint does not claim an arbitrary-range midpoint.

Replacing only the halving body's source with identity makes midpoint `(0,10)`
return `10` with no division event. Restoring the body recovers `5`. Separate
ordinary instantiations own separate cloned graphs.

## Checkpoint-28 repairs

The unchanged reference-only conditional source is `conditionalInteger` in
`engineering/conditional_computations_test.go`. Its pre-checkpoint-27 baseline
is commit `c51cd7d` (checkpoint 26): input `[4,7,4]`, threshold `5`, cutoff `3`
returns `3` in exactly 15 steps. Budget 14 fails with `execution_budget` and no
result; budget 15 succeeds at 15 steps. This directly protects the historical
reference-only path.

Pair-construction trace operands now carry each completed component's reference,
source identity, and activation. Every selected prepared maximum operand is
therefore joined at runtime to its actual indexed-read identity and activation,
not merely to a static binder.

Preparation parsing now probes complete scalar and concept interpretations
independently before selection. The repair test makes `the count of the input`
both an int64 input declaration and `the count of` applied to the sequence
declaration `the input`; compilation reports both candidates. The general rule
is candidate cardinality before type filtering or parser priority. No approved
arithmetic wording needed correction.

## Boundaries

There is no binary search, midpoint primitive, interval evaluator,
multiplication, remainder, recursion, optimization, caching, reassociation,
new type, assignment, indexing change, or backend work. Historical checked
addition and repetition charging are unchanged. Whole-tree preflight validates
the two new node contracts before execution.
