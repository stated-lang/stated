# Checkpoint 46: static pair-state lower-bound search

The static Go backend now lowers the existing source-defined, stored-length
full-sequence lower-bound search. The expansion is deliberately bounded to
`pair<int64,int64>` and adds pair construction, first/second projection,
pair-valued bindings, definitions, conditionals and scopes, pair accumulator
initialization and atomic replacement, pair publication, and checked signed
`int64` division. Boolean negation is also lowered because it is present in the
resolved pre-update repetition guard.

No parser, resolver, interpreter, or source syntax changed. There is no binary
search evaluator or algorithmic midpoint helper: the authored definition still
selects the transition, comparison, indexed read, and checked arithmetic.

The generated pair is a typed two-field Go struct. Each component is evaluated
into its own typed temporary, in authored order, before the struct literal is
constructed. A completed pair result is bound to a typed temporary and the
private accumulator is replaced with one direct assignment. Thus a first- or
second-component failure cannot partially update pair state.

Checked division evaluates each operand once, left before right, then performs
the interpreter's separate validation charge. Zero and `MinInt64 / -1` use the
same diagnostic categories, messages, authored origins, and resolved-node
references as interpreted execution. Go integer division supplies truncation
toward zero without floating point.

Pair JSON is exactly a two-element array of signed 64-bit integers. Nulls,
fractions, wrong-length arrays, and out-of-range components are rejected.
Sequences of pairs, nested pairs, and generic tuples remain outside the
backend. Checkpoint 47 subsequently adds the existing FIFO/LIFO worklist and
read-only nested-integer-sequence graph shapes without changing pair lowering.

Structural tests parse emitted Go and require typed pair composite literals,
identify the actual accumulator replacement and its completed source binding,
and require exactly one direct assignment between those names. They also reject
interpreter-like frames, executable binding maps, and scheduling helpers; the
JSON input map is retained solely for input decoding.
