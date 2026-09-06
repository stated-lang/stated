# Checkpoint 19: state-dependent early termination of accumulation

Status: COMPLETE for the approved strict-greater-than stopping clause.

## Accepted descriptions

The public compiler and `describe` CLI accept the checkpoint's running-addition final and prefix descriptions and the doubled-accumulation prefix description. The optional sentence is exactly:

> After each update, stop if the accumulated value is greater than the limit.

It occurs between the existing update sentence and result-policy sentence. No wording correction was needed. Accumulations without this sentence retain their checkpoint-18 graph and evaluator-step cost; no constant-false comparison is inserted.

Checkpoint 18 now owns `checkpoint-18/vocabulary.json`. Checkpoint 17's vocabulary is byte-for-byte identical to its state at checkpoint 17, so its recorded commands remain valid.

## Lowering and control

Both result policies share the following explicit per-occurrence graph order:

1. invoke the ordinary source-defined update with the prior private accumulator and current occurrence;
2. bind its successful integer result;
3. `replace_accumulator` with that result;
4. in prefix mode, `insert` the updated accumulator into the private result sequence;
5. evaluate one existing `greater_than` node against the live accumulator and resolved limit;
6. if true, execute `exit_traversal` targeted at this named traversal; otherwise continue.

`exit_traversal` is a value-less successful control relationship, separate from boolean membership `stop`. The targeted traversal consumes it and returns ordinary continuation to its enclosing value scope. Existing `return_integer` or copy-on-return `return_value` therefore executes after the exit, followed by normal private-state cleanup. Preflight proves that the target is a lexically enclosing traversal and resets target visibility across ordinary-definition boundaries, preventing an exit from targeting a definition, sibling traversal, value scope, or caller traversal.

The accumulator operand is represented structurally by the resolver-created private reference. It is never recovered by comparing strings. A declared or prepared scalar using the same phrase is rejected as a collision. The limit uses the existing scalar-reference resolver, including ambiguity-before-type and prepared integer bindings. Update definitions see accumulated state only through their explicit formal binding.

## Behavioral evidence

For running addition with input `[3,4,100]`, initial `0`, and limit `5`, only `3` and `4` are visited. Updates and replacements are `0→3→7`; comparisons are `3>5` false and `7>5` true. Final output is `7`; prefix output is `[3,7]`. Prefix trace order is exactly `replace, append, compare, replace, append, compare, exit`, and the ordinary result return follows the exit.

Equality input `[2,3,1,100]` yields `[2,5,6]`; equality at five does not stop. Initial `10`, input `[-20,30,100]`, and limit `5` yields `[-10,20]`, proving there is no initial-state comparison. Doubled accumulation yields `[1,4,11]` and never begins the fourth occurrence. Empty, no-match, and last-occurrence cases are covered independently.

With `[1,MaxInt64]`, limit zero exits successfully after prefix `[1]`, skipping overflow. Limit one reaches the second update and fails with no document result or partial prefix publication. Budget exhaustion inside an entered update produces no successful update return, replacement, append, comparison, later visit, or result. A later execution remains independent.

Replacing only `running-addition.txt` with `Return the input value.` changes `[3,4,100]` prefixes from `[3,7]` to `[3,4,100]`; comparisons read actual replaced state rather than predicting addition. A prepared reference-sequence count is produced eagerly once, reused by every reached comparison, and still runs for empty accumulation input while the comparison does not.

An ordinary stopping-prefix producer returns `[3,7]`; its caller then traverses that completed sequence once and historical summation returns `10`. A separate internal outer-traversal composition invokes a stopping accumulation twice: each inner exit is consumed locally, both definitions return, and both outer occurrences continue. Two independently freshened instances have disjoint traversal/exit targets, accumulators, stores, and binders and remain correct across a repeated run. Existing membership-stop tests continue to cover the unchanged boolean machinery.

## Diagnostics and preflight

Tests cover sequence, unresolved, and ambiguous limits; accumulator-name collision and out-of-scope accumulator wording; malformed clauses; unsupported/trailing comparator material; missing result policy; and a malformed internal exit target rejected with zero evaluator steps. Preflight still visits update bodies that runtime stopping would skip, so deferred content fails at zero steps while a dynamically skipped arithmetic overflow remains valid.

See [EXECUTION.md](EXECUTION.md) for reusable fixtures, commands, and actual CLI results.
