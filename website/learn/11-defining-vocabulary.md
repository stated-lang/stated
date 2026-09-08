---
title: Defining reusable vocabulary
description: Ordinary definitions, typed role bindings, metadata, and fresh activation.
---

# 11. Defining reusable vocabulary

Reusable behavior is authored as an ordinary source body plus vocabulary metadata. Arbitrary reusable definitions cannot be declared inside a single project document. Authoring or testing a custom bundle therefore uses the broader `describe` CLI and separate context, vocabulary, profile, and body files.

## Complete ordinary definition

The maintained doubling body is executable Stated source:

<<< ../../release/library/definitions/integer-double.txt{txt}

Its definition envelope declares a read-only `int64` formal, an `int64` result, and this body file. A vocabulary concept then maps its semantic `source` and `result` roles to that definition. The compiler loads and compiles every body—even unused ones—before the public description.

Here is the complete maintained caller that reaches that definition after filtering:

<<< ../../release/examples/02-scalar-transformation/program.ce{txt}

Use the installed bundle for inspection:

```sh
go run ./cmd/describe \
  -source release/examples/02-scalar-transformation/program.ce \
  -context release/examples/02-scalar-transformation/context.json \
  -vocabulary release/library/vocabulary.json \
  -profile release/library/profile.json
```

Allowed ordinary formals are `int64`, `pair<int64,int64>`, `sequence<int64>`, and `sequence<sequence<int64>>` with checked access restrictions. Bodies must be acyclic; dependency cycles, missing files, bad bindings, result mismatches, and writes through read-only inputs are rejected. Every invocation receives fresh private state.

## Exercise

Open the downloadable [integer-double body](/downloads/library/definitions/integer-double.txt). Which compiler rule makes overflow explicit?

::: details Verified solution
The body uses `the sum … using checked addition`; adding an integer to itself raises `execution_overflow` when the mathematical result does not fit `int64`.
:::

[← Tabulation](./10-tabulation) · [Errors and debugging →](./12-errors-and-debugging)
