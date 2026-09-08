import { mkdtemp, readFile, readdir, rm, stat } from 'node:fs/promises'
import { spawnSync } from 'node:child_process'
import { dirname, extname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { tmpdir } from 'node:os'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const root = resolve(scriptDir, '../..')
const dist = join(root, 'website/.vitepress/dist')
const temp = await mkdtemp(join(tmpdir(), 'stated-docs-verify-'))
const failures = []
let checks = 0

const record = (condition, message) => {
  checks++
  if (!condition) failures.push(message)
}
const run = (command, args, options = {}) => spawnSync(command, args, {
  cwd: root,
  encoding: 'utf8',
  maxBuffer: 32 * 1024 * 1024,
  ...options
})

try {
  const compiler = join(temp, 'defdesc-build')
  let child = run('go', ['build', '-o', compiler, './cmd/defdesc-build'])
  record(child.status === 0, `compiler build failed: ${child.stderr}`)

  const expectations = {
    'composed-pipeline': { result_type: 'sequence<int64>', result: [4, 7, 4], steps: 56 },
    conditional: { result_type: 'sequence<int64>', result: [4, 7, 4], steps: 15 },
    copy: { result_type: 'sequence<int64>', result: [3, 1, 3], steps: 13 },
    fibonacci: { result_type: 'sequence<int64>', result: [0, 1, 1, 2, 3, 5, 8, 13], steps: 189 },
    'filter-double': { result_type: 'sequence<int64>', result: [8, 14, 8], steps: 54 },
    'filter-double-separated': { result_type: 'sequence<int64>', result: [8, 14, 8], steps: 54 },
    'home-filter': { result_type: 'sequence<int64>', result: [8, 14, 8], steps: 47 },
    nonadjacent: { result_type: 'int64', result: 15, steps: 237 },
    'prepared-lower-bound': { result_type: 'int64', result: 1, steps: 157 },
    'stable-distinct': { result_type: 'sequence<int64>', result: [4, 7, 8], steps: 72 }
  }
  const binaries = new Map()
  for (const [name, expected] of Object.entries(expectations)) {
    const binary = join(temp, name)
    binaries.set(name, binary)
    child = run(compiler, ['-source', `website/examples/projects/${name}.ce`, '-output', binary])
    record(child.status === 0 && child.stdout === '' && child.stderr === '', `${name} did not compile cleanly: ${child.stderr}`)
    const input = await readFile(join(root, `website/examples/projects/${name}.input.json`), 'utf8')
    child = run(binary, [], { input })
    let actual
    try { actual = JSON.parse(child.stdout) } catch { actual = null }
    record(child.status === 0 && child.stderr === '' && JSON.stringify(actual) === JSON.stringify(expected), `${name} result mismatch: ${child.stdout} ${child.stderr}`)
  }

  const cases = [
    ['copy empty', 'copy', { input: [] }, 'sequence<int64>', []],
    ['filter exercise', 'filter-double', { input: [-3, -2, 0, 5], threshold: -3, 'other-threshold': -2 }, 'sequence<int64>', [0, 10]],
    ['conditional true branch', 'conditional', { input: [4, 7, 4], lower: 8, upper: 7 }, 'sequence<int64>', []],
    ['distinct empty', 'stable-distinct', { input: [] }, 'sequence<int64>', []],
    ['lower-bound after last', 'prepared-lower-bound', { reference: [1, 3, 3, 3, 7, 9], candidate: 10 }, 'int64', 6],
    ['lower-bound before first', 'prepared-lower-bound', { reference: [1, 3, 3, 3, 7, 9], candidate: 0 }, 'int64', 0],
    ['lower-bound empty', 'prepared-lower-bound', { reference: [], candidate: 3 }, 'int64', 0],
    ['fibonacci seed length', 'fibonacci', { requested: 2 }, 'sequence<int64>', [0, 1]]
  ]
  for (const [label, name, input, resultType, expected] of cases) {
    child = run(binaries.get(name), [], { input: JSON.stringify(input) })
    let actual
    try { actual = JSON.parse(child.stdout) } catch { actual = null }
    record(child.status === 0 && actual?.result_type === resultType && JSON.stringify(actual?.result) === JSON.stringify(expected), `${label} failed: ${child.stdout} ${child.stderr}`)
  }

  child = run(binaries.get('copy'), ['-steps', '13'], { input: '{"input":[3,1,3]}' })
  record(child.status === 0 && JSON.parse(child.stdout).steps === 13, 'exact semantic budget did not succeed')
  child = run(binaries.get('copy'), ['-steps', '12'], { input: '{"input":[3,1,3]}' })
  record(child.status !== 0 && child.stdout === '' && JSON.parse(child.stderr).category === 'execution_budget', 'one-below semantic budget contract failed')

  const overflowBinary = join(temp, 'overflow')
  child = run(compiler, ['-source', 'website/examples/projects/overflow.ce', '-output', overflowBinary])
  record(child.status === 0, `overflow diagnostic source did not compile: ${child.stderr}`)
  child = run(overflowBinary, [], { input: '{"input":[9223372036854775807],"threshold":0}' })
  record(child.status !== 0 && child.stdout === '' && JSON.parse(child.stderr).category === 'execution_overflow', 'reached overflow channel/category failed')
  child = run(overflowBinary, [], { input: '{"input":[9223372036854775807],"threshold":9223372036854775807}' })
  record(child.status === 0 && child.stderr === '' && JSON.parse(child.stdout).result.length === 0, 'skipped overflow executed unexpectedly')

  for (const [label, input] of [
    ['missing key', '{}'],
    ['unknown key', '{"input":[],"other":1}'],
    ['duplicate key', '{"input":[],"input":[1]}']
  ]) {
    child = run(binaries.get('copy'), [], { input })
    let diagnostic
    try { diagnostic = JSON.parse(child.stderr) } catch { diagnostic = null }
    record(child.status !== 0 && child.stdout === '' && diagnostic?.category === 'runtime_input', `${label} runtime input contract failed`)
  }

  child = run('go', [
    'run', './cmd/describe',
    '-source', 'website/examples/diagnostics/malformed-coordination.ce',
    '-context', 'release/regressions/task-1-three-conditions/context.json',
    '-vocabulary', 'release/library/vocabulary.json',
    '-profile', 'release/library/profile.json'
  ])
  record(child.status === 0 && child.stdout !== '' && child.stderr === '', 'known malformed coordination issue changed; update Status with current evidence')

  child = run('go', [
    'run', './cmd/describe',
    '-source', 'release/examples/08-target-stop/program.ce',
    '-context', 'release/examples/08-target-stop/context.json',
    '-vocabulary', 'release/library/vocabulary.json',
    '-profile', 'release/library/profile.json',
    '-execute', '-inputs', 'website/examples/inputs/target-stop.json'
  ])
  let graphResult
  try { graphResult = JSON.parse(child.stdout) } catch { graphResult = null }
  record(child.status === 0 && child.stderr === '' && graphResult?.result_type === 'sequence<int64>' && JSON.stringify(graphResult.result) === '[0,7]', `documented graph CLI run failed: ${child.stdout} ${child.stderr}`)

  child = run('go', ['run', './release/acceptance'])
  record(child.status === 0 && child.stdout.includes('PASS release acceptance: original=10 examples/30 checks regressions=4 examples/23 checks'), `release acceptance failed: ${child.stdout}\n${child.stderr}`)

  const walk = async (directory) => {
    const files = []
    for (const entry of await readdir(directory, { withFileTypes: true })) {
      const path = join(directory, entry.name)
      if (entry.isDirectory()) files.push(...await walk(path))
      else files.push(path)
    }
    return files
  }
  const compareTrees = async (source, published) => {
    for (const sourceFile of await walk(source)) {
      const rel = relative(source, sourceFile)
      const publishedFile = join(published, rel)
      let same = false
      try {
        same = Buffer.compare(await readFile(sourceFile), await readFile(publishedFile)) === 0
      } catch {}
      record(same, `download drift or missing file: ${relative(root, publishedFile)}`)
    }
  }
  await compareTrees(join(root, 'release/examples'), join(root, 'website/public/downloads/examples'))
  await compareTrees(join(root, 'release/regressions'), join(root, 'website/public/downloads/regressions'))
  await compareTrees(join(root, 'release/library'), join(root, 'website/public/downloads/library'))
  await compareTrees(join(root, 'website/examples/projects'), join(root, 'website/public/downloads/projects'))
  await compareTrees(join(root, 'website/examples/inputs'), join(root, 'website/public/downloads/inputs'))

  const htmlFiles = (await walk(dist)).filter((file) => extname(file) === '.html')
  const base = globalThis.process.env.STATED_BASE || '/'
  const allFiles = new Set((await walk(dist)).map((file) => relative(dist, file).replaceAll('\\', '/')))
  const pageFor = (path) => {
    const clean = path.replace(/^\/+/, '').replace(/\/$/, '')
    if (!clean) return 'index.html'
    for (const candidate of [`${clean}.html`, `${clean}/index.html`, clean]) {
      if (allFiles.has(candidate)) return candidate
    }
    return null
  }
  for (const file of htmlFiles) {
    const html = await readFile(file, 'utf8')
    const ids = new Set([...html.matchAll(/\sid="([^"]+)"/g)].map((match) => match[1]))
    const current = '/' + relative(dist, file).replaceAll('\\', '/').replace(/index\.html$/, '').replace(/\.html$/, '')
    for (const match of html.matchAll(/\s(?:href|src)="([^"]+)"/g)) {
      const raw = match[1]
      if (/^(?:https?:|mailto:|tel:|data:|javascript:)/.test(raw)) continue
      let url
      try { url = new URL(raw, `https://example.invalid${base}${current.replace(/^\//, '')}`) } catch { record(false, `invalid URL ${raw} in ${relative(root, file)}`); continue }
      let pathname = decodeURIComponent(url.pathname)
      if (base !== '/' && pathname.startsWith(base)) pathname = '/' + pathname.slice(base.length)
      const target = pageFor(pathname)
      record(target !== null, `broken internal link ${raw} in ${relative(root, file)}`)
      if (target && url.hash) {
        const targetHtml = target === relative(dist, file).replaceAll('\\', '/') ? html : await readFile(join(dist, target), 'utf8')
        const fragment = decodeURIComponent(url.hash.slice(1))
        record(new RegExp(`\\sid=["']${fragment.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}["']`).test(targetHtml), `missing fragment ${raw} in ${relative(root, file)}`)
      }
    }
  }

  if (failures.length) {
    console.error(`FAIL documentation verification: ${failures.length} of ${checks} checks failed`)
    for (const failure of failures) console.error(`- ${failure}`)
    globalThis.process.exitCode = 1
  } else {
    console.log(`PASS documentation verification: ${checks} checks`)
    console.log('PASS project examples, exercises, failures, exact budgets, release parity, downloads, links, fragments, and assets')
  }
} finally {
  await rm(temp, { recursive: true, force: true })
}
