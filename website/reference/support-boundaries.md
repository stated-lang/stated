---
title: Compiler boundaries and support matrix
description: Separate parsing, interpretation, Go generation, and evidence boundaries.
---

# Compiler boundaries and support matrix

Support is not transitive. A phrase accepted by grammar, an executable operation, and a backend-supported node can still form an unsupported combination.

| Area | Parsed/checked | Interpreter | Go backend | Maintained evidence |
| --- | --- | --- | --- | --- |
| `int64`; internal booleans | yes | yes | yes | scalar results; Boolean conditions |
| pair of integers | bounded forms | yes | yes | lower-bound state |
| integer sequence | broad bounded forms | yes | yes | extensive |
| nested integer sequence | read-only input/row | yes | yes | graph adjacency |
| preparation | scalar/compatible sequence | supported tree | supported tree | lower-bound/library bodies |
| ordered Boolean coordination | fixed forms | short circuit | guarded lowering | repair Task 1 |
| scalar/pair accumulation | bounded frames | yes | yes | sum/lower-bound |
| repetition | bounded transition/control | yes | yes | lower-bound |
| worklists | bounded FIFO/LIFO | yes | yes | examples 06–08 + repair |
| tabulation | bounded integer frames | yes | yes | Fibonacci/nonadjacent |
| ordinary definitions | acyclic typed bodies | fresh activation | static inline/lower | packaged definitions |
| trace | flag accepted | yes | no | not compared |
| hash/set profile | metadata accepted | rejected | rejected | excluded |

Parsing and static checking cover the entire tree, including skipped conditions and unexecuted branches. Interpreter preflight and Go backend inspection are separate whole-tree gates. The backend emits nothing when unsupported state is found.

The release corpus proves ten named compositions and four repair regressions through both engines. It does not prove arbitrary combinations, general-purpose completeness, automatic optimization, recursion, graph validation, shortest paths, recursive DFS, concurrency, caching, arbitrary English, or universal LLM authoring reliability.

The separate original expression language under `language/` predates this maintained engineering surface. It supports typed integer/Boolean function expressions only. Read its [historical specification](/downloads/history/expression-language-spec.txt); do not use that syntax in current Stated tutorials.
