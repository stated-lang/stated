# Checkpoint 2 replacement: engineering descriptions

## 1. Application descriptions

**Pairwise duplicate check**

> Check for duplicates in the input sequence by comparing each element with every later element. Stop at the first equal pair.

**Incremental duplicate check**

> Check for duplicates in the input sequence by scanning from first to last and keeping previously encountered values in a hash set. Stop when the current value is already present; otherwise add it to the set.

**Shared-value check**

> Determine whether the first sequence and the second sequence share a value by building a hash set from the first sequence, then searching the second sequence in encounter order and stopping at the first value that belongs to that set.

Shared assumptions: inputs are finite sequences of signed 64-bit integers; each
check returns a boolean and preserves its inputs. The first two checks have one
input; the third has two inputs designated first and second. Inputs remain stable
during a check. Internal auxiliary storage is private to that check.

## 2. Shared concept definitions

Only the following vocabulary and conventions are needed, including the variation
in part 5. These are semantic commitments, not implemented compiler operations.

**Witness check and stopping.** Participants: a finite ordered search domain, a
boolean test of each candidate, and a boolean result. A duplicate witness is two
distinct positions in one input holding equal integers; a shared-value witness is
a value occurring in both inputs. These properties specify outcomes, not search
strategies. Return true immediately upon the first witness; return false on
exhaustion without one. Stopping cancels remaining work in that search, including
pending accumulation for its current candidate. A nested membership search stops
only itself; its boolean result can trigger the enclosing check's stopping rule.
Dependencies: traversal and the selected comparison or membership test.

**Ordered traversal and later-position pairs.** Participants: a sequence, its
positions and integer values, and a per-position activity. Encounter order means
increasing position from the first through the last, visiting each occurrence
once unless stopped. Empty traversal performs no activity. “Each element with
every later element” selects nested traversal: hold an earlier position while
visiting all strictly greater positions in increasing order, then advance the
earlier position. Thus positions one/two precede one/three, which precedes
two/three; no self-pair or reversed pair occurs. Equal values at distinct positions
remain distinct occurrences. Dependencies: the finite-sequence assumption;
stopping can truncate either traversal.

**Integer equality.** Participants: two signed 64-bit values; result: boolean.
Equality means exactly the same mathematical integer, without coercion, overflow,
approximation, or identity comparison. One comparison determines each candidate
pair's test. Dependencies: the shared integer domain.

**Membership and storage abstraction.** Participants: an integer and a finite
integer store; result: boolean. Membership is true exactly when an equal value
is stored. A mathematical set retains unique values without a meaningful encounter
order; a collected sequence retains occurrences in encounter order, including
duplicates. Neither abstraction alone selects a lookup implementation.
Dependencies: equality and the chosen storage policy below.

**Hash-set policy.** Participants: a private integer-set handle, an integer key,
and a boolean membership result. Its interface provides creation of an empty set,
read-only membership, and insertion; insertion changes the set to include the key
and otherwise has no result. Reinsertion is a no-op. No deletion or enumeration
is used. Select a table of 256 buckets with separate collision chains, initially
empty. Interpret the integer's 64-bit two's-complement pattern as unsigned and
take its remainder modulo 256 for the bucket. For membership and insertion, search only that chain from head
to tail, stopping at first integer equality or exhaustion; append an absent key
at the tail on insertion. Present-key
insertion leaves the chain unchanged. There is no resizing or randomized seed.
This intentionally simple shared policy fixes collision and update behavior;
it promises no workload-independent constant-time lookup. Dependencies: set
membership, equality, and ordered chain traversal. Its complete operational body,
compositional construction, memory layout, and backend realization are deferred;
this study has not constructed a hash set from lower-level definitions.

**Collected-sequence policy and linear membership.** Participants: a private
sequence store and integer values. Start empty; append each collected occurrence
at the end, retaining duplicates. Membership compares the candidate with stored
values from first to last, returning true at the first equality and false at
exhaustion. Membership never changes the store. Dependencies: sequence storage,
traversal, equality, and witness-check stopping. This policy is used only in part 5.

**Accumulation and building.** Participants: a source traversal, its current
integer, and a private store under the selected policy. “Keeping previously
encountered values” creates an empty store before traversal; each step tests the
current value against the store before any update. “Otherwise add” performs one
insertion only after a false test, before advancing. “Building from” or “collecting
from” creates an empty store and accumulates every source occurrence in encounter
order without an early exit. Hash-set insertion absorbs repeated values;
sequence collection retains them. Dependencies: traversal and storage policy.

**Sequencing and lifetime convention.** Participants: ordered activities and any
store they share. “Then” requires the first activity to finish before the next
starts; no interleaving or parallelism. A maintained store persists across the
associated traversal; a built store persists into the subsequent search, which
reads it without updates. Release auxiliary storage when the enclosing check
returns. Dependencies: accumulation and stopping. Input preservation requires
auxiliary storage rather than input reuse that mutates the source.

## 3. Composition account

**Pairwise, sentence one.** “Input sequence” supplies the traversal source.
“Each element” binds the current earlier occurrence; “every later element” binds
the current later occurrence relative to that same position, under the
later-position-pairs convention. “Comparing” supplies their integer values to
equality. “Duplicates” supplies the witness property, not a hidden implementation.
**Sentence two** attaches stopping to that pair traversal: “equal pair” refers to
the current comparison, and “first” follows the declared pair order. A match ends
the whole check, not just the current inner traversal.

**Incremental, sentence one.** “Input sequence” supplies ordered traversal; “first
to last” confirms encounter order. “Keeping previously encountered values” selects
accumulation and gives the hash set its private, traversal-long lifetime. Before
each step it represents exactly the values at earlier positions. **Sentence two**
uses “current value” for this traversal's current integer; “already present” means
membership in that maintained set before insertion. “It” refers to that same
integer and “the set” to the sole maintained store. The semicolon's “otherwise”
links false membership to insertion, excluding insertion on the stopping path.
This is a condition with two consequences, not a second independent search.

**Shared-value, single sentence.** “First sequence” supplies the building source;
“a hash set” selects the same storage and accumulation policies as the incremental
check. “Then” completes the build before traversal of “the second sequence”.
“That set” refers to the completed build's store. “First value” binds the current
second-sequence occurrence, ordered by the explicit encounter-order phrase.
“Belongs” uses membership; a true test supplies the shared-value witness and stops
the enclosing search. Nothing here requires an intersection operation.

Shared relationships are traversal over a source, comparison between bound
occurrences, a store maintained during traversal, sequential activities sharing
a store, and a condition controlling continuation or termination. “By” selects
the means of an outcome-oriented check; “with” connects comparison participants;
“otherwise” joins mutually exclusive consequences. These are candidates for
future grammar, not algorithm-specific sentence templates.

For these specimens, a reference must have exactly one compatible antecedent
in its enclosing activity or an explicitly linked preceding activity. Pair
traversal explicitly distinguishes earlier and later occurrences; a singular
“current value” denotes the active single-source traversal's integer. No
nearest-word guessing is allowed. Multiple compatible stores or traversal values
would require an explicit distinguishing name. General reference syntax and
acceptance rules beyond these specimens remain undesigned.

## 4. Omission audit

Classification: **C** fixed by a declared concept; **S** fixed by a shared
convention; **F** deliberately outside promised implementation fidelity;
**U** unresolved.

| Decision absent or incomplete in application text | Pairwise check | Incremental check | Shared-value check |
|---|---|---|---|
| Traversal order | C: earlier position outermost, later position innermost | C: one occurrence per step, first to last | C: each phase first to last |
| Pairs and comparison order | C: strictly later pairs, ordered by earlier then later position | S: membership examines only the key's bucket chain, head to tail | S: same bucket-chain policy against the completed set |
| Equality | C: exact integer equality | C: same equality for membership and insertion | C: same equality throughout |
| Empty input | C: no pairs, false; also false for a singleton | C: no steps, false | C: either input empty gives false; an empty first input does not skip the declared second traversal |
| True, false, and stopping | C: true on first equal pair; false after all pairs | C: true on present value before update; false after traversal | C: true on first matching second occurrence; false after search |
| Set initialization and updates | C: no accumulation selected | C: fresh empty set; insert only after false membership | C: fresh empty set; insert every first-sequence occurrence; search is read-only |
| Hash representation and collisions | Not used | S: fixed bucket and chain policy | S: identical policy |
| Build/search phase boundary | Not used | C: membership precedes update within each step | S: build completes before search, even when second input is empty |
| Storage lifetime and input preservation | S: stable, unchanged input | S: private store until return; input unchanged | S: private store spans both phases; inputs unchanged |

The strategy differences are commitments: pairwise checks visit positional pairs;
incremental membership sees only preceding values; the shared-value check builds
from the entire first input before searching. They are not interchangeable merely
because some results agree.

**F, all cases:** instruction selection, physical allocation, resource exhaustion,
backend layout, and timing are outside fidelity; successful execution assumes
sufficient resources. Hash-set operations have the declared interface and policies,
but their complete operational body is deliberately deferred. **U:** no unresolved
choice is known at this stated semantic/policy level for these specimens. That is
not a claim of a completed operational implementation or a general deterministic
language.

## 5. Composition stress check

> Determine whether the two sequences share a value by collecting the first sequence's values in encounter order, then checking the second sequence in encounter order for membership in the collected sequence using linear search. Stop at the first matching value.

The storage choice changes from a hash set to a collected sequence; membership
changes from bucket-chain lookup to linear search. Collection retains duplicates
and their order. Each second-sequence candidate now compares against collected
values from first to last until equality or exhaustion, including repeated values.
Inner success ends that membership search; the following stopping sentence makes
it end the overall check too.

Traversal, equality, accumulation, build-before-search sequencing, references to
the completed store, private lifetime, input preservation, and boolean witness
termination remain unchanged. Only the selected storage/membership policy changes;
the same composition relationships account for the revision without a sentence
rule dedicated to this whole algorithm. No variation is implemented.

Quality gate: read alone, these descriptions plausibly resemble instructions to
an engineer who shares the vocabulary. Separately, every stated strategy and
ordering commitment has an account above. The pair-order and hash policies carry
real omitted detail and deserve human scrutiny. This judgment is not evidence
from brevity, symbol removal, or manual translation. Status: **READY FOR HUMAN
REVIEW**, not approved. Checkpoint 1 remains provisional infrastructure; its limits
have not constrained these specimens. This study claims neither general-purpose
completeness nor a finished language.
