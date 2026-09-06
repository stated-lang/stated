# Checkpoint 26: pair-state transitions with explicit sequence inputs

Checkpoint 26 generalizes the bounded explicit-data transition frame from
checkpoint 25. Its fixed semantic roles are `state`, `source`, and `result`:

* `state` and `result` have the same supported type, either `int64` or
  `pair<int64,int64>`;
* `source` is `sequence<int64>` and is read only.

Participant declaration order has no meaning. Definition identities, ordinary
formal names, and realization binding order are independently configurable;
the realization bindings explicitly connect them to the fixed semantic roles.

The approved `indexed summation` definition is ordinary source. Its first pair
component projects the current input pair and adds one. Its second component
independently projects that same immutable input pair, indexes the fixed input
sequence with its old first component, and performs checked addition. Existing
structured scalar lowering evaluates the first component completely, then the
second, and only then constructs and returns a pair. Existing result binding
and `replace_accumulator` form the atomic publication boundary. Prefix
observation occurs after replacement.

No evaluator operation was added. The only foundational production change is
the shared frame recognizer carrying the supported state type into existing
repetition lowering and exact ordinary-definition validation. Pair projection,
pair construction, checked addition, indexed reads, ordinary instantiation,
result binding, replacement, guards, observations, and repeat control are all
reused.

The approved body was accepted verbatim. No wording correction was necessary:
the structured scalar grammar parses the outer pair's first operand through
the first `using checked addition`, then parses the second operand through its
own terminal `using checked addition`. The general rule remains structural
grammar and declared references, never proximity-based or type-filtered phrase
guessing.

This remains deliberately bounded. It does not provide arbitrary products,
generics, closures, mutable components, pair preparations, `sequence<pair>`,
indexed writes, arbitrary arity, recursion, cycle detection, caching,
reassociation, optimization, or backend work. Historical count/sum execution
and step costs are unchanged.

Checkpoint-25 evidence was also repaired: the distinct producer keeps its
concept/definition/signature/caller while only its operational body is swapped
for ordinary copying; tests connect preparation result identity and activation
to transition reads; the nested shared-value result is independently asserted
true; and role/configurability wording is explicit.
