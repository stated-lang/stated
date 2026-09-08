---
title: Checked scalar transformation
description: Filter first, then double retained integers with checked arithmetic.
---

# Checked scalar transformation

**Level:** beginner · **Result:** `sequence<int64>` · **Interface:** project or context CLI

Filtering happens before transformation. A rejected value is never doubled, so even a value that would overflow is safe when its condition rejects it.

<<< ../../release/examples/02-scalar-transformation/program.ce{txt}

[Download source](/downloads/examples/02-scalar-transformation/program.ce) · [Download context](/downloads/examples/02-scalar-transformation/context.json)

For `{"input":[3,-2,0],"threshold":-3}`, the result is `[6,-4,0]`. A reached doubling of `9223372036854775807` fails with `execution_overflow`.
