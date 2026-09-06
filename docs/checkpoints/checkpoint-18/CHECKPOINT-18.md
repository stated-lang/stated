# Checkpoint 18: source-defined accumulation and prefix results

Status: COMPLETE for the bounded sequential accumulation construction.

## Accepted descriptions

The public compiler and `describe` CLI accept:

> Accumulate the input values in encounter order, starting from the initial value, using running addition. Return the final accumulated value.

> Accumulate the input values in encounter order, starting from the initial value, using running addition. Collect each updated accumulated value into a fresh sequence.

> Accumulate the input values in encounter order, starting from the initial value, using doubled accumulation. Collect each updated accumulated value into a fresh sequence.

No approved wording required correction. The final-result sentence is parsed only as the second sentence of this accumulation construction; it does not broaden public scalar-return syntax.

## Semantic and executable model

An `integer_concept/produce` term may now use one bounded binary frame: `accumulated:int64`, `current:int64` → `result:int64`. These names are semantic roles. A realization explicitly maps each role to one read-only `int64` formal; binding never depends on type, declaration order, formal spelling, definition identity, file path, or complete source text.

The resolver lowers either result policy to the same sequential state transition:

1. `create_accumulator` reads the resolved initial scalar once and creates private `int64` storage in the accumulation value scope.
2. `traverse` binds every occurrence in increasing position.
3. An ordinary freshened `definition_instance` receives the live previous accumulator and current occurrence through explicit role bindings.
4. Existing `bind_result` publishes the successful returned integer to a fresh local binder; `replace_accumulator` then validates that scalar and replaces the owned accumulator value.
5. Prefix mode follows replacement with the existing `insert` into a fresh owned sequence.
6. Final mode uses `return_integer`; prefix mode uses the existing copy-on-return `return_value`.

`replace_accumulator` is the new foundational node. It performs no arithmetic, traversal, invocation, retention, or control flow. Dynamic initialization was added to the existing foundational `create_accumulator`; its source must be a resolved `int64` reference. Integer reference reads and returns, checked addition, value/result scopes, traversal, fresh sequence creation/insertion/return, ordinary definition invocation, and result binding are reused.

Running addition is authored only as:

> Return the sum of the accumulated value and the input value using checked addition.

Doubled accumulation is authored only as:

> Return the sum of the doubled value of the accumulated value and the input value using checked addition.

The latter invokes the existing ordinary doubling definition before its outer checked addition. Consequently overflow order follows the source tree and is not fused or reassociated.

## Operational evidence

For `[3,-2,3,0]` from `10`, trace operands are `(10,3)`, `(13,-2)`, `(11,3)`, `(14,0)` and replacements are `10→13→11→14→14`. Final output is `14`; prefix output is `[13,11,14,14]`. Each definition return precedes its result binding and replacement, and each prefix replacement precedes exactly one insert. Duplicates, negatives, and zero all participate.

For doubled accumulation, `[1,2,3]` from `0` replaces `0→1→4→11`. The nested doubling operands are `0,1,4`, proving that the prior accumulated role—not the current occurrence—is doubled. Explicitly swapping the realization bindings produces `[2,6,12]`, demonstrating that roles control behavior.

Replacing only `running-addition.txt` with `Return the input value.` leaves the term, signature, bindings, and applications unchanged while producing prefix `[3,-2,3,0]`, final `0`, and empty final `10`. Its trace contains no checked-addition event.

Empty input returns the initialized scalar in final mode and a fresh empty sequence in prefix mode, with no update activation. Preflight still walks the unreachable update graph before step one. A deferred update therefore rejects an empty execution with zero evaluator steps.

Overflow at `MaxInt64 + 1` returns no document result, publishes no replacement or prefix append, and never visits the compensating `-1`. Overflow after one successful update preserves internal trace history but publishes no partial document result. For doubled accumulation from `4611686018427387904` with `-1`, nested doubling fails before the addition, even though a fused mathematical expression would fit.

Budget exhaustion inside an update similarly prevents replacement, append, later traversal, and document publication. Each execution has fresh local state; a subsequent valid run succeeds independently. Prefix return copies before owned store cleanup, so mutating the caller-visible result changes neither inputs nor later executions.

Prepared count results may initialize accumulation: reference `[9,9,2]` is counted once and input `[1,2]` yields prefixes `[4,6]`. A source-defined sequence producer containing prefix accumulation completes once and its returned sequence is consumed by historical summation without re-executing updates. Two instantiations against different sequence actuals have disjoint definition, accumulator, store, traversal, and result-binder identities and remain independent across repeated execution. An unselected conditional accumulation activates no update, including when selecting it would overflow.

## Diagnostics and limits

Local tests cover a sequence in the initial integer position; incompatible update result/signature; missing, duplicate, and unknown realization roles; an escaped update-formal phrase; malformed result policy; trailing material; and existing ordinary dependency-cycle checks. Initial reference selection remains ambiguity-before-type. A public collection transformation that supplies a declared sequence to a unary integer concept reports `type` at that operand. The old test assertion requiring ambiguity to have no diagnostic candidates was removed; ambiguity is now tested using an incompatible boolean candidate, independently of candidate type.

Historical count and sum retain their specialized zero-initialized `checked_add_store` graphs. They were not rewritten. This checkpoint adds no arbitrary mutation syntax, general arity, multiplication, recursion, indexed access, retention, stopping, parallelism, reassociation, optimization, caching, or backend. It provides one sequential integer state transition with a source-defined binary update and two publication policies; it does not claim general mutable state or general-purpose completeness.

See [EXECUTION.md](EXECUTION.md) for CLI and verification records.
