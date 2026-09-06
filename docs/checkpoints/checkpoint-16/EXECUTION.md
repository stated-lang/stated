# Execution contract

For every source occurrence, execution binds the original value, evaluates retention in its existing order, and skips transformation entirely when retention fails. On success it evaluates the scalar producer once, binds the returned integer, appends that integer once, and only then advances. The source occurrence is never modified.

Repeated evaluations of a static transformation site receive distinct runtime activations. Nested unary applications use ordinary definition entry, returned-result binding, and definition return events in operand order. Preflight visits transformation children even when input is empty or retention would skip them. Overflow or budget exhaustion exposes no collection result and performs no later append or traversal; a later independent execution owns fresh state.

