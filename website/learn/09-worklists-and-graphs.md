---
title: Worklists and graphs
description: FIFO/LIFO order, admission-time discovery, checked adjacency reads, and target stopping.
---

# 9. Worklists and graphs

Graph examples require a nested integer sequence for adjacency. The single-document project preamble cannot declare that type, so this lesson introduces the broader `describe` CLI with an explicit context file.

## Complete program

<<< ../../release/examples/08-target-stop/program.ce{txt}

Build the broader CLI, then run the maintained fixture:

Save or download this complete runtime input:

<<< ../examples/inputs/target-stop.json{json}

```sh
go build -o /tmp/stated-describe ./cmd/describe
/tmp/stated-describe \
  -source release/examples/08-target-stop/program.ce \
  -context release/examples/08-target-stop/context.json \
  -vocabulary release/library/vocabulary.json \
  -profile release/library/profile.json \
  -execute -inputs website/examples/inputs/target-stop.json
```

The verified result is `[0,7]`. [Download the input](/downloads/inputs/target-stop.json).

Context metadata declares `sequence<sequence<int64>>`; runtime adjacency is a JSON array of integer arrays. FIFO removes from the front; LIFO removes from the back. With the admission clause, discovery is recorded before enqueue, preventing repeated admission in cyclic graphs.

The target check occurs after append and before neighbor expansion. A matched vertex appears in the result, but its adjacency row is not read. Reached invalid rows fail with `execution_bounds`.

## Exercise

Use seeds `[0]`, adjacency `[[7]]`, and target `7`. Must adjacency contain row 7?

::: details Verified solution
No. The verified result is `[0,7]`; processing stops before attempting to read row 7.
:::

[← State and search](./08-state-and-search) · [Tabulation →](./10-tabulation)
