# Checkpoint 11: explicit integer preparation and reuse

Status: COMPLETE for the bounded preparation-and-continuation relationship.

## Grammar and composition

The structured document grammar now admits one or more clauses of the form
`First compute INTEGER-CONCEPT SEQUENCE-EXPRESSION. Then ...`. Additional
preparations use `Then compute ...`; the final `Then` delegates to the existing
collection-production or scalar-aggregation parser. Tokens, periods, and links
are consumed by the grammar. Source text is never split into sentences.

This is not a general statement language. It introduces no assignments,
argument records, authored identifiers, verbal calls, arithmetic, or sequence
preparations. Integer preparations and their anaphoric forms are public only as
supported integer comparison operands.

Each preparation uses the existing integer-concept realization and ordinary
definition instantiation. Lowering folds the existing typed
`bind_result(producer, consumer)` relationship around the unchanged final
computation. Consequently, the final computation retains its parser, resolver,
node shape, and declared sequence or int64 result type.

## Visibility and identity

Integer-concept vocabulary metadata declares its bounded result forms:

| concept | result form |
| --- | --- |
| number of values | `that number` |
| sum of values | `that sum` |

A declaration becomes visible only after its preparation's terminating period,
remains visible through later preparations and the final computation in that
document or definition body, and ends with that body. The current public
grammar has no integer operand position inside a later preparation, but the
declaration scope is established there rather than by proximity. Definition
compilation uses a fresh parser/resolver, so a result cannot leak to a caller or
another definition. Instantiation freshens returned-result binders along with
all other local semantic identities.

Reference selection collects context declarations and every visible preparation
whose concept admits the phrase. Exactly one must be eligible. Zero is
unresolved; two or more are ambiguous and diagnostics identify the competing
declarations. Type and recency never break a tie. A context input using the same
form therefore conflicts rather than shadowing or being shadowed.

Only the outer integer preparation is exported. For example, preparing the
number of the distinct values exports the count. Its internal sequence result
is confined to the integer producer's nested result binding.

## Execution

`bind_result` evaluates its producer, stores the returned int64 in an immutable
activation cell, and evaluates the consumer in a child activation. Multiple
bindings nest in written order, so every producer executes exactly once, even
when unused, before final collection initialization or traversal. Every
anaphoric comparison reads the same cell and preserves the producer activation
in trace operands. No cache or global result table exists.

Errors and budget exhaustion propagate from the producer and prevent consumer
execution. Preflight still walks both executable children, including unused
preparations and later runtime-skipped conditions. This yields eager overflow
for a prepared sum even with empty input or an unreached later comparison.

Checkpoint 10 remains structurally different: an inline integer concept is
lowered inside each comparison condition. It is instantiated and executed only
when that comparison is reached, once for every reached occurrence. There is no
optimization flag, hoisting, deduplication, reordering, or elimination.

## Wording correction

The checkpoint-10 integer-concept definition said: “Evaluate the declared
source definition each time this comparison operand is reached.” In a vocabulary
that now supports both inline and prepared uses, “this comparison operand” was
concretely ambiguous: it could require repeated evaluation even beneath `First
compute`, or it could describe only the inline strategy.

The revision says that the enclosing source relationship selects evaluation at
comparison use or one eager preparation with returned-result reuse. The general
rule enabled is that vocabulary defines the concept and its realization, while
explicit source composition determines evaluation placement and reuse. No
mathematical concept receives special runtime behavior.

## Evidence

Tests use input `[1,3,4,5]` and reference `[9,9,2]` and verify:

- prepared count returns `[4,5]`, with one count activation returning 3 before
  collection creation; all four comparisons read its returned activation;
- the checkpoint-10 inline form also returns `[4,5]` but has four independent
  count activations;
- prepared count of distinct `[9,2]` returns 2 and produces `[3,4,5]`;
- prepared count followed by conditional count returns integer 2;
- two uses of `that number` do not reactivate count;
- count and sum preparations each execute once, in written order.

With reference `[MaxInt64,1]`, prepared sum over empty input and over `[1,4]`
with threshold 4 produces `execution_overflow` before collection creation or
input traversal. The inline guarded form succeeds with `[]` in both cases.

`prepared-filter.txt` is an ordinary source-defined body with two read-only
sequence formals. Internal instantiation tests verify actual binding, one eager
producer per invocation, fresh local identities, independent accumulator state,
and definition isolation. Replacing only `integer-count`'s body with the
unconditional sum body preserves identity/signature and one activation while
changing the prepared value from 3 to 20 and `[4,5]` to `[]`.

Local rejection tests cover unresolved, premature/missing, and ambiguous result
references; invalid preparation types/expressions; missing final computations;
and malformed sequencing/trailing material. An attempted reference to a nested
intermediate is unresolved because only outer preparation declarations enter
the integer-result scope.
