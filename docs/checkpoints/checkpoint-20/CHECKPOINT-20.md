# Checkpoint 20: immutable integer-pair values and compound accumulation state

Status: COMPLETE for the bounded `pair<int64,int64>` product and final-result accumulation.

## Accepted descriptions

The public compiler and `describe` CLI accept:

> Accumulate the input values in encounter order, starting from the initial pair, using Fibonacci advancement. Return the final accumulated value.

> Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the final accumulated value.

The approved update bodies are used verbatim. No wording correction was needed.

## Foundational value model

`pair<int64,int64>` is one fixed ordered immutable product with `First` and `Second` int64 values. It is distinct from `sequence<int64>` by type, not length. This checkpoint adds three explicit graph operations:

- `construct_pair` evaluates its first integer expression completely and exactly once, then its second expression completely and exactly once, and publishes one pair only after both succeed.
- `first_component` reads the first component of one completed pair value.
- `second_component` reads the second component of one completed pair value.

The bounded definition-result expression grammar also admits an existing typed reference and the integer literal `one`. Existing unary integer definitions and `checked_add_value` remain the only computed integer operations. Projection of a bound producer result reads that value and does not rerun the producer.

Runtime/API pairs use Go value semantics. `RuntimePair(first, second)` supplies explicit typed inputs, and successful `Execution.Pair` results are independent values. CLI JSON uses `"result_type":"pair<int64,int64>"` and a two-element JSON result array. Input decoding requires exactly two non-null signed int64 components and never passes numbers through float64.

## Accumulation and ordinary source behavior

The existing accumulation relationship now derives its state type from the initial reference and the update concept's explicit semantic frame. Its private accumulator contains either the historical int64 or one complete pair. For pair state, each occurrence:

1. reads the previous complete pair;
2. invokes the ordinary update with that pair and the current int64 occurrence;
3. waits for a complete returned pair;
4. binds that result and atomically executes one `replace_accumulator`;
5. advances.

There are no component assignments or algorithm-specific state nodes. The Fibonacci and sum/count meanings arise solely from their ordinary source files. Replacing sum/count's body with `Return the accumulated value.` removes all additions while retaining one ordinary activation per occurrence. Replacing Fibonacci with the ordinary swap body produces alternating states through the unchanged caller.

Fibonacci from `(0,1)` over five occurrences replaces state with `(1,1)`, `(1,2)`, `(2,3)`, `(3,5)`, and `(5,8)`. Changing occurrence values leaves the result `(5,8)` because that body ignores its current formal. Sum/count over `[4,7,4,8,7]` replaces `(0,0)` with `(4,1)`, `(11,2)`, `(15,3)`, `(23,4)`, and `(30,5)`. Tests independently assert update additions, complete constructed pairs, prior states, and one replacement per occurrence. Empty input returns the initial pair with no update activation.

## Composition, failure, and isolation

Ordinary pair-to-int64 definitions return first and second projections. Existing `bind_result` composes one completed sum/count producer with either projection, yielding `30` and `5`; the producer performs exactly five replacements in either execution and is not recomputed by projection. An ordinary pair identity preserves type and remains independent across separate and repeated invocations.

Pair construction is atomic. If sum/count's second component overflows after the first addition succeeds, trace contains that first addition but no pair construction, replacement, or document result. If its first component overflows, the second expression does not execute. Fibonacci overflow behaves the same way. Budgets exhausted inside either component produce no replacement or later visit, and a subsequent execution is unaffected.

Two freshened pair-accumulation instances use different sequence and initial-pair actuals and have disjoint accumulator, result-binder, construction, projection, and checked-add identities. Both execute correctly and the first remains correct when repeated. Preflight visits either component expression even for empty input. Definition cycles retain their existing rejection.

Checkpoint 19's successful nested-exit test remains. Its invalid-target coverage now additionally rewrites an inner definition exit to an existing caller traversal and proves rejection before evaluator steps.

## Bounded restrictions

Pair prefix results, comparisons/stopping over pairs, pair preparations, sequence-of-pair values, nested products, arbitrary fields/records/unions, component mutation, generic product typing, recursion, indexing, new arithmetic, optimization, and backend realization remain unsupported. Diagnostics cover pair/scalar/sequence mismatches, invalid projection and components, malformed construction, incompatible results and realization roles, ambiguous references before type checking, unsupported pair policies, malformed source, trailing source, and strict runtime pair decoding.

See [EXECUTION.md](EXECUTION.md) for reusable fixtures and actual CLI records.
