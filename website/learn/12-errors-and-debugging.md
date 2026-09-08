---
title: Errors and debugging
description: Compiler diagnostics, runtime failures, traces, semantic steps, and exact budgets.
---

# 12. Errors and debugging

Stated keeps success and failure channels distinct. Compilation and runtime failures write one JSON diagnostic to standard error, write nothing to standard output, and exit nonzero. Successful generated programs write one result object plus a newline to standard output and leave standard error empty.

## Complete failure example

<<< ../examples/projects/overflow.ce{txt}

```sh
/tmp/defdesc-build -source website/examples/projects/overflow.ce -output /tmp/overflow
printf '%s\n' '{"input":[9223372036854775807],"threshold":0}' | /tmp/overflow
```

The reached doubling fails with category `execution_overflow`. No partial destination is published. Input failures use `runtime_input`; out-of-bounds indexed or row reads use `execution_bounds`; a too-small positive budget uses `execution_budget`.

For interpreter inspection, add `-execute -inputs INPUT.json -trace` to `cmd/describe`. The result includes semantic trace events. Tracing does not change work or result. Generated programs do not support tracing.

Both engines stop before a semantic step that would exceed the positive limit. If a successful run reports `steps: N`, `-steps N` succeeds and `-steps N-1` fails with `execution_budget`. The default is `100000`.

## Exercise

Change the threshold to `9223372036854775807`. Should the same maximum integer still overflow?

::: details Verified solution
No. The strict comparison rejects it, so doubling is skipped and the verified result is `[]`. Static validation still checks that the transformation is well-formed.
:::

[← Defining reusable vocabulary](./11-defining-vocabulary) · [Reference →](../reference/)
