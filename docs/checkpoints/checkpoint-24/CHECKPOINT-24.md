# Checkpoint 24: pre-update guarded repetition

Checkpoint 24 adds one repetition control policy:

`Before each update, continue only when LEFT is greater than RIGHT.`

`LEFT` and `RIGHT` use the existing bounded scalar-expression grammar and must
both return `int64`. Evaluation completes the left operand and then the right,
once per reached guard. A false guard performs a successful targeted exit from
the current iteration; guard errors remain errors.

The compiled repeat body remains ordered and uses the existing evaluator. For
the new policy its children are guard/exit, ordinary transition and atomic
replacement, then optional prefix observation/append. A terminal false guard
is not removed or cached, so `n` successful transitions perform `n+1` guards.
Final publication follows the successful exit and therefore still runs once
after a zero-transition execution.

The historical `After each update, stop if ...` policy is unchanged, including
its restricted right operand, at-least-one-update behavior, event order, and
step costs. Supplying both policies is rejected. No statement body, indexed
mutation, arithmetic operation, predicate family, or observation timing was
added.

Indexed guards and prefix observations retain checked arithmetic, bounds
checks, source identity/activation provenance, eager preparations, and
independent evaluation. Whole-tree preflight continues to inspect transition
and observation work that a false initial guard would skip. Identity
transitions under true guards remain bounded by the execution budget.

The approved final, prefix, indexed-output, and prepared-indexed descriptions
are stored beside this document without wording changes.
