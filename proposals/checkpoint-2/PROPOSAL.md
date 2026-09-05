# Checkpoint 2: explicit role composition

Status: proposed, not implemented. Read this file, EXAMPLES.md, ELABORATIONS.md,
then CHECKPOINT-2.md. The existing compiler continues to accept checkpoint 1 only.

## One grammar

Authors declare concepts and application definitions through the same form.
An application definition is simply a definition whose body composes concepts;
there is no separate execution or entry syntax in this proposal.

```ebnf
document = definition, { definition }, EOF ;
definition = "define", name, "accepting", signature, "returning", type, ".",
             "its result is", expression, "." ;
signature = "no roles" | role, { ",", role } ;
role = name, "as", type ;
type = "integer" | "boolean" ;
expression = integer | "true" | "false" | reference | application | conditional ;
reference = "the role", name ;
application = "apply", name, "with", supplies, "end application" ;
supplies = "no roles" | supply, { ";", supply } ;
supply = name, "as", expression ;
conditional = "if", expression, "then", expression,
              "otherwise", expression, "end choice" ;
name = nameword, { nameword } ;
```

Lexing is independent of declared vocabulary. Words are maximal ASCII letter
sequences. Names contain one or more lowercase ASCII words, each excluded from
this complete reserved-word set:

```text
define accepting no roles returning its result is as integer boolean true false
the role apply with end application if then otherwise choice
```

Keywords are exact lowercase words. Uppercase words, digits inside names,
non-ASCII letters, quotes, and other punctuation are invalid. ASCII spaces, tabs,
and newlines separate words interchangeably; names normalize their word
separators to one space. A name consumes consecutive nonreserved lowercase words
until a reserved word or punctuation. Thus a declaration name ends before
“accepting”, a callee before “with”, a role label before “as”, and a reference
before its surrounding delimiter. Unexpected reserved words cause syntax errors;
there is no longest *declared* phrase search. “member status” and “member” can
coexist, but “the role member status” always names the former, even if unresolved.

Punctuation tokens are comma, semicolon, and period. Integers retain checkpoint
1's optional minus and decimal digits, signed 64-bit range, no leading plus;
a digit sequence cannot adjoin a word. The minus here is a literal sign, not an
operator. All examples use unsigned decimal literals and ordinary punctuation.
No comments, pronouns, synonyms, implicit roles, sentence templates, or free text
are accepted. This deliberately restricts checkpoint 1's available name spellings,
not its integer/boolean value semantics. Existing source is not implicitly migrated.

## Resolution and evaluation

Collect every definition signature before checking any body. Concepts have a
global namespace with forward references; duplicate concept names are errors.
Each signature declares an ordered sequence of uniquely named typed roles. A
reference resolves only against the enclosing definition's signature. A supply
label resolves only against the selected callee's signature. These namespaces
are separate: a role and concept may share a spelling. Supplying “membership as
the role membership” uses a callee label on the left and a caller reference on
the right. Entering a nested expression introduces no lexical scope.

A definition's roles are in scope throughout its body, including every nested
application and conditional, and nowhere else. At runtime each invocation has
its own role-value frame lasting through its body evaluation. There are no local
intermediate names, capture, shadowing, binding statements, or let expressions.
A supplied expression evaluates once into a callee parameter slot; multiple
references in the body read that value. Repeating source expressions in two
supplies evaluates them separately. No intermediate binding is needed here.

Every declared role must occur exactly once at a call. **Clauses must appear in
declaration order**; reordering them is rejected, even if their labels are right.
Labels make the meaning explicit rather than changing evaluation order. A missing
role or wrong count is an arity error; a duplicate or unknown label, or an
out-of-order label, is a role-binding error. An incorrectly typed expression is a
type error. Proposed label diagnostics are front-end checks, not runtime features.
For deterministic review behavior: parse first; collect signatures and reject
name duplicates; visit definitions in written order; resolve each call's callee,
then scan labels for unknowns/duplicates, check missing roles, then order, then
check supplied expressions left to right. Check other expressions in child order;
check body result types; finally reject cycles. Report the first error in that
sequence, locating a bad label/expression or a missing-role call's opening “apply”.

Elaboration uses the existing five expression kinds in language/language.go:
integer, boolean, parameter, conditional, call. Role declarations become params;
references become parameter indices; a call's callee becomes its definition index
and its supplies become children in declaration order, which is also written
order. No synthetic helper definition or execution node is necessary.

A literal has its existing type; a reference has its role's type; a call has its
callee's declared result type. A conditional requires a boolean condition and
identical branch types, which determine its result type. Every body must match
its declared result. Check all definitions and both branches, including unused
ones. Reject every call-graph cycle, including unreachable cycles. Nested calls
to the same concept are legal when they do not create definition dependency
cycles: nesting at a call site is not recursion.

The existing interpreter then evaluates each call child once, left to right,
before entering the callee body. A conditional evaluates its condition and only
its selected branch. Consequently a candidate supplied by a nested call is eagerly
computed even if a selector's body later chooses the other candidate. There is
no short-circuit call construct; eligibility receives both boolean arguments
before its conditional body runs. Purity, int64 integers, booleans, and cycle
rejection are unchanged. No collections, arithmetic, comparisons, recursion,
effects, polymorphism, defaults, overloading, or new execution constructs arise.

## Structural parsing argument

Expression starts are disjoint: integer token, true/false, “the”, “apply”, or “if”.
Each reference ends at the first non-nameword. Each application starts at “apply”,
consumes a callee through “with”, then either “no roles” or labeled supplies.
After recursively consuming a whole supplied expression, only a semicolon and
another label, or “end application”, is valid. No trailing semicolon is accepted.
Each conditional consumes exactly three complete expressions, separated by
“then” and “otherwise”, and closed by “end choice”. Nested expressions consume
their own terminators before returning to their parent. Thus the innermost open
form owns its matching terminator; indentation has no significance. A period
ends a header or complete body and cannot substitute for a nested terminator.

Signature alternatives start with reserved “no” or a nameword; comma separates
roles and “returning” ends the signature. The same reserved-word boundary makes
multiword names determinate without knowing any concepts. Repeating a complete
definition through EOF determines the document structure. These rules give an
inductive deterministic parse argument; the examples alone are not proof of
unambiguity. There is no known unresolved syntactic conflict. No parser or formal
machine-checked grammar proof was produced; implementation could still reveal a
specification omission. Human readability of repeated terminators needs review.

## Communication review: application descriptions alone

The two-candidate concept supplies the conditional implementation. The three-way
concept supplies priority and fallback nesting. Eligibility supplies the two-true
truth table; its familiar name contributes no built-in logic. The application
author states the relevant membership, permission, preferences, and candidate
values, associating each with its role rather than repeating those bodies.
EXAMPLES.md's “three candidate example” and “admission example” can be read with
only their callee signatures and documented meanings.

“apply”, repeated “as”, mandatory clause order, and “end application” still feel
like function-call syntax. The gain is a visible role beside every choice, not
free English or the elimination of expression trees. Deep nesting remains wordy.
This pure selection-only language cannot demonstrate domain modeling, algorithms,
resource management, collaboration protocols, or general senior-engineer
communication. This is a concrete test of role-based composition only.
