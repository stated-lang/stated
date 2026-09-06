# Checkpoint 28: explicit scalar-expression preparation

`First compute EXPRESSION. Then COMPUTATION.` now admits the existing bounded
scalar-expression grammar when `EXPRESSION` resolves to `int64`. Indexed reads,
pair projections, checked addition, declared int64 references, integer literals,
and supported unary scalar concepts use the same parser and resolver as ordinary
scalar positions. Pair and sequence results are rejected by the scalar
preparation relationship; existing sequence-concept preparation remains a
separate supported case.

The vocabulary field `scalar_preparation_result_forms` declares the generic
forms exported by every scalar preparation. This specimen declares `that
computed value`. A scalar concept preparation also exports that concept's
`result_forms` (for example `that number`, `that sum`, or `that doubled result`).
A non-concept scalar expression exports only the generic forms. A sequence
preparation exports only its sequence concept's existing result forms, such as
`that copy` or `those values`. Forms are declarations, not names: authors cannot
choose arbitrary identifiers, and resolution never infers anaphora from type or
proximity.

Parsing appends a declaration only after its expression, so the expression
cannot see itself or a later result. Branch parsing retains its existing copied
preparation environment: branch-local declarations do not enter the sibling or
caller. Ordinary definition compilation supplies an isolated context and
freshens all preparation binders per static instance. Repeated definition
activations reuse the static binder identity with distinct runtime activations.
All matching declarations and context forms are collected before type
filtering; two eligible preparations or a context collision are ambiguous.

Resolution lowers a scalar preparation to its ordinary scalar producer and the
existing typed `bind_result` producer-consumer relationship. The producer is
therefore eager, completes before the continuation, publishes its immutable
result only after success, and executes once per enclosing invocation. A
preparation inside the indexed transition executes once per transition call.
References consume the returned binding and do not rerun its producer. No
preparation evaluator case, cache, or common-subexpression elimination exists.

The approved indexed-maximum body is accepted verbatim. Its one indexed read is
bound before the conditional; the comparison and selected replacing alternative
refer to that binder. The pair completes and binds before the existing atomic
accumulator replacement. The original inline checkpoint-27 body remains valid
and independently evaluates each authored read. No wording correction was
needed: the scalar grammar and the `Then`, comma, and `Otherwise` delimiters give
one concrete interpretation.

Conditional and repetition comparisons continue to share scalar-expression
lowering, with their established publication policies kept explicit. A plain
reference in a conditional flows directly to comparison, restoring the
pre-checkpoint-27 cost. Computed conditional operands still execute and bind
left-to-right. Checkpoint-24 repetition guards retain their complete-operand
bindings, including reference operands; checkpoint-26's reference specimen is
again 160 steps. This is a scoped lowering distinction, not global binding
removal.

Boundaries remain unchanged: public direct scalar `Return`, directly nested
conditionals, computed sequence operands at use, pair preparation, arbitrary
naming, assignment, mutation, new arithmetic, new types, signature expansion,
recursion, caching, optimization, and backend work are not added.

