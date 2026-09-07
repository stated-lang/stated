# Checkpoint 40: consistent concept ambiguity and typed resolution

Integer-concept use sites now follow one ordering rule: choose the grammatical
category, collect all lexically matching declarations in that category,
diagnose zero or multiple declaration identities, then validate the unique
declaration's construction-specific participant frame and realization before
lowering it through the existing composition machinery. Expected state/result
types and supported frame shapes do not remove lexical competitors.

## Resolution inventory

| Use position | Before checkpoint 40 | Current eligibility and validation |
| --- | --- | --- |
| Ordinary scalar expression, including authored definition bodies | Collected only unary and parameterized shapes | All `integer_concept` declarations compete; the scalar resolver then requires unary `int64 -> int64` or the established parameterized frame |
| Inline comparison integer operand | Collected all integer concepts, but omitted concept identities from ambiguity diagnostics and could fail later as a binding accident | All `integer_concept` declarations compete; the unique declaration must have the historical sequence-consuming integer frame |
| Explicit preparation | Its integer subgrammar prefiltered unary and parameterized declarations | All integer declarations compete at the preparation boundary; the unique declaration is routed to the existing scalar or sequence preparation path and then typed |
| Accumulation update | Collected only supported scalar/pair update frames | All `integer_concept` declarations compete; accumulation lowering validates the unique update frame against the initial state |
| Repetition transition | Collected only supported state-transition frames | All `integer_concept` declarations compete; repetition lowering validates state, optional source, optional parameter, result, and realization |
| Parameterized integer expression | Shared the scalar prefilter | All `integer_concept` declarations compete before the existing parameterized frame check |
| Historical and external-input tabulation recurrence | Already collected all integer concepts (checkpoint 39) | Uses the shared collector; tabulation lowering distinguishes and validates the two existing recurrence frames only after unique selection |

The shared mechanism is intentionally small: `lexicalTermMatches` collects one
candidate per declaration for a construction-supplied category predicate. It
does not parse operands, infer result types, or know supported signatures.
Construction-specific parsing and lowering remain separate.

Sequence concepts and non-concept grammatical categories retain their existing
resolvers. Result/preparation references also remain a separate ambiguity
family. Repetition, accumulation, comparison operands, and tabulation have
different participant placement after selection, but no longer different
integer-declaration collection rules.

## Phrase and declaration convention

Every admitted form that matches the current token prefix makes its declaration
eligible. Complete and overlapping-prefix matches from distinct declarations
therefore remain competitors; neither longest match, first declaration, term
order, expected type, nor supported signature wins. Multiple matching forms on
one declaration are aliases of one identity and yield one candidate. For that
already-selected declaration, vocabulary form order retains the historical
token-boundary convention.

Concretely, one declaration whose forms are ordered `the aliased value of`,
then `the aliased value` accepts the complete phrase. Reversing those forms
selects the prefix at the historical token boundary, leaving `of` to produce a
reference diagnostic. The two forms still name one declaration rather than an
ambiguity. Checkpoint 41 preserves this ordering rule unchanged.

Valid overlapping declarations may coexist unused. Malformed metadata,
realizations, missing definitions, invalid roles/bindings, source errors, and
definition cycles are still checked globally and independently of use-site
resolution. Consequently a collision used in any ordinary source-defined body
fails while the definition library is validated, even when the requested outer
body does not call that definition.

## Bounded restrictions

The public grammar has no free-standing typed pair-return program and no
standalone syntax for applying an accumulation or transition concept as an
inline sequence operand. Those unsupported combinations were not manufactured
for ambiguity tests. Existing representable consumers cover unary versus
sequence-consuming, parameterized versus unary, scalar-state versus pair-state,
scalar-update versus pair-update, and historical versus external recurrence
collisions.

The public corpus in this directory contains an unchanged historical
input-dependent tabulation, an ambiguous scalar application, an ambiguous
recurrence, and a uniquely selected sequence-consuming declaration used where
a unary scalar is required. See `EXECUTION.md` for commands and observed
results.
