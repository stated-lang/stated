# Checkpoint 2 review handoff

Status: READY FOR DESIGN REVIEW. Proposed only; not approved or implemented.

One fixed grammar uses declared concept and role names, explicit labeled supplies,
and mandatory application/conditional terminators. Calls supply every role once
in declaration order, preserving written left-to-right eager evaluation. Lexical
references use only the enclosing definition's roles. Elaboration needs only
checkpoint 1's existing five typed expression constructors.

Read PROPOSAL.md for grammar, scope, resolution, evaluation, parsing argument, and
communication limits; EXAMPLES.md for five complete examples, vocabulary/order
stress cases, and nine rejected descriptions; ELABORATIONS.md for every accepted
example's bindings, typed trees, and independently derived expected results.

Inspected checkpoint 1 SPEC.md, CHECKPOINT-1.md, README.md, both examples,
parser, resolver, typed representation, interpreter, and tests. Ran the existing
test command once on 2026-09-05:

```text
go test ./...
ok  	github.com/stated-lang/stated/cmd/stated-expr	(cached)
ok  	github.com/stated-lang/stated/language	(cached)
```

Exit status 0. These are cached checkpoint 1 results, not validation of a proposed
parser. Proposed parses and elaborations were reviewed manually. Output tables
cannot prove evaluation order; that guarantee follows from the existing evaluator
and the specified lowering.

No known unresolved grammar conflict. Repeated terminators and mandatory clause
order remain human readability tradeoffs; there is no implemented parser or
machine-checked unambiguity proof. This tests role-based composition, not a general
high-level engineering language. Review does not authorize checkpoint 3.

Only the four files in proposals/checkpoint-2 were added. Production code,
existing specifications, tests, and examples are unchanged. Final diff inspection
confirmed this boundary. The local commit containing this handoff records the
proposal; obtain its identifier with git log -1 --format=%H -- proposals/checkpoint-2.
Work completed within the requested 30-minute limit.
