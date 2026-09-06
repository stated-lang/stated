# Checkpoint 3 grammar, binding, and representation

This is an executable **front end**, not an algorithm interpreter. It preserves
checkpoint 1 and both historical checkpoint 2 proposals. None of checkpoint 1's
five expression constructors fit traversal, occurrence binding, or local storage,
so the new `engineering` package has its own representation and no dependency on
`language`. All four approved source descriptions are copied verbatim into
`engineering/testdata/*.txt`; `TestFrozenSource` checks them against REVIEW.md.
There are **no wording revisions**.

## Running it

From the repository root:

```sh
go run ./cmd/describe \
  -source engineering/testdata/incremental.txt \
  -context engineering/testdata/single.context.json \
  -vocabulary engineering/testdata/vocabulary.json \
  -profile engineering/testdata/profile.json
```

Use `pairwise.txt` with `single.context.json`, and `shared-hash.txt` or
`shared-linear.txt` with `two.context.json`. The extra `incremental-linear.txt`
uses the single context; `membership.txt` uses `membership.context.json`.

Success is indented deterministic composition JSON on stdout, exit 0. Errors are
one JSON diagnostic on stderr, exit 1, with no composition output. Diagnostics
include category, message, source span or metadata path, and applicable reference
candidates. The CLI reads four files; there is no module/declaration language.
No input values are supplied, computed, modified, or stored by the front end.

## Grammar versus vocabulary

The grammar recognizes relationships. The manifest assigns technical phrases to
sealed categories and typed participant frames. For example, the grammar connects
a construction, `from`, and an input; the manifest says that `building` is a
construction with source/store participants. `hash set` is a storage term; the
profile selects its realization. Similarly, the grammar supplies two occurrences
to a comparison, while the manifest maps `comparing` to exact integer equality.
The property term `duplicates` never selects a strategy body.

`metadata.go` seals category/operation/frame combinations. A vocabulary entry has
an ID, canonical term, admitted forms, category, typed participants, operation ID,
and explanatory definition. Reference entries additionally declare `maintained`
or `completed` scope. No entry can install code, a parser callback, or an arbitrary
sentence template. The operation IDs and frames are normative semantic contracts;
definition prose documents them and is not interpreted as new executable meaning.
Changing equality's behavior requires a new supported operation, not merely editing
its prose. Fresh technical spellings of supported concepts require metadata only.

All technical surface terms are in `vocabulary.json`, including element/value
nouns, membership phrases, comparison phrases, and store references. Grammatical
words such as `by`, `from`, `then`, `each`, `later`, `otherwise`, and the pronoun
`it` belong to parser machinery. Default values and realization policy identities
belong to `profile.json`. This boundary is deliberately narrower than unrestricted
English, but it is not a set of complete algorithm productions.

## Controlled constructions

The following notation documents the implemented parser. Uppercase identifiers
are manifest categories or context references, not application-source keywords.
Square brackets indicate optional syntax; repetition is written with braces.
Multiword quoted phrases mean word sequences with interchangeable whitespace.

```text
Document = Header "by" Activity {", then" Activity} "."
           ["Stop" StopTail "."] EOF
Header = "Check for" OUTCOME_UNARY "in" INPUT
       | "Determine whether" INPUT "and" INPUT OUTCOME_BINARY
       | "Determine whether" INPUT_GROUP OUTCOME_BINARY
       | "Determine whether" INPUT MEMBERSHIP_RELATION INPUT
Activity = PairTraversal | Construction | Traversal
PairTraversal = COMPARISON "each" OCCURRENCE "with every later" OCCURRENCE
Construction = BUILD "a" STORAGE "from" INPUT [Order]
             | COLLECT INPUT "'s" VALUES [Order]
Traversal = TRAVERSAL (INPUT [Order] | "from first to last")
            ["and keeping previously encountered" VALUES "in a" STORAGE]
            ["and stopping" StopTail | "for" Test ["using" LOOKUP]]
Order = "from first to last" | "in encounter order"
Test = MEMBERSHIP_NOUN "in" STORE_REFERENCE
     | "a" VALUE EQUALITY_RELATION INPUT
StopTail = "at the first" PAIR_MATCH
         | "at the first" VALUE_MATCH
         | "at the first" VALUE "that" MEMBERSHIP_RELATION STORE_REFERENCE
         | "when the current" VALUE PRESENT
           ["; otherwise" UPDATE "it to" STORE_REFERENCE]
```

BUILD and COLLECT are the two sealed operations in the construction category;
they differ by whether storage is stated or collection itself selects a sequence.
The same construction parser can precede any supported witness traversal. The
same traversal parser accepts all admitted traversal verbs; it does not dispatch
on scanning versus searching or on the requested outcome.

Only completed builds may precede the final witness traversal. A check must have
a final test and stopping rule. A build is exhaustive and cannot have a stopping
rule. Maintaining previous values requires a false-path update. An independent
stopping sentence attaches to the final traversal in the preceding sentence;
inline stopping already fills that slot, so a second stop is rejected. A new stop
condition cannot overwrite a previously supplied test; a matching-value reference
can refer to that test. Unsupported clauses or trailing text are always errors.
These restrictions bound composition; they do not recognize whole examples.

The lexer admits ASCII words, whitespace, period, comma, semicolon, and apostrophe.
Words are case-insensitive; spans preserve original byte positions. There is no
stemming, inferred synonym, comment, quotation syntax, or punctuation repair.
Possessive `'s` is grammatical syntax; it does not alter the context input name.
Context and vocabulary forms contain words only; punctuation belongs to grammar.
Terms are matched only in the required category. Prefix-overlapping forms within
a category or shared choice position are rejected in metadata, rather than
resolved by longest-phrase familiarity. Context references must have exactly one
matching declared form; prefix ambiguity is diagnosed with candidates. The parser
consumes every token. This is a structural deterministic parsing design, not a
claim about English generally.

## Scope and typing

Context inputs are declarations identified by stable IDs and admitted reference
forms. `the two sequences` is an explicitly declared group of two input IDs, not
inferred English. Input types distinguish finite `sequence<int64>` from scalar
`int64`; recognized boolean types produce local incompatibility errors when used
in these integer frames. Unsupported type names are metadata errors. Each input
sequence is read-only and stable, including when two inputs alias the same data.

* `each element` introduces an earlier occurrence, carrying its source position
  and integer value. `every later element` introduces a second occurrence of that
  same source with a strictly greater position. Their references are not values
  selected by type alone. Traversal nests earlier positions outside later ones.
* A single-source traversal introduces one current occurrence. `current value`
  means its integer projection. The pair scope has two occurrences and rejects a
  singular current-value reference. A nested membership traversal has its own
  occurrence and cannot capture or replace the caller's current occurrence.
* A maintained store is introduced before its owning traversal and visible to its
  test and otherwise-update. `is already present` uses this scope only. `the set`
  and `the sequence` are vocabulary references to that maintained scope.
* A completed build exports its store only to later activities in the same phase
  sequence. `that set` and `the collected sequence` select this completed scope.
  If two eligible builds exist, neither proximity nor compatible type picks one:
  resolution fails and lists both source declarations. The type filter is applied
  **after** selecting the eligible scope. A maintained store cannot satisfy a
  completed-store reference, even if it has exactly the expected type.
* `it` is available only in the otherwise-update linked to the current membership
  condition. It denotes that condition's current value. The update must target
  the same maintained store that was tested; it cannot mutate a completed build
  or an input. There is no general pronoun search or local variable syntax.
* An equal-pair or matching-value stop targets the enclosing `check`. Membership
  has a distinct search ID; its success terminates only that membership search,
  producing the boolean tested by the enclosing branch.

Implicit traversal sources are available only when the outcome has exactly one
sequence participant. Explicit source references otherwise supply participants.
Zero/multiple input or store candidates are errors, with declaration locations
where available. Type checking follows the manifest frames before constructing
nodes. It does not prove arbitrary strategies satisfy their requested properties;
outcome and strategy remain separately inspectable.

## Typed composition contracts

`model.go` exposes a closed tagged union built by the resolver. It is an output
artifact, not another source format or an executable API for arbitrary graphs.

| Node | Contract and meaningful fields |
|---|---|
| `search` | Boolean result; ID is a stopping scope. Success true, exhaustion false; body items specify strategy. |
| `sequence` | Unit activity; ordered items complete before the next starts. Source `then` spans and the no-interleaving convention are retained. |
| `traverse` | Unit activity; source is a typed sequence/store reference, binder is an occurrence, order is increasing position. Optional relative constraint refers to the earlier binder. Items finish before advancement; empty traversal performs no activity. |
| `create_store` | Unit activity introducing a typed private store with empty initialization, selected storage/lookup, update policy, and lifetime through the enclosing check's return. |
| `insert` | Unit activity; typed integer value and store reference. Synchronous before advancement, with the store's selected insertion policy. |
| `equality` | Boolean test of two int64 references/projections; exact equality. |
| `membership` | Boolean abstract membership plus selected lookup realization, its own success/exhaustion scope and target, value, and store. Linear realization expands into traversal/equality/local stopping; hash realization is visibly deferred. |
| `branch` | Unit activity; boolean test completes first. Only `then` or `else` runs. Missing `else` means continue without update. |
| `stop` | Unit control action carrying true to its named boolean search scope; abandons remaining work in that scope. |

No node denotes a duplicate detector or a shared-value implementation. The outcome
contains a property ID and typed input participants; body nodes contain strategy.
Empty-input behavior is represented by exhaustive sequencing, no activity for
empty traversals, and false on search exhaustion. In particular, an empty second
input does not skip a preceding build, and an empty first input does not skip the
second traversal. No runtime shortcut is implemented or implied.

## Provenance and policies

Every source origin has a half-open byte span, plus 1-based line and byte column
at its start. Metadata origins use stable identity paths: vocabulary term ID,
context input ID, or profile/default/policy identity. Output records vocabulary
and profile identities. Explicit source choices, vocabulary-defined commitments,
and profile defaults are distinct origins; context origins identify input types.
A node may have several origins: e.g. a written storage phrase and its vocabulary
meaning. Selected policy snapshots include **all** their choices with a profile
origin, rather than silently relying on the current manifest later.

The review profile selects `fixed-chained-integer-hash-set` for abstract set
storage: 256 buckets, unsigned two's-complement remainder hashing, separate chains,
head-to-tail equality search stopping at equality/exhaustion, append-absent/no-op-
present insertion, no resizing, and no seed. Equality is exact int64. Hashing,
allocation, and storage are not executed. Its full operational body, compositional
construction, layout, and backend realization remain explicitly deferred.

Collected sequences append every occurrence and use first-to-last linear equality
search. Physical storage and backend realization remain deferred. Profile defaults
also account for implicit traversal/pair order, phase completion, private store
lifetime, input preservation, and sufficient resources. Each used default is
emitted with its origin; an explicit encounter-order or linear-search phrase has
a source origin. An explicit lookup incompatible with the storage policy fails.

## Evidence and boundary review

`engineering_test.go` contains hand-written structural assertions, not expected
outputs generated by the parser. It checks distinct pair positions and order,
whole-check stopping, membership-before-insertion, false-path-only updates,
completed build/search phases, reuse of the built store, distinct nested stopping
scopes, storage/lookup substitution, and empty-input contracts. CLI tests verify
JSON success/error channels. Additional checks cover provenance, unchanged source,
metadata sealing, truncation, and rejection of a condition that would discard an
earlier test. These tests validate represented meaning, not runtime behavior.

Public generalization checks:

1. `TestVocabularyOnlyExtension` adds an `integer tracker` storage entry to the
   vocabulary data, copying the set participant frame and operation, and uses the
   fresh spelling in the shared-value source. Expected phases and policy remain
   independently asserted; production code is unchanged.
2. `TestRenameInputs` changes both IDs and phrases to incoming/archived records in
   context and source, asserting the renamed references and unchanged phase shape.
3. `incremental-linear.txt` maintains a collected sequence and uses `the sequence`
   for its update. Existing traversal, membership, and otherwise rules handle it.
4. `membership.txt` searches an input for equality with a scalar candidate using
   the same occurrence binding and witness stopping, without any store build.
5. `TestProfileOnlyPolicyChange` selects a separately named 512-bucket chained-set
   policy. Policy identity and snapshot change; hand-written phase/order/source
   assertions stay the same.

These are public examples of reuse, not independent proof against hardcoding.
Review of parser and resolver dispatch found only grammatical/category/operation
choices, references, and profile selections. They do not read fixture files,
inspect paths/titles, compare complete descriptions, hash descriptions, or select
prewritten graphs. The production CLI uses paths only to read its four inputs.
Technical semantic operation names in the resolver are legitimate sealed contracts;
a blanket ban on technical words would not establish this boundary.
