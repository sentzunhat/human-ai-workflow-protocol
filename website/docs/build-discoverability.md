# Build discoverability

Use `npm ci && npm run build` for a preview. Preview builds (and Vite's local
development server) carry `noindex, follow` with no canonical URL, advertised
social image, or sitemap. Keep preview pages crawlable so crawlers can read
`noindex`; this does not protect private content.

Only after the owner approves a public HTTPS origin, verify the domain and
its hosting separately. Supply that origin at build time and explicitly select
release mode:

```sh
HAWP_SITE_MODE=release HAWP_SITE_ORIGIN=https://www.hawp-release.example.org npm run build
```

The example is synthetic. A release build rejects missing or non-HTTPS origins,
preview hosts, and URLs with credentials, ports, paths, queries, or fragments.
The build does not verify domain ownership, change DNS, deploy or update any
GitHub settings. Deployment workflows should use preview mode unless configured
with the verified public origin.

Release output adds the matching canonical and Open Graph URL, absolute URLs and
alt text for the approved 1200 × 630 social card, and a one-page sitemap with a
robots pointer. Verify the deployed homepage and image with an HTTPS request
before publishing links. Run `node --test scripts/discoverability.test.mjs`
for the mode and metadata tests.
