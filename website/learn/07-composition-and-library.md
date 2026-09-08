---
title: Composition and the library
description: Reuse source-defined concepts, parameters, copying, and composed pipelines.
---

# 7. Composition and the library

Vocabulary terms may realize their meaning through ordinary Stated definitions. Bindings connect typed semantic roles to formal IDs; declaration order and familiar wording do not supply behavior.

## Complete program

<<< ../examples/projects/composed-pipeline.ce{txt}

```sh
/tmp/defdesc-build -source website/examples/projects/composed-pipeline.ce -output /tmp/pipeline
printf '%s\n' '{"input":[1,4,7,4],"threshold":3}' | /tmp/pipeline
```

The verified result is `[4,7,4]`. `a copy of the input` invokes the packaged sequence-copy definition and preparation stores that result once. `values above the threshold in that copy` invokes a parameterized sequence concept that passes both source and scalar parameter into its ordinary definition.

Every activation gets fresh local binders, accumulators, sequences, worklists, and control targets. Formal inputs are read-only. Returned sequences are copied into caller-owned storage.

## Exercise

Remove `First compute …` and try to place `a copy of the input` directly where an existing sequence is required. Why may preparation be necessary?

::: details Verified solution
Some grammar positions accept a computed sequence concept; others require an existing sequence reference. Explicit preparation bridges that boundary and also guarantees compute-once timing.
:::

[← Expressions and preparation](./06-expressions-and-preparation) · [State and search →](./08-state-and-search)
