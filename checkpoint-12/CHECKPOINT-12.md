# Checkpoint 12: prepared integers across existing composition boundaries

Status: COMPLETE.

## Shared scalar-reference plan and implementation

Checkpoint 11 represented context integers and prepared integers in `rawRef`,
but only comparison lowering knew how to resolve the latter. Checkpoint 12 adds
one `scalarRef` grammar path and one resolver-side `scalar` method. The parser
collects all lexical candidates from context declarations and visible completed
preparations. Exactly one candidate is required before type checking; type never
breaks ambiguity. The resolver maps either candidate to an int64 `Reference`.

Checkpoint-10 `rawInteger` expressions remain separate. Only the existing
retention/inclusion comparison grammar layers integer-concept expressions on top
of scalar references, so computed expressions are still evaluated at their
point of use and are not admitted as membership candidates, search targets, or
sequence parameters.

| existing int64 participant | admitted scalar forms | shared resolution | runtime placement | intentional restriction |
| --- | --- | --- | --- | --- |
| membership outcome candidate | context or visible prepared result | `scalarRef` → `resolver.scalar` via ordinary participant resolution | binding exists before final search | no inline computed expression |
| equality target in membership search | context or visible prepared result | `scalarRef` → `resolver.scalar` | read for each reached comparison | no inline computed expression |
| parameterized sequence-concept parameter | context or visible prepared result | `scalarRef` → `resolver.scalar`, then ordinary formal binding | producer executes at its existing sequence-result placement | no inline computed expression |
| retention/inclusion comparison operand | context or visible prepared result, plus existing computed integer concept | shared scalar path; computed case retains `conditionComparison` lowering | prepared values are read; computed concepts execute when reached | computed syntax remains local to this position |

## Ordered dependencies and final result types

A preparation is appended to the visible declaration list only after its full
expression has parsed. Resolution likewise processes preparations in source
order and appends a resolved binder only after its producer, including nested
sequence production, resolves. Thus a later preparation can pass an earlier
int64 result through an already-supported parameterized sequence concept.
Forward/self references have no visible candidate and are rejected. There is no
dependency scheduler, inference, reordering, or cycle mechanism.

All final computations now follow the same path: resolve the existing boolean,
int64, or sequence body, then fold the same typed `bind_result` relationships
around it in reverse. Runtime nesting produces written-order eager execution.
No result-specific preparation scheduler exists, and each final computation
keeps its established parser, resolver, result type, search/traversal behavior,
and sequence-producer placement.

Nested sequence intermediates remain private inside the producer that consumes
them. Only each preparation's outer int64 result receives a preparation
declaration and result form.

## Wording correction

The inherited concept prose said “one eager preparation with returned-result
reuse.” With multiple explicit preparations, that could mean either that the
grammar permits only one preparation or that every preparation executes once.
It now says “one eager execution for each explicit preparation with
returned-result reuse.” The general rule is: every written preparation is a
distinct eager declaration and execution, while repeated references to that
declaration reuse its immutable returned binding.

The approved membership specimen also makes explicit the noun in “the input
sequence,” while the context historically declares the shorter form “the
input.” Sequence-reference parsing now admits that trailing noun only for a
declared sequence input; it does not use type to choose between competing
lexical declarations.

## Evidence

- Prepared membership with reference `[9,9,2]` binds 3 once. Input `[1,3,4]`
  compares 1 then 3 and returns true; `[1,4]` compares both and returns false.
  The requested candidate and equality target statically reference the same
  prepared binder.
- Prepared sequence parameter with input `[1,3,4,5]` binds count 3 to the
  existing `integer-selection` limit formal, completes selection `[4,5]`, then
  the final collection returns `[4,5]`. Trace operands retain count-producer
  provenance.
- Dependent preparation runs `integer-count`, `integer-selection`, and
  `integer-sum` exactly once in that order. Count 3 selects `[4,5]`, sum returns
  9, and the final collection returns `[]`. With singleton reference `[9]`, the
  ordinary bindings carry count 1 and sum 12; the independently expected final
  result remains `[]`. Empty final input still executes all three producers.
- An overflowing later sum runs only after count has successfully returned 3.
  Overflow exposes no result and final collection never begins. A later run
  using `[2,3]` succeeds independently.

`dependent-prepared-filter.txt` is an ordinary source-defined dependent body.
Two internal static instances bind different actual inputs. Tests compare every
node, scope, store, traversal, accumulator, sequence-result, and prepared-result
identity—not only outer instance IDs—and require disjoint sets. All prepared
references and formal bindings resolve to their corresponding instance-local
binders. Traces prove separate count/sum inputs and repeated execution proves no
runtime state sharing. A sibling definition attempting `that number` without a
local preparation is rejected.

Diagnostics cover prepared-as-sequence, context-sequence-as-int64, reference
before declaration, ambiguous repeated preparations, context/preparation form
collision, definition escape, and computed expressions in reference-only scalar
positions. Repeated uses of one concept receive distinct diagnostic IDs and
preserved declaration spans; ambiguity never selects the latest declaration.

Remaining restrictions are intentional: no arbitrary result names, assignment,
general expression composition, computed integer syntax in reference-only
positions, sequence preparation, new scalar type, dependency scheduling, or
universal statement grammar. A direct authored self-reference inside a
preparation's integer expression has no scalar slot in the bounded concept
shape; forward references in later scalar slots are unresolved because the
declaration is not yet visible.
