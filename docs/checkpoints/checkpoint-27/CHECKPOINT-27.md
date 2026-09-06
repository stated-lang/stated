# Checkpoint 27: computed conditional guards

Complete-computation conditionals now accept the same bounded structured scalar
expressions used by ordinary returns and repetition observations. Both operands
must resolve to `int64`; references, pair projections, checked addition, unary
scalar concepts, and indexed reads are supported. Computed sequence sources
still require explicit preparation, and unrelated reference-only positions are
unchanged.

Conditional and repetition guards share one lowering relationship:

`left expression -> left result binding -> right expression -> right result binding -> comparison`.

Both expressions are resolved and type-checked before execution. At runtime a
left failure suppresses right entry, a right failure suppresses comparison, and
the comparison selects exactly one already-resolved alternative. Each
comparison has a fresh semantic identity and runtime activation. Expressions
remain inside the conditional scope and repeated source expressions are
instantiated independently; there is no hoisting or caching.

The `indexed maximum` transition uses the existing pair-state-plus-sequence
frame and an ordinary conditional definition. Its condition reads the current
position. The replacing alternative independently reads that position again;
the preserving alternative retains the old maximum. All projections in either
alternative observe the same immutable invocation pair. Existing pair
construction completes before ordinary definition return and result binding;
the existing accumulator replacement is the atomic publication boundary, and
prefix observation follows replacement.

The approved wording was accepted verbatim, so no wording correction was made.
The competing structural possibilities were tested: the first `in` closes the
indexed-read source, `is greater than` closes the left conditional operand, and
the comma begins the selected alternative. The general rule is to follow the
declared scalar grammar and delimiters, never proximity or post-hoc type
filtering.

Source-defined behavior is separate from foundational behavior. Replacing only
the transition body with checkpoint-26 indexed summation removes transition
comparisons and changes the result accordingly without interpreter changes.
The foundational addition is only shared scalar-comparison lowering plus
conditional parsing of `rawScalar` operands. No maximum primitive or evaluator
case was added.

Boundaries remain: no new types, arithmetic operators, arbitrary predicates,
assignments, pair preparations, `sequence<pair>`, recursion, caching,
optimization, nested conditional statement language, or backend work.
