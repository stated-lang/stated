# Support matrix

For source-declared named projects through the public `stated` CLI, see the
[named-function guide](../../docs/NAMED-FUNCTIONS.md). The context-based
`describe` workflow and single-composition backend below remain separate.

Support is not transitive: an accepted phrase, executable operation, and
backend-supported node can still form an unsupported combination. `Compile`,
`Execute`, `CompileGo`, and the release corpus are separate boundaries.

| Area | Accepted by language | Interpreter | Go backend | Release corpus |
| --- | --- | --- | --- | --- |
| `int64`, boolean internal results | Yes | Yes | Yes | `int64` results; boolean exercised internally |
| `pair<int64,int64>` | Bounded construction/projection/state/input | Yes | Yes | lower-bound state |
| `sequence<int64>` | Inputs, concepts, construction, storage, results | Yes | Yes | Extensive |
| `sequence<sequence<int64>>` | Read-only input and row selection only | Yes | Yes | graph adjacency |
| Preparations | Scalar and compatible sequence concepts; constructed sequence | Yes | Yes when lowered tree is supported | lower-bound and library bodies |
| Traversal and ordered conjunction | Fixed encounter-order forms with short circuit | Yes | Yes, structured guarded lowering | selection, sum, distinct, repair Task 1 |
| Accumulation | Bounded scalar/pair frames | Yes | Yes | summation and lower-bound |
| Repetition | Bounded state-transition frames and one control policy | Yes | Yes | lower-bound |
| Parameterized scalar lower-bound | Scalar parameter plus sequence expression | Yes, source-defined whole search | Yes, statically inlined | frozen Task 4 repair regression |
| Worklists | FIFO/LIFO, optional linear admission, optional exact target stop; natural prepared-seed phrase | Yes | Yes | FIFO, LIFO, target stop, prepared-seed regression |
| Tabulation | Append-only `int64` table with supported recurrence frames | Yes | Yes | Fibonacci, nonadjacent optimum |
| Ordinary source definitions | Acyclic typed bodies with listed formal types | Yes, fresh activation | Statically inlined/lowered | all library-backed examples |
| Sequence ownership | Read-only borrowing internally; copy on public return | Yes | Yes | all sequence results |
| Runtime trace | `-trace` flag accepted for interpreter execution | Yes | No | Not compared by release runner |
| Deferred set/hash policy | Metadata accepted | Execution preflight rejects | Backend preflight rejects | Excluded |

## Go backend detail

The backend accepts root results `int64`, `boolean`, `pair<int64,int64>`, and
`sequence<int64>` and runtime inputs `int64`, `pair<int64,int64>`,
`sequence<int64>`, and `sequence<sequence<int64>>`. It statically lowers the
resolved tree forms used for value scopes, bindings, ordered sequences,
ordinary definitions, traversal, repetition, search/linear membership, private
sequence stores, FIFO/LIFO worklists, scalar and pair accumulators, integer
literals/references, checked add/subtract/divide, indexed and row reads, length,
sequence return, exact equality/greater-than, branches, targeted exits, boolean
references, pair construction/projection, and boolean negation.
Ordered conjunction is emitted as guarded Go control: each later operand is
inside the true branch of its predecessor, rather than being eagerly evaluated
before a Go `&&` expression.

Before emission it inspects the whole resolved tree. Deferred realizations,
graphs rather than trees, unsupported contracts, unbound or mismatched
references, inactive control targets, unknown node kinds, and unsupported input
or result types fail with `backend_unsupported`; it does not emit a partial
program. Generated code contains its runtime input decoder and diagnostic logic
and imports no repository package. Its standard-library token pass rejects
duplicate object keys before decoding into a map; JSON escapes are decoded by
the token reader, so escaped-equivalent key spellings collide. Input failures
use the interpreter's `runtime_input` category and relevant message text, exit
nonzero, and emit no stdout; the runner does not claim byte-identical JSON
diagnostic formatting.

## Acceptance coverage

`go run ./release/acceptance` preserves and covers exactly these ten original
maintained descriptions:

1. threshold selection;
2. checked scalar doubling after filtering;
3. checked summation;
4. stable distinct collection with linear lookup;
5. binary lower-bound;
6. FIFO graph processing with admission;
7. LIFO graph processing with admission;
8. FIFO target stopping before expansion;
9. Fibonacci tabulation;
10. nonadjacent optimum.

Every entry has a boundary case. The runner also reaches checked overflow and
row bounds failures, proves a dangerous transformation is skipped when its
condition rejects the occurrence, and tests exact and one-below semantic step
budgets. Each generated program is built once and reused for its cases.

The same command separately reports four repair-regression descriptions and
their check count: frozen Task 1, its three-condition form, frozen Task 4, and
the natural prepared-seed worklist form. These cover both engines, exact and
one-below budgets for Tasks 1 and 4, duplicate runtime-input keys (including
escaped-equivalent spellings), reached-versus-skipped failure, and independent
expected results. They are implementation regressions, not a relabeling or
rerun of the failed independent authoring trial.

## Important exclusions

- generated tracing or trace equivalence;
- executable hash/set storage in the maintained profile;
- broader generic types, maps, strings, floats, arbitrary products, nested
  generic sequences, writable nested sequences, or sequences of pairs;
- recursive ordinary definitions or a module/package dependency system;
- arbitrary condition nesting, arbitrary literals, general loops, or free-form
  English;
- sorting, graph validation, shortest paths, recursive DFS semantics,
  concurrency, caching, optimization, or performance claims;
- general-purpose language completeness and any algorithm not listed above.

The corpus proves only its named combinations. In particular, LIFO plus
admission-time discovery does not establish recursive DFS behavior, and the
presence of arithmetic, pairs, repetition, and tabulation separately does not
make every combination of them available.
The regression set adds only its named compositions; listing conjunction,
copying, doubling, and lower-bound separately does not claim coverage of every
composition of those operations.
