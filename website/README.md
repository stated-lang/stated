# Stated website

The public documentation is a VitePress 1.6.4 site under `website/`. Content is
plain Markdown; theme and navigation live in `.vitepress/`. The build copies
downloadable sources from their authoritative repository files and generates the
vocabulary catalog from the maintained package.

## Local development

From the repository root:

```sh
npm ci
npm run docs:dev
```

Open the printed local URL. Core pages are pre-rendered and readable without
JavaScript; local search and copy buttons use client-side enhancement.

## Production and verification

Root deployment:

```sh
npm run docs:build
npm run docs:verify
npm run docs:preview
```

Repository-subpath deployment test:

```sh
npm run docs:build:subpath
STATED_BASE=/stated/ npm run docs:verify
npm run docs:preview
```

`docs:verify` compiles and runs the site’s project examples and exercise cases,
checks positive and negative process contracts, checks published exact step
counts, reproduces the known parser issue, runs maintained release acceptance,
compares downloads to authoritative sources, and checks generated links,
fragments, and assets.

## GitHub Pages settings

The source repository is [stated-lang/stated](https://github.com/stated-lang/stated),
and the public site is deployed at
[stated-lang.github.io/stated](https://stated-lang.github.io/stated/).
GitHub Pages is configured to use **GitHub Actions** as its source:

1. Open **Settings → Pages**.
2. Under **Build and deployment**, set **Source** to **GitHub Actions**.
3. Keep `main` as the publishing branch unless `.github/workflows/pages.yml` is
   intentionally changed.
4. Run the **Stated documentation** workflow manually, or push to `main`.

Pull requests validate without deploying. Pushes to `main` and explicit manual
runs build with a base path derived from the actual repository name, upload only
`website/.vitepress/dist`, and deploy to the protected `github-pages`
environment. User/organization Pages repositories ending in `.github.io` build
at `/`; other repositories build at `/<repository>/`.

The deployment job reports its `page_url`; the release checklist also checks that
URL publicly after deployment.

## Representative browser captures

- [`home-desktop.jpg`](screenshots/home-desktop.jpg)
- [`first-lesson-desktop.jpg`](screenshots/first-lesson-desktop.jpg)
- [`target-stop-mobile.jpg`](screenshots/target-stop-mobile.jpg)

These captures come from the production subpath build at 1425 px desktop and
375 px mobile content widths.
