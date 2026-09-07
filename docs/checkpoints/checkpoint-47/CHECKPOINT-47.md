# Checkpoint 47: static FIFO/LIFO graph worklists

The standalone Go backend lowers the existing checkpoint-36/37 resolved graph
trees. No source grammar, resolver graph, or interpreter algorithm changed.
Generated code contains native typed values, loops, conditionals, and labeled
breaks; ordinary membership and neighbor definitions remain structurally
inlined at their call sites.

The added general operations are read-only `sequence<sequence<int64>>` inputs,
checked `row_read`, private FIFO/LIFO `worklist<int64>` storage, insertion,
emptiness, removal, boolean references, exact equality, composed linear
membership, boolean searches/stops, and the already-resolved traversal and
iteration exits needed by these trees.

## Storage, admission, and ownership

Generated worklists use a typed Go struct containing `pending []int64` and a
FIFO `head int`. FIFO removal reads `pending[head]` and increments the head;
it never shifts the remaining values. LIFO reads and removes the final pending
element. Insertion always appends, preserving authored order and duplicate
occurrences.

Admission is not fused. The generated statements separately complete the
source-defined linear-membership definition, bind its boolean result, branch,
append an accepted value to the discovered sequence, and append it to pending.
There is no hash set or deduplicating enqueue helper. Consequently admission
has linear membership cost and no overall `O(V+E)` claim is made.

Nested JSON is decoded row by row into exact signed `int64` values. Null rows,
null elements, fractions, deeper arrays, out-of-range integers, and malformed
shapes are rejected as `runtime_input`. Empty rows remain non-null empty Go
slices. A row position is evaluated once, checked as `int64` before conversion,
and then used to borrow the selected row. The borrowed row is read-only in the
emitter; authored `return_value` nodes perform their normal element-by-element
copy. Private result/discovered/worklist state is allocated anew on every
scope activation.

Whole-tree inspection still rejects unsupported or deferred nodes before any
Go is emitted, including nodes under an unselected runtime branch.

## Static control

Membership success assigns the search's typed boolean result and breaks only
that search's native Go loop. Worklist empty/match exits break only the resolved
worklist repetition. Definition instances impose a control boundary. The test
suite places a stopping worklist inside an actual caller traversal; both caller
occurrences run after their inner worklists stop and return normally.

Generated programs contain no runtime binding environment, tagged-flow
propagation, node scheduler, operation dispatch, function-list scheduling, or
graph/BFS/DFS helper.

## Scope and exclusions

This checkpoint adds no policies beyond FIFO/LIFO, sorting, graph validation
scan, hashing, shortest-path metadata, parallelism, caching, tracing, or
optimization. Generic nested types, writable nested inputs, graph types,
sequences of pairs, nested pairs, and generic tuples remain unsupported.

Checkpoint-44 through checkpoint-46 result values, costs, diagnostics, and
static pair behavior remain covered. The checkpoint-46 AST assertion now
locates the resolved accumulator and completed replacement-source bindings and
checks their actual assignment, instead of counting unrelated assignments.

