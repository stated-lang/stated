# Checkpoint 42: immutable sequence construction

Checkpoint 42 admits one general sequence-expression construction. It is not a
seed feature: tabulation, collection, aggregation, conditional alternatives,
preparations, and ordinary definitions all receive the same expression.

## Accepted grammar

The public parser accepts these structured forms:

```text
an empty sequence
the sequence consisting of <scalar-expression>
the sequence consisting of <scalar-expression> followed by <scalar-expression> [followed by <scalar-expression> ...]
```

Every element position uses the existing bounded scalar-expression parser and
must resolve to `int64`. `followed by` is a grammatical separator and fixes
left-to-right evaluation; the parser does not split source strings or recognize
whole-description patterns. The empty form is a present empty sequence.

An explicit preparation is written as `First compute <construction>.` and has
the single bounded reference form `that constructed sequence`. This declaration
is distinct from vocabulary-owned result forms such as `those values`; arbitrary
names are not admitted.

Construction is collected as a candidate beside eligible context, scoped,
prepared-result, concept, and result-family candidates. More than one candidate
is a reference diagnostic before type checking. Direct indexed reads and
parameterized integer applications still reject computed sequence sources and
require explicit preparation.

## Wording correction

The original seed shorthand was “zero followed by one.” In isolation that can
mean either an entire sequence expression or an infix relationship inside some
other expression. The recorded Fibonacci source instead says “the sequence
consisting of the difference of one and one using checked subtraction followed
by one.” The competing readings are therefore (1) the structured sequence
construction and (2) an unsupported scalar infix phrase. The general rule is:
`the sequence consisting of` opens the construction candidate, while each
`followed by` separates complete scalar expressions; that candidate still has
no priority over matching declarations.

## Lowering and boundaries

No sequence-literal evaluator or new executable node exists. Resolution builds:

1. an existing `value_scope` with `copy_on_return`;
2. one existing private sequence store owned by that scope;
3. for every authored element, its existing scalar producer, an `int64`
   `bind_result`, and one existing `insert`;
4. the existing copied sequence return.

The bound scalar result is the exact append operand. Each scalar producer and
all of its nested ordinary definitions complete before its binding and append;
the next producer is later in the ordered scope. A producer failure or budget
interruption skips the append and every later element. The private store is
released and no sequence result is published.

A tabulation seed construction is bound outside the tabulation scope, so it
completes before the table store is created, seed traversal begins, or recurrence
runs. Conditional branch compilation leaves construction inside its alternative:
runtime selection skips the other construction, while whole-tree preflight still
validates both alternatives. An explicit preparation wraps the later computation
once, and all references use the same completed result identity and activation.

## Ownership and cost

Construction uses one growable private destination and the existing append
operation: `O(n)` time and `O(n)` destination space for `n` elements. There is
no per-element sequence copy. The ownership boundary performs the existing
`O(n)` return copy, after which private storage is released. Consumers that copy
or tabulate retain their own established costs. Trace-off execution creates no
snapshots or other sequence-sized instrumentation.

Mutating a returned API slice cannot change a context input, a separately
returned construction, or a later execution. Independent ordinary-definition
instances receive prefixed construction scopes, stores, binders, and actual/formal
bindings.

## Restrictions retained

There are no indexed writes, arbitrary mutation, nested sequence constructions,
new types, expanded numeric literals, new arithmetic, caching, optimization,
backend, implicit initialization, algorithm-name dispatch, or automatic seed
rewrite. Existing caller-supplied seed descriptions remain valid. Standalone
scalar-return restrictions continue to be enforced recursively.

See [EXECUTION.md](EXECUTION.md) for public commands, observed results, trace
evidence, failures, and compatibility verification.
