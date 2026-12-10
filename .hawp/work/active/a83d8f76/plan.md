# Reconcile public website and social-card marketing assets

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `a83d8f76-23c5-4053-b707-8c6cbdf391f5`
**Type:** improvement
**Reported:** 2026-12-10

---

## Input (verbatim)

> Investigate and reconcile this public repo’s website and social-card work into feature/marketing. Leave main, development, current public share cards, and deployment settings unchanged. Do not publish or deploy. After I approve the public push and you verify the target SHA, list only source branches whose intended changes are fully accounted for on feature/marketing. Include exact refs, tip SHAs, evidence, and recovery points. Exclude main, development, feature/marketing, open PRs, active worktrees, and any branch with unique or unresolved work. Wait for my approval of the exact deletion list, then recheck every tip before deleting.

> Follow-up: Approved the feature branch publication; do not push main or open a PR. Continue reconciling and keep me updated.

## Intake Summary

Investigated HAWP and Zacatl branch/worktree/PR state, card drafts, rights records, website migration dependencies, and build preview. The approved local scope branch was pushed and SHA-verified. Marketing assets remain held because their embedded rights fields are empty/unknown, and HAWP metadata work depends on a wider React website migration that changes rendering and current card placement. Continue evidence-based reconciliation without pushing `main`, opening a PR, deploying, or deleting source branches.

## Current Context

- HAWP `feature/marketing` is published at `94d7849c5388fa687f83bfa062ad94efcfea526a`, based on `origin/development` `055b82753d039ee18d68f05d2b69b6f40ffef6ab`.
- HAWP `feature/website-improvements` local review tip is `ca4e6a77b830a23c898ac6db1dced23f9ea7475b`; remote PR #47 tip is `aa1fec6f2d215afc78785c666645420fe748c4bf`. Local tip includes three review/evidence commits beyond the remote.
- HAWP card projects are in development draft history and the feature branch. Both variants declare the vector artwork was generated from CSS/SVG paths without third-party images, but their rights status is `unknown` and `sourceUrl`, `licenseName`, `licenseUrl`, and `creditLine` are empty. In-repo search found no separate records for their asset IDs. This authorship statement does not establish a license or public-use permission.
- Zacatl `zacatl-social-card-verification` local tip is `ead70df485153c1b803ead1529bf82959bb1f120`; remote open PR #183 tip is `17bd6e67b1…`. Both Zacatl variants also declare CSS/SVG-path artwork without third-party images, but their rights status is `unknown` and the source/license/credit fields are empty; its README says rights are pending normal review. Its changes are cross-repository and are not candidates for import into HAWP.
- The HAWP metadata alt-text fix (`bca3e098`) edits `website/index.html`, which depends on the React static-site migration on `feature/website-improvements`. The migration alters site rendering and social image placement/defaults, so it is held for explicit scope review.

## Initial Analysis

**Directly verified:**

- HAWP is public; origin is `https://github.com/sentzunhat/human-ai-workflow-protocol.git`.
- `feature/marketing` was created from verified `origin/development` and pushed after approval. Remote tip equals local tip `39e9ed7ec0d406664e4263a48e39908a9d708556`; `main` remained at `846233d2e92b77cc7de1e81c73b103aa5bad4ecc`.
- HAWP has open PRs #47 (`feature/website-improvements`) and #46 (`feature/mcp-providers`). Zacatl has open PR #183 from `zacatl-social-card-verification`.
- HAWP website `npm run check` and `npm run build` passed under Node 24 in the existing review worktree. Local preview `/` and `/social-card.png` returned HTTP 200; canonical and social metadata were present; the three built PNG variants were 1200×630.
- Website workflow only deploys on pushes to `main`; feature branch pushes create a static preview artifact. No workflow was run or changed.
- HAWP and Zacatl card JSONs all set the image rights status to `unknown`; source URL, license name/URL, and credit line are blank. Their modification notes describe vector artwork generated from CSS/SVG paths without third-party images, but do not identify a license or public-use grant. Searching the inspected draft trees by the embedded asset IDs found no separate source record.
- Tlahcuiloa current development source at `5eddccc` filters attribution metadata to rights marked `confirmed`; its UI labels unconfirmed attribution as not included in exports. This confirms unreviewed assets do not contribute confirmed attribution metadata, but it neither licenses the pixels nor proves the image itself is excluded from exports.
- Current public cards and deployment settings were not changed. No PR was opened and no source branch was deleted.

**Inferred (not yet proven):**

- The missing metadata may be a record-keeping gap rather than evidence of third-party material. The available repository data cannot establish that; public distribution remains unsafe until provenance is supplied.
- Importing the full HAWP website migration may be the intended eventual website path, but that is a broader behavior change and has not been accepted as part of this scoped reconciliation.

**Likely scope:**

- HAWP: source-proven Tlahcuiloa projects, light/dark exports, narrowly scoped metadata, and public-safe review evidence.
- Excluded: changing current public defaults; the broader website migration until explicitly scoped; Zacatl artifacts (different repository); ZIP contents; private notes; personal screenshots; credentials; assets without established public-use rights.

## Risk + Review Gate

**Risk:** medium. This concerns public-facing artwork, metadata, and a substantial static-site migration.
**Gate:** review first for the migration, any public-default change, and any artwork whose public-use rights are not established. Continue read-only provenance tracing and local branch documentation while held.

## Plan

1. Preserve `main`, `development`, current public share cards, and deployment settings. Work only on `feature/marketing`.
2. Keep a concise evidence trail in this plan and the linked status report. Do not copy artwork/project files until each included asset's public-use rights are directly established.
3. Keep the `website/index.html` alt-text change held until the wider migration is accepted as in scope; if it remains out of scope, retain the fix on its source branch and document the dependency.
4. After a rights and site-scope decision, import only approved HAWP artifacts, build the actual local preview, verify public URLs/metadata/dimensions, and commit the exact diff.
5. Do not open a PR or push `main`. A push to `feature/marketing` requires the reviewed local diff and SHA to be presented first. Never delete source branches during this item without a separately approved exact deletion list and a fresh tip check.

**Options considered:**

- A. Copy the card packs and full migration now: rejected because rights are unresolved and this changes the site/default card beyond the scoped marketing assets.
- B. Hold all uncertain artwork and the dependent metadata patch, preserve the reviewed source refs and evidence, then resume with explicit rights/scope evidence: recommended. This keeps public-use decisions evidence-based and avoids silently importing the migration.

## Verification

- Local website checks and preview evidence are recorded in `.hawp/work/status/2026/12/10/0bd18473/status.md`.
- Rights metadata and source-ID trace are directly inspectable in the HAWP and Zacatl Tlahcuiloa JSON files on their review branches. The modification notes claim original vector artwork without third-party images, while rights status remains unknown; no public-use license/provenance record was found in the inspected draft trees. Tlahcuiloa development source filters unconfirmed assets out of attribution metadata.
- Live hosted deployment, browser screenshot, social crawler rendering, and asset-license ownership remain unverified.

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** `.hawp/work/active/a83d8f76/plan.md`

## Next Step

- [x] Investigation recorded above
- [x] Plan written and options evaluated
- [ ] Obtain asset-rights provenance and decision on website-migration scope
- [ ] Resume scoped artifact reconciliation and preview after evidence clears the gate
