# Checkpoint 17: scalar composition boundary

Scalar references carry their declaration kind structurally. A current occurrence is created only by transformation parsing; a formal or context declaration remains that declaration even when its admitted form is `that value`. Competing declarations and the occurrence are ambiguous before type checking, and no occurrence exists outside transformation scope.

Scalar-return documents remain private to ordinary definition bodies. The restriction recursively covers conditional alternatives and their local preparations. Transformations otherwise use the existing definition, preparation, conditional, result-binding, freshening, preflight, checked-arithmetic, and copy-on-return contracts; this checkpoint adds no syntax or signature shape.

The reusable vocabulary, context, definition bodies, public sources, and runtime inputs in this directory are the integration fixtures. Structural and execution evidence is in `TestCheckpoint17*` plus the restored mixed-scope `TestCheckpoint15OrdinaryDefinitionInstancesRemainDisjoint`.
