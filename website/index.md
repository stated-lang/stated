---
layout: doc
title: Stated — deterministic controlled English
description: Learn Stated from a first numeric program through verified collections, search, worklists, and tabulation.
sidebar: false
aside: false
---

<div class="hero-grid">
  <div>
    <div class="eyebrow">Controlled English · deterministic execution</div>
    <h1>Say what the program means. Then prove it runs.</h1>
    <p class="hero-lede">Stated compiles a deliberately bounded form of English into an inspected computation and a standalone Go program. An LLM may author the prose; the compiler—not the LLM—validates and implements it.</p>
    <div class="hero-actions">
      <a href="./learn/01-first-program">Start learning</a>
      <a href="./examples/">Examples</a>
      <a href="./reference/">Reference</a>
    </div>
  </div>
  <div class="code-window" aria-label="Stated source and result example">
    <header>filter.ce · complete project</header>
    <pre>The program accepts an integer sequence named input.
The program accepts an integer named threshold.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the doubled value of that value before appending it.</pre>
    <pre class="result">input  {"input":[1,4,7,4],"threshold":3}
result {"result_type":"sequence&lt;int64&gt;","result":[8,14,8],"steps":47}</pre>
  </div>
</div>

<div class="signal">
  <div><strong>01</strong>English phrases are grammar, not suggestions.</div>
  <div><strong>02</strong>Every operation comes from checked vocabulary or source definitions.</div>
  <div><strong>03</strong>The interpreter and generated Go share semantic budgets and results.</div>
</div>

## The workflow

An author—human or LLM—writes controlled English. `defdesc-build` parses the entire document, resolves phrases against the installed package, validates types and support boundaries, then emits and builds a standalone executable. That executable reads one exact JSON object from standard input and writes one typed result object.

<div class="boundary">
<strong>Stated does not understand arbitrary English.</strong> It does not consult an LLM, infer implementation from an original request, optimize programs automatically, or promise general-purpose completeness. Unsupported prose is a compiler error.
</div>

## What you can build now

The maintained release candidate supports integer and integer-sequence project inputs; ordered selection and transformation; conditions; stable collection; counting and summation; checked scalar expressions; explicit preparation; composed library definitions; pair-state repetition; binary lower-bound search; FIFO/LIFO graph worklists; and bounded tabulation examples for Fibonacci and nonadjacent optimum.

Start with [the first complete program](./learn/01-first-program), browse [verified examples](./examples/), or use the [language reference](./reference/) when you already know what you need.
