# Checkpoint 39: input-dependent append-only tabulation

Checkpoint 39 accepts:

> Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using nonadjacent continuation over the input sequence. Return the completed table.

The checkpoint-38 Fibonacci and position-addition descriptions remain accepted
unchanged, with their original results and step costs.

## Bounded recurrence frame and lowering

The new recurrence frame contains exactly four semantic roles: `source` is the
completed private table, `input` is the separate problem sequence, `parameter`
is the zero-based next append position, and `result` is the returned integer.
Both sequences bind read-only. Role names rather than declaration order,
formal order, phrase spelling, or definition identity select actuals.

The existing tabulation lowering is unchanged except for optionally resolving
and binding the explicit `over` source. Preparations complete first. Seeds are
copied once. Each repeat observes stored table length, evaluates the strict
requested-length guard, invokes one ordinary definition with both source
identities and the current length, binds its completed integer, and appends it
once. Neither sequence is copied per invocation. The private table remains a
bounded read-only view, while an input or prepared input remains immutable.
Copy-on-return is still the only final ownership boundary.

Recurrence-name resolution now first collects every admitted integer-concept
declaration matching the phrase. Cardinality is diagnosed before signature
compatibility. Consequently one compatible and one incompatible declaration
with the same form produce a reference ambiguity containing both candidates;
the incompatible declaration is not silently filtered out.

## Authored nonadjacent recurrence

The library fixture uses seeds `[0,0]`; its requested length is supplied by the
caller, not validated or inferred by tabulation. At position `k`, the ordinary
definition eagerly prepares table `[k-2] + input[k-2]` using existing checked
subtraction, indexed reads, and checked addition. The table operand is evaluated
before the input operand. It compares that immutable candidate with table
`[k-1]`, returning the candidate only when strictly greater.

Equality therefore selects the previous-result alternative. Because conditional
branches preserve authored evaluation, the false branch reads table `[k-1]`
again to return it; the implementation performs no automatic common-expression
sharing. Candidate preparation remains eager, so its overflow fails even when
the previous-result branch could return safely.

The application contract—two zero seeds and requested length equal to input
length plus two—belongs to the fixture. The tabulation engine does not create or
check those values. The derived-length specimen explicitly prepares
`length(input) + (one + one)`; the prepared-source specimen copies its external
sequence once and every recurrence receives that completed result's same
identity and activation.

## Ownership, costs, and failures

Without an external source, checkpoint-38 seed copying, guards, extension
appends, final copying, and recorded costs are unchanged. With one, seed copying
is `O(S)`, each extension adds the authored recurrence cost plus one amortized
`O(1)` append, and final return copying is `O(N)`. Preparing a copied external
sequence costs `O(I)` once. There is no full-table or full-input copy per call.

Bounds failure, checked candidate overflow, recurrence budget exhaustion, and
interruption after recurrence completion but before append publish no partial
table. Private earlier appends are released normally, no later recurrence runs,
and subsequent executions are independent. Whole-tree preflight traverses the
recurrence even when the initial guard prevents every extension.

Enclosing ordinary definitions get freshly qualified stores, binders, scopes,
repeat targets, and actual inputs. Returned sequence mutation cannot affect
inputs, templates, sibling instances, or later executions.

## Concrete wording correction

An early draft said, “extend it using nonadjacent continuation the input
sequence.” This allowed two readings: the sequence was an unmarked second
recurrence operand, or it was part of the recurrence's vocabulary phrase. The
revision inserts the explicit relationship, “nonadjacent continuation **over**
the input sequence.” The general grammatical rule is that every additional
semantic participant requires an explicit owning relationship; adjacency to a
concept phrase never supplies an argument implicitly.

## Deliberate limits

This adds no maximum primitive, dynamic-programming or nonadjacent evaluator,
indexed write, automatic length inference, arbitrary arity, new type,
arithmetic operation, common-expression sharing, reconstruction, memoization,
cache, optimization, or backend. It is one bounded external input for ordinary
append-only recurrence definitions, not unrestricted dynamic programming.
