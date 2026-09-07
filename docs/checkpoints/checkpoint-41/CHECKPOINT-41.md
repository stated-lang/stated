# Checkpoint 41: final scalar observations of completed tabulations

Checkpoint 41 accepts the three approved descriptions unchanged:

> Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using nonadjacent continuation over the input sequence. Return the value at position the difference of the length of the completed table and one using checked subtraction in the completed table.

> Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using Fibonacci continuation. Return the doubled value of the value at position the difference of the length of the completed table and one using checked subtraction in the completed table.

> Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using position addition. Return the length of the completed table.

The historical `Return the completed table.` clause remains accepted with its
`sequence<int64>` result, copy-on-return ownership boundary, and recorded
checkpoint-38/39 costs. Any other accepted final clause determines an `int64`
result and is lowered through the existing scalar-expression and integer-result
machinery.

## Scope, lowering, and order

`the completed table` is an explicit parser-scoped sequence declaration whose
scope is only the tabulation's final observation. During lowering it resolves
to the private append-only store created for that tabulation. It is not a
context input, is not inferred from spelling, and is unavailable in recurrence
selection, earlier clauses, callers, sibling definitions, or source-defined
callees unless passed through an explicit formal binding.

The lowering retains one schedule and one private table: enter the value scope,
create the store, copy seeds, execute the established length-guarded recurrence
loop, and then evaluate one final observation before publishing its integer and
releasing the store. The recurrence formal and final scoped reference are
distinct static declarations, but runtime trace provenance connects both to the
same store identity and activation. No table copy or rebuild is made for an
observation.

Indexed final entry uses the existing stored length, checked subtraction, and
indexed-read nodes. Doubling is an ordinary source-defined integer concept with
the established operand binder, definition activation, result binder, and
integer publication. Completed length uses the existing stored-length node.
Nested evaluation order is unchanged.

The final observation runs exactly once after the false guard exits the loop,
including when the loop performs zero extensions. Seed-copy, recurrence, or
budget failure suppresses it. Bounds or overflow in the observation publishes
no result; cleanup still releases the private store. Whole-tree preflight also
visits the observation before execution begins.

## Resolution and composition

Scoped table references participate in the existing lexical candidate set.
Cardinality is diagnosed before type validation, so a compatible or
incompatible context declaration with the same form remains visible as an
ambiguity competitor. Unsupported result types, unknown or escaped table
references, missing final expressions, and trailing material retain structured
diagnostics.

An internal integration test places the observed tabulation in an ordinary
integer-returning definition, binds its first result into the existing doubling
consumer, and then invokes a second instance with different arguments. The two
instances have distinct stores, binders, value scopes, and loop targets; trace
bindings preserve each instance's explicit actual arguments and activation.

Replacing only `integer-double`'s authored body with identity leaves every
Fibonacci append unchanged and changes the final result from 26 to 13. Restoring
the body restores 26. A metadata-only concept rename also produces 26 with one
ordinary concept activation.

## Wording and bounded restrictions

No wording correction was needed. The approved phrase has one intended parse:
`at position` owns the checked length-minus-one expression, while `in` owns the
completed-table sequence operand. A context declaration using the same table
form creates a concrete reference ambiguity and is diagnosed rather than
resolved by wording preference. The general rule remains that explicit lexical
declarations compete before type, and participant relationships must be stated
by their grammar.

This checkpoint adds no last-element, optimum, Fibonacci, or dynamic-programming
runtime operation; no new type, algorithm, arithmetic, mutation, indexed write,
public writable reference, arbitrary name, pair observation, reconstruction,
cache, optimization, or backend. Standalone scalar returns remain restricted to
their previously admitted computation and definition contexts. Checkpoint 40's
historical same-declaration alias-order behavior is documented and regression
tested without policy changes.

See `EXECUTION.md` for public CLI evidence and recorded costs.
