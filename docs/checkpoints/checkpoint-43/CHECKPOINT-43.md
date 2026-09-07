# Checkpoint 43: sequence expressions at scalar consumers

Checkpoint 43 admits an existing sequence expression as the source of a checked
indexed read, a stored-length observation, or a parameterized integer concept.
It adds no expression kinds, algorithms, types, signatures, caches, or hoisting.

## Shared lowering

`consumeSequenceAtScalar` isolates the pending producer/result binders created
while resolving one sequence operand and wraps those ordinary bindings directly
around its scalar consumer. A direct context, prepared, scoped, or visible-result
reference creates no pending binding, so its historical node shape and cost are
unchanged.

For an indexed read with production, the position is completed into a fresh
`int64` binder first. The isolated sequence producer and sequence binder execute
inside it, followed by the ordinary checked read. Bounds checking therefore sees
the completed sequence length and occurs after source production. Length has one
source-production wrapper. A parameterized concept keeps its existing scalar
parameter binder outside the source-production wrapper and definition instance.

Inline bindings stay inside the reached transformation, conditional alternative,
or scalar expression. Repeated text creates repeated runtime activations. Explicit
preparation remains at its authored boundary and later references reuse its one
completed identity without copying it.

## Wording correction

Original: “Use an already sorted reference sequence and independently specified
lower-bound expectations.” This leaves the concrete sample values unspecified.
Revision used by the public specimen: reference `[1,3,3,7]`, targets `[0,3,8]`,
expected lower-bound positions `[0,1,4]`. Competing interpretations differ only
in which sorted reference and targets are chosen. The general rule is that a
lower-bound result is the first position whose value is not less than the target,
or the sequence length when no such position exists.

## Boundaries retained

Nested-sequence construction and preparation are not broadened. The iteration
transition source remains an explicit reference-only position and retains its
“prepare computed sequence expressions first” diagnostic. Construction
elements retain their old scope; current-occurrence references are admitted only
where they already were. Reference ambiguity is still diagnosed before type
compatibility. Other reference-only sequence positions retain their existing
diagnostics. There are no indexed writes, automatic sharing, copy-and-read,
distinct-length, lower-bound-copy primitive, parser rewrite, or backend change.

See `EXECUTION.md` for specimens, counts, ordering, failures, and verification.
