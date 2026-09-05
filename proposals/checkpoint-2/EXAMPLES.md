# Complete examples

The five numbered sections together form one complete document: concatenate their
source blocks in order. Every dependency is declared here; no checkpoint 1 source
or built-in concept is required. Each section includes its new concept/application
declarations in full. Input/output tables and resolved bindings are in
ELABORATIONS.md. These are proposed source, not input to the existing CLI.

## 1. Two integer candidates

```text
define choose between accepting condition as boolean, preferred candidate as integer, alternative candidate as integer returning integer.
its result is if the role condition then the role preferred candidate otherwise the role alternative candidate end choice.

define two candidate example accepting no roles returning integer.
its result is apply choose between with
  condition as false;
  preferred candidate as 10;
  alternative candidate as 20
end application.
```

## 2. Three candidates, two preferences

```text
define choose among three accepting prefer first as boolean, prefer second as boolean, first candidate as integer, second candidate as integer, third candidate as integer returning integer.
its result is apply choose between with
  condition as the role prefer first;
  preferred candidate as the role first candidate;
  alternative candidate as apply choose between with
    condition as the role prefer second;
    preferred candidate as the role second candidate;
    alternative candidate as the role third candidate
  end application
end application.

define three candidate example accepting no roles returning integer.
its result is apply choose among three with
  prefer first as false;
  prefer second as true;
  first candidate as 10;
  second candidate as 20;
  third candidate as 30
end application.
```

## 3. Eligibility

```text
define eligibility accepting membership as boolean, permission as boolean returning boolean.
its result is if the role membership then the role permission otherwise false end choice.

define eligibility example accepting no roles returning boolean.
its result is apply eligibility with
  membership as true;
  permission as false
end application.
```

## 4. Eligibility decides between integers

```text
define admission decision accepting membership as boolean, permission as boolean, admitted candidate as integer, declined candidate as integer returning integer.
its result is apply choose between with
  condition as apply eligibility with
    membership as the role membership;
    permission as the role permission
  end application;
  preferred candidate as the role admitted candidate;
  alternative candidate as the role declined candidate
end application.

define admission example accepting no roles returning integer.
its result is apply admission decision with
  membership as true;
  permission as true;
  admitted candidate as 40;
  declined candidate as 5
end application.
```

## 5. Reuse a ranked fallback in an admission decision

```text
define ranked fallback accepting backup preferred as boolean returning integer.
its result is apply admission decision with
  membership as true;
  permission as false;
  admitted candidate as 90;
  declined candidate as apply choose among three with
    prefer first as false;
    prefer second as the role backup preferred;
    first candidate as 10;
    second candidate as 20;
    third candidate as 30
  end application
end application.

define fallback example accepting no roles returning integer.
its result is apply ranked fallback with
  backup preferred as true
end application.
```

## Vocabulary and ordering stress cases

**Consistent renaming and a new multiword concept.** This independent complete
document renames choose between to coastal backup selection, condition to signal,
preferred candidate to primary option, and alternative candidate to reserve
option. Both reference occurrences and call labels change with their declarations.
The new multiword name has no grammar production or built-in interpretation.

```text
define coastal backup selection accepting signal as boolean, primary option as integer, reserve option as integer returning integer.
its result is if the role signal then the role primary option otherwise the role reserve option end choice.

define renamed example accepting no roles returning integer.
its result is apply coastal backup selection with
  signal as false;
  primary option as 10;
  reserve option as 20
end application.
```

**Declaration order.** A second accepted document consists of the exact ten main
declarations above in this order: fallback example, ranked fallback, admission
example, admission decision, eligibility example, eligibility, three candidate
example, choose among three, two candidate example, choose between. No source
inside a declaration changes. Collecting global signatures before bodies resolves
all forward calls; only numeric definition indices change. This is an exact
permutation recipe, not a new source convention. Role order inside each signature
and call remains unchanged.

**Same-concept nesting.** Example 2 explicitly nests choose between inside choose
between. Both call labels resolve to that same global definition; all five role
references still resolve in choose among three. The dependency is choose among
three to choose between, not choose between to itself.

**Conditional nesting and zero-role calls.** Append this complete declaration to
the main document to exercise both delimiters and the zero-supply alternative:

```text
define nested condition example accepting no roles returning integer.
its result is if apply eligibility example with no roles end application then
  if true then 1 otherwise 2 end choice
otherwise apply two candidate example with no roles end application
end choice.
```

## Rejected descriptions

Each block is a complete additional declaration checked separately alongside the
five-section main document. Rejections follow the general grammar/checking rules;
none are spelling-based concept exceptions. No block is appended to an accepted
program in the deliverables.

### Missing role

```text
define missing supply example accepting no roles returning boolean.
its result is apply eligibility with membership as true end application.
```

Arity: permission is missing; there is no default.

### Duplicate role

```text
define duplicate supply example accepting no roles returning boolean.
its result is apply eligibility with
  membership as true;
  membership as false;
  permission as true
end application.
```

Role binding: the second membership label duplicates the first.

### Unknown role

```text
define unknown supply example accepting no roles returning boolean.
its result is apply eligibility with
  membership as true;
  clearance as true
end application.
```

Role binding: clearance is not declared by eligibility. Label scanning reports
this before reporting the missing permission role.

### Incorrect role type

```text
define wrong type example accepting no roles returning boolean.
its result is apply eligibility with
  membership as 1;
  permission as true
end application.
```

Type: membership requires boolean; integer 1 is not implicitly converted.

### Unresolved reference

```text
define unresolved reference example accepting no roles returning boolean.
its result is apply eligibility with
  membership as the role member status;
  permission as true
end application.
```

Unknown parameter: member status is not in the enclosing definition's signature.
The parser does not shorten it to member or search caller/callee scopes.

### Missing nested terminator

```text
define broken nesting accepting no roles returning integer.
its result is apply choose between with
  condition as apply eligibility with
    membership as true;
    permission as true;
  preferred candidate as 10;
  alternative candidate as 20
end application.
```

Syntax: the only end application closes eligibility. The outer application
still needs its own terminator before the period. Indentation cannot close the
inner call; its apparent outer labels are parsed as inner supplies. Parsing
fails before their unknown-role checks can run.

### Unresolved concept

```text
define unknown concept example accepting no roles returning boolean.
its result is apply entitlement with no roles end application.
```

Unknown definition: entitlement has no global declaration.

### Reordered clauses

```text
define reordered example accepting no roles returning boolean.
its result is apply eligibility with
  permission as true;
  membership as false
end application.
```

Role binding: complete unique known labels are not in declaration order.

### Ambiguous-looking conditional

```text
define incomplete conditional accepting no roles returning integer.
its result is if true then if false then 1 otherwise 2 otherwise 3 end choice.
```

Syntax: the inner conditional requires end choice after 2; the second otherwise
cannot close it implicitly. There is no dangling-otherwise convention.
