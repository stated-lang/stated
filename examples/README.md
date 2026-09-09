# Stated examples

These self-contained `.st` programs cover the complete subset currently
supported by Stated's readable Go emitter.

| Example | Demonstrates |
| --- | --- |
| `01-copy.st` | Fresh sequence copying, preserving order and duplicates |
| `02-filter.st` | Filtering with one integer comparison |
| `03-ordered-conjunction.st` | Short-circuiting comparisons in authored order |
| `04-filter-and-double.st` | Filtering followed by checked doubling |
| `05-conjunction-and-double.st` | Ordered conjunction plus checked doubling |
| `06-renamed-inputs.st` | Declaration order and hyphen-to-underscore parameter names |

From the repository root, print the generated Go for any example:

```sh
make stated INPUT=examples/01-copy.st
make stated INPUT=examples/05-conjunction-and-double.st
```

The command prints the input program, a divider, and then its generated Go.

The generated source defines `package generated` and an exported `Compute`
function. These examples intentionally do not use a runtime or executable
wrapper.

Source-defined named projects are covered by:

- [`07-named-functions.st`](07-named-functions.st): two independently callable functions without body markers.
- [`08-forward-calls.st`](08-forward-calls.st): forward calls, sequence result bindings, filtering, and checked doubling.
- [`09-scalar-calls.st`](09-scalar-calls.st): repeated scalar calls with inferred integer results and propagated errors.

See the [named-function guide](../docs/NAMED-FUNCTIONS.md) for the exact call grammar and backend limits.
