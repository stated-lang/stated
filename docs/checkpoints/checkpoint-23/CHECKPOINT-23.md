# Checkpoint 23: checked indexed reads through scalar composition

Checkpoint 23 adds the bounded scalar expression:

`the value at position EXPRESSION in SEQUENCE`

`EXPRESSION` is the existing scalar-expression grammar and must return
`int64`. `SEQUENCE` must be an existing read-only `sequence<int64>` reference:
a context input, ordinary-definition formal, prepared result, or eligible
completed-result reference. A computed sequence-concept expression is not an
operand of an indexed read; prepare it first. The expression is admitted in
ordinary scalar returns, collection transformations, and final, prefix, and
stopping observations. Older reference-only scalar positions are unchanged.

The resolver lowers every accepted form to one `indexed_read` node. Its single
child computes the position exactly once. Runtime evaluation completes that
child first, charges the read boundary, resolves the already-completed source,
checks `0 <= position < length` while the position is still `int64`, and only
then converts it to `int`. Invalid positions produce `execution_bounds`; they
never clamp, wrap, count backward, return a default, or expose an optional
value. Position-expression failures occur before source access or a read event.
The operation performs direct element selection and does not traverse the
sequence.

Successful `indexed_read` trace events identify the source sequence and its
activation, the zero-based position, source length, selected value, and the
position operand's reference/source/activation/occurrence position when those
are available. The returned scalar carries the read node's identity and
activation. Ordinary result binding therefore links a subsequent append or
caller use to that exact read. The read borrows its source; only the selected
integer crosses the scalar boundary, and no sequence is copied or rebuilt.

Accumulation and repetition now share three deliberately narrow lowering
helpers: typed observation resolution, an observation result binding wrapped
around its consumer, and prefix publication. Their traversal/repeat nodes,
transition placement, post-update stopping branches, and final publication
remain explicit. Consequently the established schedules remain:

* accumulation: update, optional prefix observation/append, optional stop;
* repetition: transition and atomic replacement, optional prefix
  observation/append, then stop;
* final observations: only after traversal or repetition completes.

The approved gather, guarded gather, computed-position, prepared-source, and
state-driven descriptions are stored beside this document. No wording was
changed. [EXECUTION.md](EXECUTION.md) records the CLI evidence.

## Restrictions

There are no indexed writes, writable element references, slicing, optional
results, computed sequence operands inside a read, new arithmetic operators,
binary search, traversal-based indexing, pre-update loops, recursion, caching,
optimization, signature expansion, or backend work. Positions remain zero
based and signed `int64`; sequence access remains read-only.
