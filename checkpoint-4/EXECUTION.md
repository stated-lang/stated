# Checkpoint 4 execution contract

The interpreter accepts compiler-produced compositions from `engineering.Compile`,
not arbitrary externally authored composition JSON. It follows resolved nodes and
references. Outcome properties, technical spellings, definition IDs, and source
paths never select algorithms. Composition inspection remains available unchanged.

## Results and control

Evaluation distinguishes ordinary continuation (unit), a boolean value, a stop
carrying a boolean to a particular active search activation, and a structured
execution error. A stop is control flow, not a false result. Errors never become
algorithm results. The public result has no boolean value on failure.

| Existing node | Evaluation |
|---|---|
| search | Enter a fresh search activation. Execute unit body items in order. On ordinary exhaustion, return the node's exhaustion boolean. Handle only a stop targeting this activation; propagate other stops/errors. |
| sequence | Evaluate items in order. Continue only after ordinary unit completion; propagate stop/error immediately. |
| traverse | Enter fresh traversal state, read the source, visit increasing zero-based positions, and bind each occurrence before its body. A relative traversal begins strictly after its enclosing earlier occurrence in the same source. Finish each body's unit work before advancement. Empty traversal does no body work. |
| create_store | Allocate a new empty collected-sequence store, registered in the active search identified by its owner. |
| insert | Read the referenced integer and append one occurrence to the referenced local store before continuing. Retain duplicates. Never append to an input sequence. |
| equality | Read both int64 operands and compare exactly; return boolean. |
| branch | Evaluate the test first, then only the selected branch. Missing false branch means continuation. |
| stop | Find the named active search and propagate a stop tagged with that runtime activation. |
| definition_instance | Enter a fresh activation with access to the caller's references; execute its already instantiated child body and return that body's boolean. Do not reconstruct meaning from its name or binding metadata. |
| membership | Enter its boolean scope and evaluate the selected composed child. Return the child's boolean, including false after its nested search exhausts. There is no interpreter membership algorithm. |

Search exit releases references to stores it owns, on normal completion, targeted
stop, propagated stop, and error. Nested searches do not release caller-owned
stores. Traversal binders live in their traversal activation. Definition and
search activations are fresh on every evaluation, even when static identities
repeat across visits. Each top-level execution creates an independent environment.

Collected sequences use private Go `[]int64` slices, initially empty, with append
preserving all occurrences. Inputs are borrowed read-only for the duration of an
execution; callers must not modify them concurrently. Even aliased input slices
are never mutated or reused as backing arrays for local stores. This is an
explicit temporary foundational storage implementation, not a controlled-language
construction of physical sequence storage. Source-defined search still supplies
all membership comparisons and stopping.

## Boundary and budget

Runtime inputs are keyed by declared context IDs, not prose reference forms.
Missing/extra names and incorrect types are errors. Only int64 scalars and integer
sequences are supported. JSON integers are decoded directly as int64, without a
float64 conversion; out-of-range or fractional numbers are errors.

Before any evaluator action, preflight traverses the entire instantiated body,
including both branches and nested definitions. Unknown operations, unsupported
policies, and explicitly deferred realizations fail even when inputs might avoid
them. It inspects used nodes, not every policy in the manifest: unused hash
policies do not prevent a linear program from executing. Hash storage and lookup
are unavailable; neither Go maps nor linear search substitute for them. Historical
policy metadata about unconstructed physical storage/backend bodies does not
supply an algorithm: the slice adapter above explicitly supplies supported
sequence storage at this interpreter boundary.

A positive, finite step budget is mandatory for the API; the CLI supplies a
finite default. One step is charged before entering each node and before each
occurrence visit. Empty traversals still cost their node-entry step. References,
preflight, input validation, trace emission, and scope cleanup do not consume
additional steps. A failed charge performs no corresponding action and returns
`execution_budget`, never false. This bounds evaluator work, store growth, and
trace size; it does not bound compilation or input-file decoding.

## Trace

Optional trace events come from actual evaluator actions: search entry/completion,
occurrence visits with source and position, equality operands/results, store
creation/insertion/release, targeted stops, and definition entry/return. Every event
has the structural node path and a runtime activation number; semantic IDs are
included where present. Operand positions distinguish caller and stored occurrences.
Search completion records normal result, propagated stop, or error as appropriate.

Activation numbers restart for each execution and distinguish repeated evaluation
of the same static node. Events have the current step number. There are at most
two events per consumed step in aggregate (including release events attributed to
store creation). Tracing consumes no extra execution steps and cannot change a
result or the point of budget exhaustion. The API retains partial traces on error;
the CLI emits only the structured diagnostic on failure.
