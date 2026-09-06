# Checkpoint 21: scalar observations of accumulated state

Status: COMPLETE for bounded scalar observations at final, per-update prefix, and stop-comparison boundaries.

## Accepted descriptions

The public compiler and `describe` CLI accept these descriptions without wording changes:

> Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the first component of the accumulated value.

> Accumulate the input values in encounter order, starting from the initial pair, using Fibonacci advancement. Collect the first component of the accumulated value after each update into a fresh sequence.

> Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the second component of the accumulated value is greater than the limit. Collect the first component of the accumulated value after each update into a fresh sequence.

No ambiguity required a wording correction.

## Shared typed representation and scope

All three positions parse to the existing bounded `rawScalar` expression tree. One structural `state` leaf denotes the enclosing accumulation's private accumulator; lowering supplies its actual `int64` or `pair<int64,int64>` reference to the existing scalar-expression resolver. Projection, checked addition, literal `one`, visible references, and unary integer concepts therefore use the same typed nodes and ordinary definition instantiation as other scalar expressions. Every complete observation is checked to return `int64`.

The state leaf is admitted only while parsing the three accumulation observation positions. Ordinary definition bodies do not receive that scope: state must arrive through a declared formal, and spelling is resolved normally there. A visible context or prepared declaration with the same phrase creates a parse-time ambiguity before type checking. No later pass rediscovers state from text.

## Placement and ordering

The accumulation graph retains one ordinary update activation and one atomic accumulator replacement per occurrence. A prefix observation is lowered as a producer whose fresh result binder feeds the existing append node. A stop observation is independently lowered as a producer whose fresh binder feeds the left operand of the existing strict `greater_than` node. Thus each reached occurrence is ordered as update, complete returned state, replacement, prefix observation and append, stop observation and comparison, then exit or advance.

A final observation is a child after traversal, so exhaustion and a successful targeted traversal exit both reach it exactly once. Empty input reaches a final observation once but reaches no prefix or stop observation. Tree preflight still inspects all observation children before the first evaluator step, including unreachable conditional branches, empty prefixes, and finals after updates that would fail.

Repeated source expressions produce separate trees, binders, definition instances, and runtime activations. There is no caching or common-subexpression sharing. Historical whole-state final output and integer prefix output retain their old direct return/append nodes and costs. Pair prefix output remains unsupported.

## Evidence

Sum/count over `[4,7,4,8,7]` from `(0,0)` replaces state with `(4,1)`, `(11,2)`, `(15,3)`, `(23,4)`, `(30,5)`. Final first and second observations return `30` and `5`, with five update activations and one additional final projection. Fibonacci over five occurrences from `(0,1)` observes `[1,1,2,3,5]`, once after each replacement.

With limit `2`, sum/count stops after states `(4,1)`, `(11,2)`, `(15,3)` and publishes `[4,11,15]`. Equality at count two does not stop, the triggering prefix is included, and the fourth occurrence is never visited. The final-observation variant reaches the same exit and returns `15`.

The doubled first-component prefix over `[1,2]` observes operands `1` and `3` and returns `[2,6]`. Using it independently for prefix and stop produces two ordinary doubling activations per reached occurrence in prefix-before-stop order. Replacing only `double.txt` with `Return the input value.` changes the output to `[1,3]`, preserves sum/count transitions, and removes the two observation additions.

Overflow tests establish that a failed prefix observation follows a successful replacement but prevents append, stop comparison, later traversal, and public result. A stop-expression overflow follows its successful prefix append but likewise exposes no public partial result. Empty `(MaxInt64,0)` fails a doubled final observation while the equivalent prefix returns `[]`. Exact observation-boundary budget exhaustion has the same no-later-work behavior.

Local typing tests reject pair-valued prefix/stop expressions, projection from integer state, sequence-as-integer use, unknown concepts, out-of-scope or ambiguous state, and trailing policy text. Runtime preflight rejects deferred observation producers at zero steps. Composition tests consume an observing sequence definition once through preparation and summation, bind an observing integer definition through `bind_result`, isolate an unselected overflowing conditional alternative, and execute separately freshened instances against distinct actual inputs.

The checkpoint adds no data type, operator, algorithm, pair preparation, pair sequence, component mutation, indexing, recursion, cache, optimizer, or backend behavior.
