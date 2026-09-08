import { cp, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const root = resolve(scriptDir, '../..')
const publicDir = join(root, 'website/public/downloads')

await rm(publicDir, { recursive: true, force: true })
await mkdir(publicDir, { recursive: true })

const copies = [
  ['release/examples', 'examples'],
  ['release/regressions', 'regressions'],
  ['release/library', 'library'],
  ['website/examples/projects', 'projects'],
  ['website/examples/inputs', 'inputs'],
  ['website/examples/diagnostics', 'diagnostics']
]
for (const [source, destination] of copies) {
  await cp(join(root, source), join(publicDir, destination), { recursive: true })
}
await mkdir(join(publicDir, 'history'), { recursive: true })
await cp(
  join(root, 'docs/checkpoints/checkpoint-1/SPEC.md'),
  join(publicDir, 'history/expression-language-spec.txt')
)

const vocabulary = JSON.parse(await readFile(join(root, 'release/library/vocabulary.json'), 'utf8'))
const profile = JSON.parse(await readFile(join(root, 'release/library/profile.json'), 'utf8'))
const deferredOperations = new Set(
  profile.policies.filter((policy) => policy.realization?.kind === 'deferred').map((policy) => policy.storage)
)

const escapeCell = (value) => String(value ?? '—')
  .replaceAll('&', '&amp;')
  .replaceAll('<', '&lt;')
  .replaceAll('>', '&gt;')
  .replaceAll('|', '\\|')
  .replaceAll('\n', ' ')
const availability = (term) => {
  if (term.realization?.kind === 'deferred') return 'Deferred; not executable'
  if (deferredOperations.has(term.operation)) return 'Metadata only in maintained profile'
  if (['outcome_unary', 'outcome_binary', 'storage', 'convention', 'production', 'update'].includes(term.category)) {
    return 'Installed metadata; combination-dependent'
  }
  return term.realization?.kind === 'composed' ? 'Executable through ordinary definition' : 'Accepted in supported grammar frames'
}
const exampleLink = (term) => {
  const text = `${term.id} ${term.operation} ${term.category}`
  if (/worklist|neighbor/.test(text)) return ['Graph examples', '../examples/06-fifo-graph']
  if (/recurrence|table|fibonacci|nonadjacent/.test(text)) return ['Tabulation', '../examples/09-fibonacci']
  if (/lower|half|pair/.test(text)) return ['Lower-bound', '../examples/05-binary-lower-bound']
  if (/sum|aggregation/.test(text)) return ['Summation', '../examples/03-summation']
  if (/distinct|membership|lookup|absence/.test(text)) return ['Stable distinct', '../examples/04-stable-distinct']
  if (/double|greater|retention|occurrence|collect|sequence/.test(text)) return ['Transformation', '../examples/02-scalar-transformation']
  return ['Coverage inventory', '../coverage']
}
const roleText = (term) => (term.participants || [])
  .map((role) => `${role.name}: ${role.type}`)
  .join('; ')

const cards = vocabulary.terms.map((term) => {
  const [exampleLabel, exampleHref] = exampleLink(term)
  return `### ${escapeCell(term.canonical)} {#${term.id}}

<article class="vocab-card">
  <dl>
    <div><dt>Aliases</dt><dd>${escapeCell((term.forms || []).join(', '))}</dd></div>
    <div><dt>Category</dt><dd><code>${escapeCell(term.category)}</code></dd></div>
    <div><dt>Typed roles</dt><dd>${escapeCell(roleText(term))}</dd></div>
    <div><dt>Availability</dt><dd>${availability(term)}</dd></div>
  </dl>
  <p>${escapeCell(term.definition)}</p>
  <a href="${exampleHref}">${exampleLabel} →</a>
</article>`
}).join('\n\n')

const definitions = vocabulary.definitions.map((definition) => {
  const participants = definition.participants.map((p) => `${p.id}: ${p.type} (${p.access})`).join('; ')
  return `| \`${definition.id}\` | ${escapeCell(participants)} | \`${definition.result}\` | [body](/downloads/library/${definition.body_file}) |`
}).join('\n')

const catalog = `---
title: Installed vocabulary catalog
description: Searchable catalog of every maintained Stated phrase, alias, typed role, meaning, and availability.
outline: 2
---

# Installed vocabulary catalog

Generated from \`release/library/vocabulary.json\` and checked on every site build. Search this page with the site search or your browser’s find command. Availability describes the maintained profile, not every imaginable composition.

## Terms

${cards}

## Ordinary definitions

The package contains ${vocabulary.definitions.length} source-defined bodies. Every body is loaded and compiled before a public description, even when unused.

| Definition | Formal roles | Result | Source |
| --- | --- | --- | --- |
${definitions}

## Profile behavior

The maintained profile selects composed linear lookup for sequence storage. Its fixed chained hash-set policy is declared but deferred, so execution and Go generation reject programs that require it. See [library authoring](./library-authoring) and [support boundaries](./support-boundaries).
`

await writeFile(join(root, 'website/reference/vocabulary.md'), catalog)
