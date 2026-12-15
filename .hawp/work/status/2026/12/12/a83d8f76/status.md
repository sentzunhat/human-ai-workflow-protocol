### Status Report

#### Intent
Continue HAWP static-site SEO and social-card review without changing the main/development branches, deployment configuration, or public card art.

#### Current State
`feature/marketing` now avoids claiming `hawp.online` as canonical or linking crawler metadata to its unverified URL. Static HTML still builds and prerenders; the current default card remains untouched. New card art/public image promotion is blocked on rights and hosting evidence.

#### What Was Inspected
- HAWP `feature/marketing`, work item `a83d8f76`, current website HTML, `llms.txt`, `robots.txt`, sitemap, README, post-merge discoverability notes, and existing card review bundle.
- Sentzunhat Website metadata implementation, read-only, as a pattern reference.
- Two public LinkedIn posts supplied by the owner. The first describes HAWP as reducing drift and forgotten context while keeping human judgment central; the second describes the Input → Context → Mission → Constraints → Output task shape. Their included images were not available in the fetched page text, so no image-derived design choices were made.

#### What Changed
- Removed absolute `hawp.online` canonical/OG URL/image references from the static document; adjusted Twitter card type because no verified image URL is supplied.
- Kept SoftwareSourceCode JSON-LD linked to the verified GitHub repository, retaining FAQ data without an unverified page URL.
- Removed the stale domain sitemap and robots sitemap declaration; retained permissive crawl rules. Updated `llms.txt` and site docs to describe the host as proposed/unverified.
- Left every card PNG, SVG, Tlahcuiloa project, deployment workflow, and repository/Pages setting unchanged.

#### What Was Directly Verified
- The branch was clean before this continuation at `179d33c3` and already tracked `origin/feature/marketing`.
- A request for `https://hawp.online/` failed because the hostname could not be resolved from this Mac. The GitHub Pages project URL returned HTTP 404. The repository page and raw image path on the feature branch returned HTTP 200, but neither is the site's canonical URL.
- Node 24 `npm ci --ignore-scripts`, `npm run check`, and `npm run build` passed. Local preview returned HTTP 200 for `/`, `/social-card.png`, `/favicon.svg`, `/llms.txt`, and `/robots.txt`. A request to missing `/sitemap.xml` fell through to Vite’s SPA HTML fallback; `robots.txt` no longer advertises that route. Existing PNG is 1200×630.
- Fresh-profile headless Chrome captured a 1920×1080 screenshot; no signed-in browser session was used. The screenshot, current site PNG, and existing light/dark draft PNGs plus matching editable Studio JSONs were saved to the private Library for review; the draft assets are labeled rights-unverified.
- `npm ci` reported two high-severity dependency findings; no packages or lockfiles were changed.
- `go run ./cmd/hawp work validate` passed all five checks with zero issues or warnings.

#### What Remains Unproven
- Whether `hawp.online` is owned/configured, whether another live host is intended, and whether any host resolves from other networks.
- Live crawl/indexing, website deployment, Open Graph/Twitter crawler rendering, and external search visibility.
- Public-use rights for the existing default artwork and the light/dark Studio drafts; draft project rights fields remain `unknown`/blank.
- The supplied LinkedIn pages exposed post text but not inspectable post images in the available page content.

#### Constraints
Only HAWP `feature/marketing`; no main/development changes, pushes, PR, deployment, external posts, branch cleanup, Pages/DNS writes, or artwork promotion.

#### Help Wanted
Owner confirmation of the actual intended public host and the rights holder/license for the current/draft card art and rendered font.

#### Suggested Next Step
After host and rights are established, restore canonical/social image URLs from verified endpoints, rebuild the sitemap for that origin, and run live crawler validation. Until then, retain the current card assets only as local/review material and avoid publishing them as site defaults.


#### Follow-up: booklet-style HAWP story note

**Reference decision:** Read the Sentzunhat React `SectionBooklet` component and isolated `sliding-section-booklet` example without editing that checkout. Reused only the semantic editorial treatment: concise section, clear eyebrow and oversized title, generous inset, and a split layout that stacks on mobile. Did not port the horizontal slide/swipe mechanics into HAWP's static anchored page.

**What changed:** Added a single “Behind the name” note inside the existing Protocol section, ahead of the five fields. The paragraph expands HAWP and explains the collaboration/work-shape meaning from the HAWP README and v0.1 docs; no origin, pronunciation, or history claim was invented. It uses the existing `--hawp-red` token; no existing navigation, content, URLs, metadata, or assets were removed or added.

**Local review:** Node 24 `npm run check` and `npm run build` passed after the change. Reviewed local built preview in fresh isolated headless Chrome profile at 1920×1080 in both light and dark themes; the inserted note and preserved five-field row are visible. Screenshots were saved privately to Library as `hawp-behind-name-light-1920x1080.png` and `hawp-behind-name-dark-1920x1080.png`. No host, remote, signed-in Chrome, or production was accessed.
