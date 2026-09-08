---
title: FIFO graph worklist
description: Breadth-first-style graph processing with admission-time discovery.
---

# FIFO graph worklist

**Level:** advanced · **Result:** `sequence<int64>` · **Interface:** context + vocabulary CLI

<<< ../../release/examples/06-fifo-graph/program.ce{txt}

[Download source](/downloads/examples/06-fifo-graph/program.ce) · [Download context](/downloads/examples/06-fifo-graph/context.json)

Discovery occurs at admission time, before enqueue. Adjacency is a read-only `sequence<sequence<int64>>`; invalid reached row reads fail with `execution_bounds`.
