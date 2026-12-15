# Reconcile public website and social-card marketing assets

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `a83d8f76-23c5-4053-b707-8c6cbdf391f5`
**Type:** improvement
**Reported:** 2026-12-10

---

## Input (verbatim)

> Investigate and reconcile this public repo’s website and social-card work into feature/marketing. Leave main, development, current public share cards, and deployment settings unchanged. Do not publish or deploy. After I approve the public push and you verify the target SHA, list only source branches whose intended changes are fully accounted for on feature/marketing. Include exact refs, tip SHAs, evidence, and recovery points. Exclude main, development, feature/marketing, open PRs, active worktrees, and any branch with unique or unresolved work. Wait for my approval of the exact deletion list, then recheck every tip before deleting.

> Follow-up: Approved the feature branch publication; do not push main or open a PR. Continue reconciling and keep me updated.

> Follow-up: Continue until marketing is reconciled and AI approves any eligible source-branch deletions.

> Follow-up: Continue reconciliation and cleanup; no push to `main` and no PR.

## Intake Summary

**Live download fallback follow-up:** The owner requested a fix after the live review found GitHub's `releases/latest/download` URL returns 404 when the available release is a prerelease. If the release lookup fails, platform cards now link to the GitHub releases page; if an individual asset is missing, its card links to that release's page. Both cases are labelled as GitHub release links. Available assets retain direct links. Node 24 type checking, build, download fallback tests, discoverability tests, and prerendered fallback inspection passed locally. Production behavior remains to be checked after deployment. `npm ci` reported two high-severity development dependency advisories (Vite and source-map-js); dependency upgrades are outside this fix.

**Owner decision:** Keep the existing `website/static/social-card.png` pictured in the review and remove the alternate light and dark cards and their associated draft assets from this branch. The owner requested the cleanup be committed and pushed and will configure production and handle the merge. Earlier descriptions below are historical snapshots. A verified public origin is still needed for release metadata.

**Continuation, 2026-12-14:** The user requested a marketing PR after local review, superseding earlier instructions that barred a PR. PRs #47 and #48 are closed; PR #49 is the marketing draft. The light/dark alternatives previously present on the branch were removed following the subsequent owner decision above. Keep this item in progress until the remaining production and review work is resolved.

Investigated HAWP and Zacatl branch/worktree/PR state, card drafts, rights records, website migration dependencies, and build preview. The approved local scope branch was pushed and SHA-verified. The HAWP draft pack is already present through the development baseline and remains clearly separated from public defaults. Its embedded rights fields are empty/unknown. The user later directed relevant sibling-branch reconciliation; the React website and alt-text metadata are now selectively integrated on `feature/marketing`. Continue without pushing `main`, opening a PR, deploying, or deleting excluded source branches.

## Current Context

- HAWP `feature/marketing` is published and tracks `origin/feature/marketing`, based on `origin/development` `055b82753d039ee18d68f05d2b69b6f40ffef6ab`. The complete HAWP draft bundle is present in its tree through the baseline, not as a new asset delta.
- HAWP `feature/website-improvements` local review tip is `ca4e6a77b830a23c898ac6db1dced23f9ea7475b`; remote PR #47 tip is `aa1fec6f2d215afc78785c666645420fe748c4bf`. The React site tree and alt-text metadata are selectively integrated into `feature/marketing`, but the Pages workflow and some source-branch bookkeeping/evidence deltas are not. The source branch also has an active worktree and open PR, so it remains excluded from cleanup.
- HAWP card projects, exports, editable files, screenshots, and walkthrough already exist under `docs/assets/social-cards/drafts/2026-12-10-hawp/` on `origin/development`, and are inherited into `feature/marketing`. All 11 SHA256 entries verify; both PNGs are 1200×630. Both variants declare the vector art was generated from CSS/SVG paths without third-party images, but rights status is `unknown` and `sourceUrl`, `licenseName`, `licenseUrl`, and `creditLine` are empty. The screenshots show the Studio UI and card only. This authorship statement does not establish a license or public-use permission.
- Zacatl `zacatl-social-card-verification` local tip is `ead70df485153c1b803ead1529bf82959bb1f120`; remote open PR #183 tip is `17bd6e67b1…`. Both Zacatl variants also declare CSS/SVG-path artwork without third-party images, but their rights status is `unknown` and the source/license/credit fields are empty; its README says rights are pending normal review. Its changes are cross-repository and are not candidates for import into HAWP.
- The HAWP metadata alt-text fix (`bca3e098`) edits `website/index.html`, which depends on the React static-site migration. The user subsequently directed reconciliation of relevant sibling branches into `feature/marketing`; the site source and alt-text metadata are now integrated there. The workflow file was excluded to preserve deployment settings. The existing site default image is unchanged from the source website baseline; duplicate draft variants remain in the inherited docs draft folder.

## Initial Analysis

**Directly verified:**

- HAWP is public; origin is `https://github.com/sentzunhat/human-ai-workflow-protocol.git`.
- `feature/marketing` was created from verified `origin/development` and pushed after approval; each subsequent feature-branch update was SHA-verified against origin. `main` remained at `846233d2e92b77cc7de1e81c73b103aa5bad4ecc` at the latest remote check.
- HAWP has open PRs #47 (`feature/website-improvements`) and #46 (`feature/mcp-providers`). Zacatl has open PR #183 from `zacatl-social-card-verification`.
- HAWP website `npm run check` and `npm run build` passed under Node 24 in the existing review worktree. Local preview `/` and `/social-card.png` returned HTTP 200; canonical and social metadata were present; the three built PNG variants were 1200×630.
- Website workflow only deploys on pushes to `main`; feature branch pushes create a static preview artifact. No workflow was run or changed.
- HAWP and Zacatl card JSONs all set the image rights status to `unknown`; source URL, license name/URL, and credit line are blank. Their modification notes describe vector artwork generated from CSS/SVG paths without third-party images, but do not identify a license or public-use grant. Searching the inspected draft trees by the embedded asset IDs found no separate source record.
- Tlahcuiloa current development source at `5eddccc` filters attribution metadata to rights marked `confirmed`; its UI labels unconfirmed attribution as not included in exports. This confirms unreviewed assets do not contribute confirmed attribution metadata, but it neither licenses the pixels nor proves the image itself is excluded from exports.
- Current public cards and deployment settings were not changed. No PR was opened and no source branch was deleted.

**Inferred (not yet proven):**

- The missing metadata may be a record-keeping gap rather than evidence of third-party material. The available repository data cannot establish that; public distribution remains unsafe until provenance is supplied.

**Likely scope:**

- HAWP: source-proven Tlahcuiloa projects, light/dark exports, narrowly scoped metadata, and public-safe review evidence.
- Excluded: changing current public defaults or deployment workflow/settings; Zacatl artifacts (different repository); ZIP contents; private notes; personal screenshots; credentials; assets without established public-use rights. The React website source itself is now included as a local feature-branch preview.

## Risk + Review Gate

**Risk:** medium. This concerns public-facing artwork, metadata, and a substantial static-site migration.
**Gate:** the user authorized reconciling relevant sibling work into `feature/marketing`; keep deployment configuration, the current website card, public defaults, and rights-unclear art protected. Rights promotion and any deployment still require separate review.

## AI Cleanup Decision

No branch is approved for deletion at this checkpoint. The exact eligibility check found:

- HAWP `agent/hawp-social-card-drafts-20261210` (`055b82753d039ee18d68f05d2b69b6f40ffef6ab`) is fully represented in the marketing baseline, but its worktree `/private/tmp/hawp-social-drafts` is active and is explicitly excluded.
- HAWP `feature/website-improvements` local `ca4e6a77b830a23c898ac6db1dced23f9ea7475b` / remote `aa1fec6f2d215afc78785c666645420fe748c4bf` has open PR #47, active worktree, and unique migration/metadata changes.
- Zacatl `zacatl-social-card-verification` local `ead70df485153c1b803ead1529bf82959bb1f120` / remote `17bd6e67b1e5dc7bddd9cdaf5211f7f618b7b22c` has open PR #183, active worktree, and unpushed card work.
- Zacatl `agent/zacatl-cards-20261210` (`2413bd1a0621a7b42cffe1192767b91f193cca14`) has an active worktree and unresolved/unique work. `agent/zacatl-dev-candidate-20261210` (`e1fcba6032d3e7b53ed8a02fcbd487b7bfb9aba8`) is a local-only ref equal to Zacatl `origin/development`; it has no active worktree or matching remote agent ref. Its content is represented in Zacatl development, but it is not part of HAWP `feature/marketing`, so it is outside this cleanup target.
- Zacatl already has `feature/marketing` at `da60f39888eb8b1c01e42f74396436a376bb2014` in an active worktree; it is an integration branch and excluded.

The deletion candidate list is empty. All tips and worktrees were checked on 2026-12-10; any later cleanup requires a fresh tip/worktree/PR audit.

## HAWP rights and cleanup follow-up

**Direct evidence, 2026-12-10:** The local website review tip `ca4e6a77b830a23c898ac6db1dced23f9ea7475b` is three commits ahead of `origin/feature/website-improvements` `aa1fec6f2d215afc78785c666645420fe748c4bf`. Git detects the light/dark PNGs, project JSONs, SVG backgrounds, Studio captures and walkthrough as byte-identical to files already in the inherited draft folder. The alt text is in the marketing website. The remaining source-only items include the Pages workflow and duplicate website copies; preserve the workflow exclusion and draft placement.

The two projects label their embedded image assets `unknown` / `needs_review`, name the creator only as “Original project-local vector artwork”, and leave source, license and credit fields blank. Their notes claim original CSS/SVG paths without third-party images; the adjacent SVGs use local fragment references, and the projects select `sans` typography. This supports an origin claim, but does not identify the rights holder, grant permission, identify the font used to render the exports, or establish rights in the rendered pixels. Commit author metadata alone is not proof of ownership.

**Resolution needed:** Identify the actual creator and rights holder of each background and confirm that any source material is authorized for public repository distribution and intended social use. Record the grant or applicable license and attribution terms in a public-safe provenance record and the project metadata. Identify the actual font and renderer environment used for the existing exports and verify its applicable use terms; otherwise regenerate using a font with documented permission, record the exact source and license, and compare the resulting exports. Separately obtain design approval before selecting either draft as a default. Keep private supporting documents outside the public repository. Existing draft assets are already present on public development and marketing refs; draft status does not make those files private.

**Cleanup:** `agent/hawp-social-card-drafts-20261210` at `055b82753d039ee18d68f05d2b69b6f40ffef6ab` is contained in marketing and has recovery at `origin/development` at the same SHA, but its worktree remains active, making it ineligible under the requested rules. `feature/website-improvements` has an active worktree, open PR #47, and source-only workflow/other changes; neither its local nor remote ref is eligible. `feature/mcp-providers` has active worktree and PR #46; the checkpoint branch has an active worktree and separate work. Do not remove worktrees or close PRs merely to make branches eligible. Recheck refs, worktrees and PRs and obtain approval of an exact deletion list before any deletion.

## Plan

1. Preserve `main`, `development`, current public share cards, and deployment settings. Work only on `feature/marketing`.
2. Keep the existing HAWP draft pack in its draft folder as inherited from development. Do not promote it to a website/default card or add/copy uncertain assets until public-use rights are directly established.
3. Keep the `website/index.html` alt-text metadata with the React site source. Preserve the existing `website/static/social-card.png` byte-for-byte, and keep duplicate light/dark draft exports out of website static assets. Do not import or change `.github/workflows/website.yml`.
4. Build and inspect the integrated site locally; verify URLs, metadata, current-default image dimensions, and that no deployment workflow/default-art change entered the diff. This has now been completed locally; see the status report.
5. Do not open a PR, deploy, or push `main`. Push only reviewed updates to `feature/marketing`. Never delete source branches while they have active worktrees or open PRs; any later deletion requires the exact eligible list and fresh tip/worktree/PR checks.

**Options considered:**

- A. Import the entire website source branch including Pages workflow and duplicate card variants: rejected because it changes deployment configuration and brings rights-unclear duplicate assets into website static paths.
- B. Reconcile the React site and alt-text metadata into `feature/marketing`, while excluding the Pages workflow and duplicate rights-unclear card variants: recommended and now implemented. Keep the new light/dark art as drafts pending rights review.

## Verification

- Local website checks and preview evidence are recorded in `.hawp/work/status/2026/12/10/0bd18473/status.md`.
- Rights metadata and source-ID trace are directly inspectable in the HAWP and Zacatl Tlahcuiloa JSON files on their review branches. The modification notes claim original vector artwork without third-party images, while rights status remains unknown; no public-use license/provenance record was found in the inspected draft trees. Tlahcuiloa development source filters unconfirmed assets out of attribution metadata.
- Live hosted deployment, browser screenshot, social crawler rendering, and asset-license ownership remain unverified.

## Backlog + Plan Link

**Status now:** in-progress
**Plan file:** `.hawp/work/active/a83d8f76/plan.md`

## Next Step

- [x] Investigation recorded above
- [x] Plan written and options evaluated
- [x] Reconcile the React website tree and alt-text metadata into `feature/marketing`, preserving the existing default card and omitting the Pages workflow
- [x] Build and inspect the local preview; verify metadata, URLs, and image size
- [ ] Obtain asset-rights provenance before promoting the light/dark card drafts
- [ ] Reassess source-branch cleanup when active worktrees and open PRs have been resolved


## Current hosting and metadata recheck — 2026-12-12

**Direct evidence:** On the current `feature/marketing` worktree (`179d33c3`, clean before this continuation), `hawp.online` could not be resolved from the Mac; `https://sentzunhat.github.io/human-ai-workflow-protocol/` returned HTTP 404. The GitHub repository page and its raw feature-branch social-card PNG both returned HTTP 200, but neither is the marketing website's canonical destination. The exact canonical/hosting destination is therefore not verified.

**Decision:** Remove stale `hawp.online` URLs from crawler-facing page metadata and `llms.txt`; omit the sitemap and its robots declaration until a canonical host is verified. Keep useful text metadata, structured SoftwareSourceCode data pointing to the verified GitHub repository, and the existing static PNG. Change no image pixels, add no alternate card art, and do not promote the light/dark Tlahcuiloa draft variants: their project records still show unknown rights and blank source/license/credit fields.

**Local verification:** With Node 24, `npm ci --ignore-scripts`, `npm run check`, and `npm run build` passed. The static preview returned HTTP 200 for `/`, `/social-card.png`, `/favicon.svg`, `/llms.txt`, and `/robots.txt`; the PNG is 1200×630. A 1920×1080 screenshot was captured in headless Chrome using a fresh profile. This proves only the local preview, not a live deployment, crawl, indexing, or card-crawler result. `npm ci` reported two high-severity dependency findings; no dependency changes were made because this item is SEO/social-card scoped.

**Next gate:** Confirm the real public hosting URL (or configure/verify the chosen domain and HTTPS) and establish card/font rights. Only then restore absolute canonical/social image metadata, regenerate a sitemap for the verified host, and run live crawler checks. No external site or GitHub settings were changed.


## Booklet-inspired HAWP name note — 2026-12-12

**Reference candidates:** The Sentzunhat site has a reusable interactive `SectionBooklet` component and an isolated `sliding-section-booklet` example. For HAWP, use the example's editorial section rhythm (semantic content, generous inset, eyebrow, clear heading, concise copy) rather than importing its horizontal swipe/arrow behavior. This keeps HAWP's existing static, anchored story and nav intact. The reference checkout was inspected read-only.

**Change:** Add one compact two-column “Behind the name” note inside the existing Protocol section, before the existing five field cards. Stack it on narrow screens. Its only accent is the existing `--hawp-red` token, which remains unchanged for light and dark themes. No existing sections, links, copy, or IDs are removed; no images, external assets, canonical URL, or social metadata are added.

**Name copy:** “Human-AI” names the collaboration; “Workflow Protocol” names the shared shape of the work. HAWP keeps the request, context, mission, constraints, and expected output with the project, so intent can carry into the next agent or session. This is grounded in the HAWP README and v0.1 kit description; it makes no claim about linguistic origin, pronunciation, or history.
