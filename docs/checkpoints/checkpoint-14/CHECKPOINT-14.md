# Checkpoint 14: conditional choice between complete computations

The final-computation position admits `If <int64 reference> is greater than <int64 reference>, <complete computation> Otherwise, <complete computation>`. The guard uses the existing scalar resolver and strict `greater_than` node. Both alternatives are parsed by the existing preparation and computation parsers; raw text is never split on `Otherwise`.

An alternative computation ends exactly where its existing complete multi-sentence grammar ends. `Otherwise,` is mandatory after the true alternative. The false alternative must reach end of source. Any other trailing token is rejected. Directly authored nested conditionals are deliberately unsupported; a called source definition may contain its own conditional.

The resolved representation is the existing `branch` relationship with a boolean `Test`, typed `Then` and `Else` children, and the common child result type. Both children are compiled and preflighted. Runtime evaluates the guard once and evaluates only the selected child. There is no fallback after failure.

Enclosing preparations use written-order preparation binding around the branch and are visible to its guard and both alternatives. Each alternative is resolved in an isolated child resolver seeded only with enclosing preparations. Its local preparations are eagerly bound inside that child, cannot enter the sibling or guard, and its pending sequence producers cannot escape. Only the selected final value returns.

Result ownership and cleanup remain properties of the existing value scopes: sequence returns copy their store before cleanup, int64 and boolean values copy directly, and each execution owns fresh activations. Budget charging is unchanged. Preflight recursively inspects the test and both children before evaluator steps, including definitions and preparations in an unselected child.

Checkpoint 13 ambiguity correction: a vocabulary result form is a candidate family, not a declaration. A same-spelled prepared result is retained alongside the family until resolution. If a concrete completed result in that family is also visible, resolution reports both declarations as ambiguous; a preparation is never silently preferred. No wording change was needed for the approved checkpoint-14 descriptions.

This is one bounded typed control relationship, not general control-flow completeness. Guards remain strict comparisons of visible int64 declarations. Occurrence-relative guards, literals, computed guard expressions, boolean preparations, nested authored conditionals, coercions, unions, defaults, and new signature shapes remain unsupported.
