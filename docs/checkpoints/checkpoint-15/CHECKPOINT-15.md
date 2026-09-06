# Checkpoint 15: conditional scope composition

## Findings and repairs

### Candidate cardinality precedes type compatibility

Invariant: every concrete declaration admitted by a result phrase is collected before requiring exactly one declaration; only the uniquely selected declaration is checked against the participant type.

Reproducer: the `sequence-number` integer preparation was given the additional valid result form `those values`, while a completed `distinct-values` sequence admitted the same form. Through public `Compile`, checkpoint 14 returned an early prepared-result type error and omitted the completed declaration. A preparation by itself likewise supplies a type diagnostic; a completed sequence by itself resolves; a result-form family without a visible completed result supplies no declaration.

Repair: `preparedDeclaration` performs untyped discovery and supplies its diagnostic identity/origin. Sequence participant resolution collects it together with visible completed-sequence declarations, checks cardinality, then checks the selected type. No candidate-count exception or vocabulary-validation relaxation was added.

Evidence: `TestCheckpoint15ReferenceCardinalityPrecedesType` requires two distinct candidates and source spans for the collision, one candidate for the lone type error, zero candidates for the declaration-free family, and successful completed-sequence execution.

### Outer and alternative-local preparations

Invariant: `First compute` means the first preparation in the current document/alternative, irrespective of inherited outer declarations. Outer declarations are visible in the guard and both children; each child receives an isolated copy and cannot export declarations to its sibling or guard.

Reproducer: the approved mixed integer and sequence descriptions failed parsing at each branch-local `First compute`, because the parser compared against total inherited preparation count.

Repair: the preparation loop compares against its captured local `base`. Resolver isolation and `prepBase` folding already provided the required lexical visibility and selected-only eager execution once parsing admitted the descriptions.

Evidence: `TestCheckpoint15OuterAndLocalPreparationsCompose`, `TestCheckpoint15SequencePreparationThroughConditional`, the existing conditional scope diagnostics, and the CLI records in `EXECUTION.md`. Identical `that sum` declarations in siblings compile. Exact accumulator contribution arrays distinguish count `[1,1,1]` from sum `[4,7,4]`; selected producer identities and source activations establish absence/provenance rather than result equality alone.

### Failure, ownership, and repeatability

Invariant: enclosing preparation completes before the guard; a selected local preparation is eager even for an empty consumer traversal; failure never falls back or exposes a result; returned sequence storage is independent from prepared storage and caller inputs.

Evidence: `TestCheckpoint15SelectedLocalOverflow`, `TestCheckpoint15PhaseBoundariesAndPreflight`, `TestConditionalOuterFailureBudgetAndPreflight`, and `TestCheckpoint15SequencePreparationThroughConditional` cover selected/skipped overflow, recursive preflight of an unselected local producer at zero evaluator steps, dynamically discovered outer/guard/local budget boundaries, eager local work on an empty final traversal, mutation, and clean subsequent runs.

### Ordinary definitions and identity

Conditional bodies continue through the ordinary definition compilation, qualification, instantiation, and freshening path. `visitNodes` reaches test/then/else children, so local scope IDs, binders, stores, traversals, stop targets, references, and nested executable identities are freshened as part of the whole instance. Formal references are replaced only by that instance's bindings. Existing definition-instantiation tests execute opposite alternatives and recompile changed source under the same signature; checkpoint 15 structural tests compare the conditional descendants and result references across instances.

### Composition metadata boundary

Child compositions contain executable bodies, conditional child outcomes, commitments, policies, and qualified origins. The parent keeps the executable child bodies (including all node/store commitments and origins), merges selected storage policies from both children for validation/execution, and describes the public result as the conditional outcome. Input/type, resource, and preservation commitments are inherited into both children and remain on the parent. Branch outcome properties are intentionally not concatenated: they are descriptive alternatives embedded in ordinary definition `Instance` metadata when a definition boundary exists, while the top-level public outcome is `conditional`. No existing consumer requires a union of incompatible branch outcome properties.

## Verification

The required repository gates and actual CLI executions are recorded in `EXECUTION.md`. Historical checkpoint files were not rewritten.
