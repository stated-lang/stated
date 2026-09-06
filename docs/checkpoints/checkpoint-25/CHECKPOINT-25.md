# Checkpoint 25: explicit read-only sequence transition inputs

Checkpoint 25 admits one bounded repetition application relationship:

`Iterate from STATE using TRANSITION in SEQUENCE.`

`TRANSITION` must be vocabulary metadata with the exact semantic frame
`int64 state + sequence<int64> source -> int64 result`. The `in` relationship
supplies the source role through the shared sequence-reference grammar. It can
name a context input, ordinary-definition formal, prepared result, or other
eligible completed result. A computed sequence expression must first be
explicitly prepared.

The transition is an ordinary source definition. `indexed advancement` maps
its state role to the `position` formal and its source role to the `source`
formal; the body is “Return the value at position the requested position in the
input sequence.” Neither definition identity, formal spelling, participant
order, nor Go code selects that behavior.

The sequence binding is resolved once outside the repeat body and remains
constant. Each reached transition reads the private accumulator as its current
state. Existing ordinary instantiation, indexed read, result binding, and
`replace_accumulator` nodes ensure that a returned integer becomes visible to
the next guard and invocation only after successful completion. The repeat
evaluator did not change, so pre-update and historical post-update schedules
remain intact.

Foundational operations remain ordinary source compilation/instantiation,
reference resolution, immutable formal binding, zero-based checked indexed
read, result binding, private accumulator creation and atomic replacement,
prefix insertion/copy-on-return, strict comparison, targeted repetition exit,
whole-tree preflight, phase-specific charging, and cleanup.

## Accepted descriptions

The three objective descriptions are accepted as written in `final.txt`,
`prefix.txt`, and `prepared-input.txt`.

One derived test wording required a concrete correction. The original replaced
only the producer phrase and said “First compute the distinct values … Then
iterate … in that copy.” That could mean either a nonexistent copy or the
distinct result. It was revised to “… in those values.” The general rule is
that an explicit prepared operand must use a result-reference form declared by
its producing concept (`that copy` for copy, `those values` for distinct); a
consumer does not infer a result by type or proximity.

## Bounded scope

This adds integer state plus one read-only integer sequence only. It does not
add arbitrary arity, argument records, named variables, closures,
pair-with-sequence transitions, ambient input capture, writes, arithmetic,
recursion, traversal-based link following, cycle detection, caching,
optimization, or a backend. Existing unary integer and pair transitions remain
unchanged.
