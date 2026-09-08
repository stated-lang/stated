import { defineConfig } from 'vitepress'

const base = process.env.STATED_BASE || '/'

export default defineConfig({
  lang: 'en-US',
  title: 'Stated',
  description: 'A deterministic controlled-English compiler for bounded, inspectable programs.',
  base,
  cleanUrls: true,
  ignoreDeadLinks: [/^\/downloads\//],
  srcExclude: ['README.md', 'public/**'],
  lastUpdated: true,
  head: [
    ['meta', { name: 'theme-color', content: '#07131f' }],
    ['meta', { name: 'color-scheme', content: 'dark light' }]
  ],
  themeConfig: {
    siteTitle: 'Stated',
    nav: [
      { text: 'Learn', link: '/learn/' },
      { text: 'Examples', link: '/examples/' },
      { text: 'Reference', link: '/reference/' },
      { text: 'Status', link: '/status' }
    ],
    search: { provider: 'local' },
    outline: { level: [2, 3], label: 'On this page' },
    sidebar: {
      '/learn/': [{
        text: 'Learn Stated',
        items: [
          { text: 'Course overview', link: '/learn/' },
          { text: '1. Your first program', link: '/learn/01-first-program' },
          { text: '2. Inputs and results', link: '/learn/02-inputs-and-results' },
          { text: '3. Selecting and transforming', link: '/learn/03-selecting-and-transforming' },
          { text: '4. Conditions', link: '/learn/04-conditions' },
          { text: '5. Aggregation and distinct', link: '/learn/05-aggregation-and-distinct' },
          { text: '6. Expressions and preparation', link: '/learn/06-expressions-and-preparation' },
          { text: '7. Composition and library', link: '/learn/07-composition-and-library' },
          { text: '8. State and search', link: '/learn/08-state-and-search' },
          { text: '9. Worklists and graphs', link: '/learn/09-worklists-and-graphs' },
          { text: '10. Tabulation', link: '/learn/10-tabulation' },
          { text: '11. Defining vocabulary', link: '/learn/11-defining-vocabulary' },
          { text: '12. Errors and debugging', link: '/learn/12-errors-and-debugging' }
        ]
      }],
      '/examples/': [{ text: 'Examples', items: [
        { text: 'Example gallery', link: '/examples/' },
        { text: '1. Threshold selection', link: '/examples/01-threshold-selection' },
        { text: '2. Scalar transformation', link: '/examples/02-scalar-transformation' },
        { text: '3. Summation', link: '/examples/03-summation' },
        { text: '4. Stable distinct', link: '/examples/04-stable-distinct' },
        { text: '5. Binary lower-bound', link: '/examples/05-binary-lower-bound' },
        { text: '6. FIFO graph', link: '/examples/06-fifo-graph' },
        { text: '7. LIFO graph', link: '/examples/07-lifo-graph' },
        { text: '8. Target stop', link: '/examples/08-target-stop' },
        { text: '9. Fibonacci', link: '/examples/09-fibonacci' },
        { text: '10. Nonadjacent optimum', link: '/examples/10-nonadjacent' }
      ] }],
      '/reference/': [{ text: 'Reference', items: [
        { text: 'Overview', link: '/reference/' },
        { text: 'Source and types', link: '/reference/source-and-types' },
        { text: 'Expressions and computations', link: '/reference/expressions-and-computations' },
        { text: 'Vocabulary and library', link: '/reference/library-authoring' },
        { text: 'Vocabulary catalog', link: '/reference/vocabulary' },
        { text: 'Commands and diagnostics', link: '/reference/commands-and-diagnostics' },
        { text: 'Support boundaries', link: '/reference/support-boundaries' },
        { text: 'Coverage inventory', link: '/coverage' }
      ] }]
    },
    socialLinks: [],
    footer: {
      message: 'Stated compiles controlled English deterministically. It does not call an LLM at compile time.',
      copyright: 'Documentation for the maintained PoC v0.1 release candidate.'
    }
  }
})
