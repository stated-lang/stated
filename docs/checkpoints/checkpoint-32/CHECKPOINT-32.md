# Checkpoint 32: direct sequence-length observation

Checkpoint 32 admits `the length of SEQUENCE` everywhere the bounded scalar
expression grammar is already accepted. `SEQUENCE` is resolved by the same
reference machinery as indexed read: it may be a context input, an ordinary
definition formal, a prepared result, or another eligible completed
`sequence<int64>` result. Candidate ambiguity is decided before type checking.
A computed sequence expression is rejected locally and must first be explicitly
prepared. Mutable destinations are not declarations in this source-reference
grammar, so the operation cannot observe an in-progress store.

The resolver lowers the expression to one general `sequence_length` node with a
`sequence<int64>` source and `stored_sequence_length` rule. At runtime it borrows
the resolved `runtimeSequence`, reads the already stored Go slice length, converts
that `int` to `int64`, and returns it. It does not traverse, copy, reconstruct, or
invoke `integer-count`; ownership is unchanged. Go's supported architectures use
an `int` no wider than 64 bits, and a slice length is a nonnegative `int`, so every
representable runtime sequence length fits `int64`.

This is a foundational representation observation, not an algorithm authored in
controlled English. Indexed read and length share source-reference resolution,
but remain separate operations: indexed read evaluates and checks a position and
returns an element; length reads stored representation metadata and returns its
size. The source-defined count definition remains operationally distinct and is
not optimized, rewritten, or automatically replaced.

## Evaluation and charging

Every reached `sequence_length` node executes independently. An inline occurrence
therefore observes each time control reaches it. An explicit preparation remains
eager, observes once per enclosing invocation, binds the returned int64, and lets
later references reuse that binding. There is no implicit preparation, caching,
or hoisting. A skipped branch performs no observation, while whole-tree preflight
still validates its executable children.

The charge boundary is two evaluator steps: ordinary node entry, then the direct
representation observation before source access and successful event publication.
It is identical for lengths 0, 1, 257, and 8192. A successful `sequence_length`
event identifies the operation semantic ID and activation, referenced sequence
identity and source activation, and both the returned int64 value and stored
length. Existing `result_bind`, pair-construction, and accumulator provenance
connect preparation and initializer consumers to that result. No traversal event
is fabricated.

## Direct-length lower bound

`direct-length-search.txt` is the approved wording verbatim. It explicitly
prepares the length, and checkpoint 31's unchanged computed initialization builds
`(0,length)` using the existing checked subtraction. Checkpoint 30's unchanged
source-defined narrowing performs the search. The application context contains
only the read-only reference sequence and candidate.

For `[1,3,3,3,7,9]` and target `3`, one length observation returns `6`, the
initializer is `(0,6)`, transition intervals are `(0,3)`, `(0,1)`, `(1,1)`, reads
are `3,1,0`, and the result is `1`. No count activation or traversal occurs.
Empty input observes `0`, initializes `(0,0)`, evaluates one false guard, performs
no transition or read, and returns `0`. Sortedness remains a caller precondition;
the evaluator neither scans to validate it nor sorts the input.

The retained `count-based-search.txt` and direct-length specimen return identical
results and narrowing intervals. Their initialization differs observably: count
executes its encounter-order traversal, whereas direct length executes one stored
length observation. Consequently, after an already materialized sequence is
available, count-based full search has O(n) evaluator initialization and direct
length permits O(log n) evaluator search work. This statement excludes parsing,
JSON input decoding, compilation, and any explicit sequence production. In
particular, preparing a copied or distinct sequence is not claimed constant-time.

## Provenance, scope, and boundaries

The prepared-copy specimen completes one copy before observing its length. The
length event and every indexed read name that copy's returned identity and
activation. Tests also cover a prepared distinct sequence and replacement of only
the copy definition's operational body; observed contents, length, initial
interval, and result all follow the actual returned sequence.

Tests cover scalar preparation, conditional operands, checked arithmetic,
ordinary source-defined return, computed initialization, reached transformation,
two inline observations versus reuse of one prepared result, budget interruption
at observation and after binding, skipped-branch preflight, diagnostics, and two
independent ordinary full-search instances. Existing arithmetic and indexed-bounds
failure behavior is unchanged.

No approved wording correction was needed: the approved phrase has exactly one
sequence declaration in its context. The general rule is to gather all visible
context, prepared, and completed-result candidates before type filtering and
reject any concrete ambiguity locally.

There is no count optimization, special initializer/search path, automatic
preparation, new arithmetic or type, pair preparation, arbitrary naming,
assignment, indexed write, sorting, recursion, or backend work.
