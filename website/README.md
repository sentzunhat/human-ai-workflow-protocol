# HAWP website

Static marketing and documentation site source. `hawp.online` is only a proposed host; do not treat it as live or canonical until hosting and DNS are verified.

## Stack

- React 19 + TypeScript (strict)
- Tailwind CSS 4 through the Vite plugin
- React server rendering writes the homepage into the static HTML during the build; the production site is static HTML/CSS/JS and requires no application server

## Commands

```bash
npm install
npm run check
npm run build
npm run dev
```

## Deployment scope

This feature branch carries the website source and local build commands. It does not add or change a GitHub Pages workflow or repository Pages settings. Publishing and deployment remain outside this branch's scope; the site can be built and previewed locally with the commands above.

## SEO and AI discovery

The landing page includes:

- static prerendered HTML
- descriptive title/description (canonical URL withheld until the public host is verified)
- Open Graph/Twitter text metadata; image URLs are withheld until a public canonical host and image rights are verified
- `SoftwareSourceCode` JSON-LD
- `robots.txt`; preview HTML carries `noindex, follow`
- `llms.txt` with a concise, human-readable project summary and verified source links
- release builds can generate a sitemap and social metadata after the public origin and card rights are verified; see [`docs/build-discoverability.md`](./docs/build-discoverability.md)
- semantic headings and crawlable links
- JSON-LD for SoftwareSourceCode and FAQ content; `WebSite` and `WebPage` URL metadata waits for a verified canonical host

Repository settings that cannot be changed from this branch are recorded in
[`docs/post-merge-discoverability-actions.md`](./docs/post-merge-discoverability-actions.md).

The first release intentionally stays one page. Future `/docs`, `/mcp`, and
`/getting-started` routes can be added without changing the deployment model.

## Themes

The site supports **Light**, **Dark**, and **System** preferences. The choice
is stored locally, System follows the OS color scheme live, and the initial
theme is applied by a small inline script before React loads to avoid a flash of
the wrong palette.

## Analytics baseline

Captured 2026-09-23 before the website/repository metadata release:

- GitHub stars: 0
- forks: 0
- watchers: 0
- repository description: unset
- repository topics: none
- repository homepage: unset
- GitHub Pages: disabled
- exact-name web searches currently surface LinkedIn posts before the GitHub repository in the sampled results

See [`docs/discoverability-baseline.md`](./docs/discoverability-baseline.md) for the separately captured traffic baseline and its limitations. Capture a fresh snapshot on release day for a before/after comparison.

## Version alignment

The website branch is based on the HAWP `0.0.24` release lane. Version-specific capability and benchmark copy should be checked against the root `README.md`, `librarian/CHANGELOG.md`, and repository benchmark evidence before release.
