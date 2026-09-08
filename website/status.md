---
title: Stated status
description: Current support, limitations, evidence, and known issues for the maintained release candidate.
---

# Status

Stated is a proof-of-concept v0.1 release candidate. Its maintained public surface is the package under `release/`, not the historical checkpoint sequence.

The language is intentionally bounded: it is not arbitrary English, a general-purpose language, recursive DFS, an optimizing compiler, or a guarantee that an LLM will author valid programs. The compiler is deterministic and does not call an LLM.

## Established evidence

The maintained acceptance command covers ten release examples through the interpreter and standalone generated Go, plus four separately counted repair regressions. It checks ordinary and boundary inputs, reached and skipped failures, exact and one-below budgets, duplicate keys, and engine parity for the named combinations. Repository unit tests cover grammar, metadata, execution, ownership, backend lowering, commands, and original-language behavior.

Evidence is combination-specific. It does not establish every composition of supported parts, generated tracing, executable hash/set policy, recursive definitions, arbitrary types or literals, arbitrary grouping, sorting, graph validation, shortest paths, recursive DFS, concurrency, caching, optimization, or general-purpose completeness.

## Known parser issue

The malformed Boolean form `A and B, C` is still accepted even though documented comma lists require a final connector. The website’s diagnostic fixture reproduces that behavior during verification. Lessons and positive examples use only valid two-item or final-connector forms. This documentation milestone does not change the compiler.

## Deployment status

Deployment cannot be enabled from this checkout alone because `git remote -v` reports no remote, so no owner, repository name, public URL, or publishing access can be verified. The included Pages workflow derives the repository subpath from GitHub’s event data and deploys only from `main` or a manual run. Publication still requires a real GitHub remote and the repository Pages source setting **GitHub Actions**.
