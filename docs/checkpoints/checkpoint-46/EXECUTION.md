# Checkpoint 46 execution evidence

The primary fixture is the existing `directLowerBound32` definition: it observes
the stored sequence length, constructs `(0,length)`, and narrows that pair using
the existing source-defined `lower-bound.txt` transition.

For `[1,3,3,3,7,9]` and target `3`, interpreted and generated execution both
start at `(0,6)`, read positions `3,1,0`, transition through `(0,3)`, `(0,1)`,
and `(1,1)`, and return `1`. Targets `0`, `1`, `4`, and `10` return `0`, `0`,
`4`, and `6`. Empty input returns `0` without an indexed read.

The exact successful budgets for targets `3`, `0`, `1`, `4`, and `10` are
respectively `157`, `155`, `155`, `157`, and `116`; budgets `156`, `154`,
`154`, `156`, and `115` fail. Generated and interpreted diagnostics agree in
category, authored origin, and resolved-node reference.

`checkpoint46_test.go` builds each generated search program once per composition
and reuses it across runtime inputs. It compares exact result type/value and
semantic-step count, proves the exact successful budget, and checks that one
step below success fails with `execution_budget`. A seed-46 oracle covers sorted
sequences with duplicates and derives expected positions by an independent
linear scan.

The batched checkpoint-33 source runs four independent ordinary search
instances and returns `[0,1,4,6]`. The checkpoint-31 count-based search remains
a separate compatibility case. Replacing only the existing transition source
with the identity transition changes the generated search into the same budget
failure as the interpreter; restoring the source restores successful behavior.

Focused pair programs cover first-component overflow, successful first
component followed by second-component overflow, suppression of later division
failure, every interruption boundary of a successful pair update, and a valid
replacement followed by a later division failure. Failed subprocesses are
required to emit no stdout. AST inspection independently establishes that both
components complete before pair construction and that replacement is one direct
assignment.
