# Resolved bindings and expected results

These are explanatory typed trees, not another authoring language. They are
manually derived from the proposed source and the existing implementation; no
checkpoint 2 parser or evaluator has been implemented or executed.

Notation: `I(n)` and `B(b)` denote existing integer/boolean nodes and Values;
`Pj` denotes a parameter node with index j and its signature type;
`If(c,t,f)` denotes a conditional with children in that order;
`Call(Dj; ...)` denotes a call with definition index j and listed children.
Every notation form maps directly to `expression.kind`, `index`, `value`, `typ`,
and `children` in language/language.go. Brackets/parentheses here are formal
explanation only. Definition signatures map directly to existing `params` and
`result` fields. Node types follow PROPOSAL.md; all calls below return integer
except calls to D4 and D5, which return boolean.

## Definition identities and lexical bindings

For the main document in its published order:

| Index | Definition | Ordered parameter indices and types | Result |
|---|---|---|---|
| D0 | choose between | P0 condition: boolean; P1 preferred candidate: integer; P2 alternative candidate: integer | integer |
| D1 | two candidate example | none | integer |
| D2 | choose among three | P0 prefer first: boolean; P1 prefer second: boolean; P2 first candidate: integer; P3 second candidate: integer; P4 third candidate: integer | integer |
| D3 | three candidate example | none | integer |
| D4 | eligibility | P0 membership: boolean; P1 permission: boolean | boolean |
| D5 | eligibility example | none | boolean |
| D6 | admission decision | P0 membership: boolean; P1 permission: boolean; P2 admitted candidate: integer; P3 declined candidate: integer | integer |
| D7 | admission example | none | integer |
| D8 | ranked fallback | P0 backup preferred: boolean | integer |
| D9 | fallback example | none | integer |

P indices always refer to the definition containing the tree, not the callee.
The following bindings name every call site and supply in the main document.

## 1. Choosing between two

D0's body references its own P0, P1, P2. D1 binds D0.condition to false,
D0.preferred candidate to 10, and D0.alternative candidate to 20.

```text
D0.body = If(P0, P1, P2)
D1.body = Call(D0; B(false), I(10), I(20))
```

Independent expectation: take the preferred value exactly when the condition is
true; otherwise take the alternative. No comparison of the integers is involved.

| Entry | Condition | Preferred | Alternative | Expected |
|---|---|---|---|---|
| choose between | false | 10 | 20 | 20 |
| choose between | true | 10 | 20 | 10 |
| two candidate example | no inputs | — | — | 20 |

## 2. Choosing among three

D2 outer call binds D0.condition to caller P0, preferred candidate to caller P2,
alternative candidate to the inner call. The inner call binds D0.condition to
caller P1, preferred candidate to caller P3, alternative candidate to caller P4.
Both calls resolve to D0; the inner references do not resolve to D0's parameters.
D3 binds D2.prefer first to false, prefer second to true, first candidate to 10,
second candidate to 20, third candidate to 30.

```text
D2.body = Call(D0; P0, P2, Call(D0; P1, P3, P4))
D3.body = Call(D2; B(false), B(true), I(10), I(20), I(30))
```

Independent expectation: first preference has priority; second preference matters
only to the result when first is false; when neither is true, choose the third.
This describes the returned value, not lazy execution of the nested call.

| Entry | Prefer first | Prefer second | Candidates in role order | Expected |
|---|---|---|---|---|
| choose among three | false | false | 10, 20, 30 | 30 |
| choose among three | false | true | 10, 20, 30 | 20 |
| choose among three | true | false | 10, 20, 30 | 10 |
| choose among three | true | true | 10, 20, 30 | 10 |
| three candidate example | no inputs | — | — | 20 |

For D2, the outer call evaluates P0, P2, then the entire inner call. The inner
call evaluates P1, P3, P4, then D0's conditional; only then does the outer D0 body
run. Even with prefer first true the inner call runs once. This follows from the
existing evaluator's call loop, not from output-table evidence.

## 3. Eligibility

D4's condition is its membership P0; its true branch is its permission P1; its
false branch is a boolean literal. D5 binds D4.membership to true and permission
to false. Neither the name eligibility nor its labels introduce an operation.

```text
D4.body = If(P0, P1, B(false))
D5.body = Call(D4; B(true), B(false))
```

Independent expectation: enumeration of the required “both true” condition:

| Entry | Membership | Permission | Expected |
|---|---|---|---|
| eligibility | false | false | false |
| eligibility | false | true | false |
| eligibility | true | false | false |
| eligibility | true | true | true |
| eligibility example | no inputs | — | false |

## 4. Admission application

D6 binds D0.condition to the eligibility call, preferred candidate to caller P2,
alternative candidate to caller P3. That inner call binds D4.membership to caller
P0 and permission to caller P1. D7 binds D6.membership to true, permission to true,
admitted candidate to 40, declined candidate to 5.

```text
D6.body = Call(D0; Call(D4; P0, P1), P2, P3)
D7.body = Call(D6; B(true), B(true), I(40), I(5))
```

Independent expectation: only the row with both authorizations true receives the
admitted candidate. All other rows receive the declined candidate.

| Entry | Membership | Permission | Admitted | Declined | Expected |
|---|---|---|---|---|---|
| admission decision | false | false | 40 | 5 | 5 |
| admission decision | false | true | 40 | 5 | 5 |
| admission decision | true | false | 40 | 5 | 5 |
| admission decision | true | true | 40 | 5 | 40 |
| admission example | no inputs | — | — | — | 40 |

## 5. Ranked fallback composition

D8 binds D6.membership to true, permission to false, admitted candidate to 90,
declined candidate to a D2 call. That D2 call binds prefer first to false, prefer
second to caller P0, first candidate to 10, second candidate to 20, third candidate
to 30. D9 binds D8.backup preferred to true.

```text
D8.body = Call(D6; B(true), B(false), I(90),
                 Call(D2; B(false), P0, I(10), I(20), I(30)))
D9.body = Call(D8; B(true))
```

Independent expectation: permission is false, so admission selects the ranked
fallback. First preference is false, so backup preferred selects 20 or else 30.

| Entry | Backup preferred | Expected |
|---|---|---|
| ranked fallback | false | 30 |
| ranked fallback | true | 20 |
| fallback example | no inputs | 20 |

## Stress-case elaborations

In the independent renamed document, D0 is coastal backup selection with
P0 signal, P1 primary option, P2 reserve option. D1 is renamed example. Its label
bindings are signal to false, primary option to 10, reserve option to 20.
The bodies are exactly `If(P0,P1,P2)` and
`Call(D0; B(false),I(10),I(20))`. The types and all values are unchanged.

| Entry | Signal | Primary option | Reserve option | Expected |
|---|---|---|---|---|
| coastal backup selection | false | 10 | 20 | 20 |
| coastal backup selection | true | 10 | 20 | 10 |
| renamed example | no inputs | — | — | 20 |

For the reversed main declaration order, every original Dj becomes D(9-j), and
every call target changes by the same mapping. All P indices and child order
remain unchanged. For example, original D2 is now D7 and its body becomes
`Call(D9; P0,P2,Call(D9; P1,P3,P4))`. These index changes are compilation identities,
not semantic changes. All preceding input/output tables apply unchanged; concrete
zero-input expectations are:

| Entry in reversed document | Expected |
|---|---|
| two candidate example | 20 |
| three candidate example | 20 |
| eligibility example | false |
| admission example | 40 |
| fallback example | 20 |

When appended to the original main document, nested condition example is D10
with no parameters. Its zero-role calls bind the empty role sets of D5 and D1.
Its body is `If(Call(D5;), If(B(true),I(1),I(2)), Call(D1;))` of type integer.

| Entry | Input | Expected |
|---|---|---|
| nested condition example | none | 20 |

Independently: eligibility example is false, so take two candidate example's 20;
the inner true-branch conditional is checked but not evaluated. No constructor
beyond the checkpoint 1 five is present in any elaboration.
