---
title: Stop before graph expansion
description: Append a target, then stop before reading its adjacency row.
---

# Stop before graph expansion

**Level:** advanced · **Result:** `sequence<int64>` · **Interface:** context + vocabulary CLI

<<< ../../release/examples/08-target-stop/program.ce{txt}

[Download source](/downloads/examples/08-target-stop/program.ce) · [Download context](/downloads/examples/08-target-stop/context.json)

The target is appended before the equality test; its neighbors are not read. This makes `target-row-is-not-read` a verified bounds-safety case.
