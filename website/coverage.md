---
title: Documentation coverage inventory
description: Capability-to-page, example, interface, and verification evidence mapping for Stated.
---

# Documentation coverage inventory

This inventory maps the maintained surface to public explanation and executable evidence. “Project” means the self-declaring `defdesc-build` workflow; “broader CLI” means explicit context/vocabulary/profile with `cmd/describe`.

| Capability | Website coverage | Runnable or diagnostic example | Interface | Verification evidence |
| --- | --- | --- | --- | --- |
| project declarations and boundary | [Inputs](./learn/02-inputs-and-results) | `filter-double.ce` | project | site project suite + `engineering/project_test.go` |
| joined lists and `another` | [Inputs](./learn/02-inputs-and-results) | joined and separated variants | project | site suite + project tests |
| exact runtime JSON | [Types](./reference/source-and-types) | every project input; invalid cases | both | site failures + acceptance input checks |
| encounter-order collection | [Selection](./learn/03-selecting-and-transforming) | examples 01–02 | both | release acceptance |
| checked transformation | [Selection](./learn/03-selecting-and-transforming) | example 02; overflow diagnostic | both | reached/skipped overflow cases |
| Boolean coordination | [Conditions](./learn/04-conditions) | repair Task 1 three-condition | broader CLI | repair acceptance + coordination tests |
| outer conditional | [Conditions](./learn/04-conditions) | `conditional.ce` | project | site project suite |
| count and sum | [Aggregation](./learn/05-aggregation-and-distinct) | examples 03 and conditional | both | release acceptance/site suite |
| stable distinct and membership | [Aggregation](./learn/05-aggregation-and-distinct) | example 04 | both | release acceptance |
| scalar arithmetic/length/index | [Expressions](./learn/06-expressions-and-preparation) | lower-bound; definition bodies | both | release acceptance |
| pair construction/projection | [Expressions](./reference/expressions-and-computations) | example 05 | broader CLI/project-compatible | release acceptance |
| sequence construction/rows | [Expressions](./reference/expressions-and-computations) | examples 06, 09 | broader CLI | release acceptance bounds cases |
| explicit preparation | [Preparation](./learn/06-expressions-and-preparation) | lower-bound; prepared worklist repair | both | site + repair acceptance |
| composed sequence concepts | [Composition](./learn/07-composition-and-library) | `composed-pipeline.ce` | project | site project suite |
| parameterized concepts | [Composition](./learn/07-composition-and-library) | example 05; repair Task 4 | both | release/repair acceptance |
| copying and ownership | [Ownership](./reference/source-and-types#ownership) | copy project; all sequence results | both | site suite + release acceptance |
| scalar/pair accumulation | [State](./learn/08-state-and-search) | examples 03 and 05 | broader CLI | release acceptance |
| repetition and stop policy | [State](./learn/08-state-and-search) | example 05 | broader CLI/project-compatible | release acceptance exact budgets |
| binary lower-bound | [State](./learn/08-state-and-search) | example 05; repair Task 4 | both | release/repair acceptance |
| FIFO worklist | [Graphs](./learn/09-worklists-and-graphs) | examples 06 and 08 | broader CLI | release acceptance |
| LIFO worklist | [Graphs](./learn/09-worklists-and-graphs) | example 07 | broader CLI | release acceptance; no DFS claim |
| admission-time discovery | [Graphs](./learn/09-worklists-and-graphs) | examples 06–08 | broader CLI | release acceptance |
| stop before expansion | [Graphs](./learn/09-worklists-and-graphs) | example 08 | broader CLI | skipped/reached row cases |
| natural prepared worklist seed | [Graphs](./reference/expressions-and-computations#worklists) | prepared-seed repair | broader CLI | repair acceptance |
| Fibonacci tabulation | [Tabulation](./learn/10-tabulation) | example 09/project variant | both | exact 189-step release case |
| nonadjacent optimum | [Tabulation](./learn/10-tabulation) | example 10/project variant | both | release/site suites |
| ordinary definitions | [Vocabulary authoring](./learn/11-defining-vocabulary) | 14 packaged bodies | broader CLI | package load + acceptance |
| role bindings/frames/dependencies | [Library reference](./reference/library-authoring) | vocabulary metadata | broader CLI | metadata/compiler tests |
| fresh activation | [Library reference](./reference/library-authoring) | all source-defined calls | broader CLI | engineering tests + parity |
| installed/deferred profile policy | [Library reference](./reference/library-authoring#metadata-versus-proof) | set policy diagnostic | broader CLI | support preflight tests |
| duplicate/shared outcome vocabulary | [Vocabulary catalog](./reference/vocabulary) | engineering pairwise/shared checks | broader context/vocabulary | `cmd/describe` and engineering tests; not release corpus |
| inspection/execution/Go emission | [Commands](./reference/commands-and-diagnostics) | release quickstart | broader CLI | CLI tests + acceptance |
| trace and budgets | [Debugging](./learn/12-errors-and-debugging) | overflow/budget probes | broader CLI/generated | site + acceptance exact budgets |
| diagnostics/channels/status | [Diagnostics](./reference/commands-and-diagnostics) | malformed input/overflow/bounds | both | site failures + CLI tests |
| parser coordination defect | [Known issue](./status#known-parser-issue) | malformed diagnostic source | broader CLI | site verifier expects current acceptance |
| original expression language | [Boundary](./reference/support-boundaries) | top-level `examples/` | historical `cmd/defdesc` | original language tests; linked only |

The searchable [vocabulary catalog](./reference/vocabulary) lists every maintained term and alias. The [support matrix](./reference/support-boundaries) records combinations not established by this evidence.
