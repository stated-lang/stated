# Checkpoint 5: collection results and composition

This contract extends checkpoint-4/EXECUTION.md. Historical contracts describe
those checkpoints and remain unchanged. Execution still follows compiler-produced
nodes, never outcome properties, definition identities, or complete source strings.
Only boolean and `sequence<int64>` results are supported. Integer scalar inputs
remain available to existing definitions. No universal type system is introduced.

## Authoring and declared commitments

The accepted sources are conditional.txt and unconditional.txt, unchanged from the
approved wording. context.json declares `the input` as a read-only integer
sequence; `values` is a vocabulary term. The result type follows the production
frame. Both descriptions construct independent result storage.

The grammar connects a production term to an input, value projection, optional
order, and fresh storage destination. A following retention clause supplies that
traversal's activity. `every` selects all occurrences; `each VALUE only when it`
introduces a condition on the current occurrence. The absence term connects that
value to a destination reference, and `using LOOKUP` selects its membership body.
`it` binds to that same current value. These relationships share the construction,
traversal, reference, and condition machinery; they do not name algorithms.

The new vocabulary categories are production, retention, absence, and a
retention-clause destination reference. Their sealed participant frames live in
metadata.go; their admitted spellings and explanatory contracts live in
vocabulary.json. New categories are optional for historical vocabularies, and
unsupported terms still fail locally. This manifest is an additive snapshot of
the existing vocabulary, not a migration of its other concepts to source bodies.
The existing profile and linear-membership source are reused unchanged.

`the collected sequence` in a retention clause refers to the destination currently
being constructed. In the historical later-search clause it still refers to a
completed build. Separate grammatical reference categories make this distinction
explicit; no guessing by proximity or English familiarity is involved. The fresh
destination and input are distinct, so these descriptions never traverse the
collection they mutate.

| Commitment | Declared origin and representation |
|---|---|
| Input and result are integer sequences | Context input type; production's typed source/result frame. |
| Fresh, initially empty storage before traversal | Source `into a fresh sequence`; production and accumulation vocabulary contracts; `create_store` before `traverse`. |
| Every input occurrence, in encounter order | Source order modifier, traversal definition and production's exhaustive contract. `traverse` has increasing-position order; empty traversal does no work. |
| Complete current activity before advancement | Existing accumulation definition, insertion's synchronous rule, and traversal contract. |
| Append one retained occurrence, preserve order and duplicates | Retention definition and the shared collected-sequence policy's `append_all_occurrences`. |
| Conditional query sees the pre-insertion destination | Absence and retention contracts; membership is the branch test, insertion only the false path. True selects an empty ordered activity and continues. |
| Linear equality and first-match stopping | Source `using linear search`; existing lookup realization, source-defined membership traversal/equality/stop. Exact int64 equality has no coercion. Nested stops target only the instantiated search. |
| Unconditional retention makes no query | Source `every occurrence` supplies insertion directly as the traversal child. |
| Completed collection is the result, including empty | Production contract: `return_value` follows traversal. No witness-success/exhaustion convention is used for production. |
| Ownership and lifetime | Production contract selects `private_until_scope_returns` and `copy_on_return`; runtime details below. |
| Input preservation, ordering of empty true-path activity, resources | Existing profile defaults: read-only stable inputs, complete-before-next sequencing, sufficient resources assumed. |

Technical spellings can change through vocabulary data. A test renames collect,
retain, absence, destination, and lookup phrases together and executes the result.
There is no public prose for the integration caller in this checkpoint.

## Typed nodes and definition composition

The Node union gains three tags using existing typed reference/binder/child fields:

| Node | Contract |
|---|---|
| `value_scope` | Sequence-valued activation owning temporary stores. Execute composed children in order. Propagate a returned sequence, targeted stop, or error; release owned temporaries on every exit. It performs no traversal, membership test, or insertion itself. |
| `return_value` | Read its sequence reference, copy all contents into independent storage, and yield that sequence value. Its copy policy has a vocabulary origin. |
| `bind_result` | Internal composition relationship: evaluate the producer once, then bind its returned sequence read-only in a fresh caller frame and evaluate the consumer. Producer type must match the binder type; the node returns the consumer's result type. Propagate stop/error without starting the consumer. |

Conditional production is `value_scope` with ordered create, traverse, and return
children. The traversal has a branch whose test is membership via a definition
instance, whose true path is empty, and whose false path is insertion. Unconditional
production uses the same children with insertion directly inside traversal.
There is no deduplication node or evaluator outcome handler.

The ordinary definition envelope now admits either supported result type.
Every body is parsed and resolved normally, including unused definitions. The
resolved body's type must equal its signature. Lookup realizations must still
return boolean. Binding/access checks, source dependency cycle rejection, body
caching, provenance qualification, and local identity freshening are shared.
No second definition registry or sequence-definition whitelist exists.

The registered `stable-integer-collection` definition has conditional.txt as its
operational body. Tests use the normal instantiator to produce that sequence,
resolve a read-only sequence binding, and instantiate the existing membership
definition against that reference. The internal `consumeResult` constructor checks
the producer/binder types; the normal formal binder independently checks the
consumer's sequence participant. A boolean cannot satisfy either check. This is
an internal composition test, not supported application prose or a Go algorithm.

## Runtime values, lifetime, and budget

Ordinary continuation, boolean values, sequence values, targeted stops, and errors
remain distinct. Boolean witness searches retain their existing behavior. A value
scope is not a witness search and has no true-on-match or false-on-exhaustion rule.
Definition execution forwards its child's typed value and validates that type.

**Copy on return** occurs in `return_value`, before the producing scope releases
its temporary store. It creates a separate Go slice and copies values in order.
The returned runtime sequence is read-only to composed callers. Scope cleanup
clears only stores registered as owned by that activation; it never clears the
copied result or borrowed caller storage. A result binding holds the copied value
through consumer execution; ordinary Go reachability reclaims it afterwards.
At the public API boundary the returned slice belongs to the client and may be
mutated. Each evaluation produces independent storage. Empty results use a
non-nil zero-length slice. Inputs must remain stable during execution.

Go slices, allocation, append, and return copying remain explicitly foundational
runtime storage operations. Their physical implementation has not been defined
in controlled language. Resource assumptions remain as before; Go allocation
failure is not modeled as a recoverable language operation.

Preflight still inspects every child and both branches before execution, including
nested definitions. Deferred hash operations and unknown nodes fail even on empty
inputs or unreachable paths. Unused hash policy metadata remains harmless.

The positive finite budget charges node entries and occurrence visits as before,
and now also **one step per copied return element**. Return-copy failure exposes
no result, and scope cleanup still runs. Returned values are published to Execution
only after root success. Tracing adds no execution steps or different behavior.
New trace events mark value-scope entry, completed return copies, collection
completion, and result binding; sequence definition returns carry type and length.
They do not include mutable slice aliases or whole sequence snapshots. The existing
aggregate bound of at most two events per consumed step remains valid. Partial
traces are diagnostic history, not successful partial results.

## API and CLI compatibility

`Execution.Result *bool` is preserved. `Execution.Collection *[]int64` supplies the
new result alternative. Execute guarantees exactly one non-nil result field on
success, and neither on error. A successful empty collection has a non-nil pointer
to a non-nil empty slice. API clients may mutate its contents independently.

Boolean execution JSON remains `{"result":true,"steps":...}` (optional trace).
Collection execution JSON is `{"result_type":"sequence<int64>","result":[],
"steps":...}` with the actual array contents. The type's angle brackets may appear
as equivalent JSON Unicode escapes. The custom output marshaler preserves old
boolean behavior; clients decoding the new array result must handle that variant.
Execution is an output API, not a composition or JSON-input decoder.

The existing CLI needs no new flags or execution branch: its encoder exposes the
new result variant. Inspection still emits composition JSON. Errors still emit a
structured diagnostic on stderr, no successful output, and exit 1.

Restricted: no hashing, sorting, recursion, Go backend, optimization, further
algorithms, unrestricted English, mutation during traversal of the same collection,
or public caller syntax. Source-derived behavior is checked; mathematical property
conformance remains trusted rather than proved.
