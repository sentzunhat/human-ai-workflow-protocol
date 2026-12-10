### Status Report

#### Intent
Reconcile reviewed public marketing assets into an isolated `feature/marketing` branch without changing public defaults, deployment settings, or remote branches. This report records the investigation, provenance findings, and remaining review decisions.

#### Current State
`feature/marketing` is published at `94d7849c`, based on `055b8275` (`origin/development`), with no marketing assets imported. The reviewed visual packs contain unresolved rights declarations, and website metadata depends on a wider website migration. The approved `feature/marketing` push was verified at `39e9ed7e`; no deployment, deletion, or public-default change occurred.

#### What Was Inspected
- HAWP repository visibility, remotes, local and remote refs, PRs, worktrees, and workflows.
- HAWP `feature/website-improvements` at local `ca4e6a77` and remote `aa1fec6f`; development drafts at `055b8275`.
- Zacatl `zacatl-social-card-verification` at local `ead70df4` and remote `17bd6e67`, plus development and card-agent branches.
- HAWP website metadata, build scripts, and card project rights records.

#### What Changed
Created `feature/marketing` from verified `origin/development`, added this status report, and created the active HAWP improvement item `a83d8f76` with investigation and plan. Subsequent rights tracing refined the status report: authored-vector notes exist, but rights remain unknown, and Tlahcuiloa omits unconfirmed rights from attribution metadata. The status report, active work item, and backlog index are the branch changes; no website or card assets are included.

#### What Was Directly Verified
- HAWP is public. Origin is `https://github.com/sentzunhat/human-ai-workflow-protocol.git`.
- HAWP open PRs are #47 (`feature/website-improvements`, head `aa1fec6f`, base `main`) and #46 (`feature/mcp-providers`, head `220a12fd`, base `main`).
- HAWP website source worktree is active at local `ca4e6a77`, three commits ahead of remote `aa1fec6f`. Its unique tip adds Tlahcuiloa export/evidence recording. The local alt-text fix is commit `bca3e098`; it touches only `website/index.html`, which is absent from HAWP `main` and `development`.
- HAWP and Zacatl editable projects set image rights to `unknown`, with blank `sourceUrl`, `licenseName`, `licenseUrl`, and `creditLine` fields. Their notes say the vector artwork was generated from CSS/SVG paths without third-party images, but provide no license/public-use grant. Searching the inspected draft trees by all four asset IDs found no separate provenance records. Tlahcuiloa development source at `5eddccc` exports attribution metadata only for `confirmed` assets; that does not establish permission to publish the image itself.
- The website workflow on the migration branch runs for PRs touching `website/**` or the workflow file and pushes to `main` or `feature/website-improvements`; a feature-branch push uploads a static preview artifact, while only a `main` push deploys Pages. Workflow dispatch is also enabled. No workflow or deployment settings were changed.
- HAWP development already contains duplicate draft cards and Tlahcuiloa projects under `docs/assets/social-cards/drafts/2026-12-10-hawp/`. Its README says drafts only and records external font/image rights as unknown; local `feature/website-improvements` moves/copies variants into `website/static/` and changes the default social image.
- Zacatl is public. Its card review branch is local `ead70df4` (one commit ahead of remote `17bd6e67`); review history includes `c8124b5d` and `17bd6e67`. Open PR #183 uses remote head `17bd6e67` to `main`; local tip includes unpushed draft changes. Zacatl's card README records image-rights status as unknown.
- Existing active worktrees include the HAWP website review and card draft branches, plus Zacatl card verification and agent branches. They were left untouched.
- Website `npm run check` passed under Node 24. `npm run build` passed under Node 24 in the existing HAWP website worktree, producing client and SSR builds. System Node 18 initially failed due to the project's Node requirement; rerun used installed Node 24. This was a build, not a hosted deployment or browser acceptance test.

#### What Remains Unproven
- Public-use rights and provenance for third-party font/image assets in both card packs remain unresolved. The assets and editable projects are therefore not copied into `feature/marketing`.
- The HAWP website metadata fix requires the `website/` tree from the React static-site migration. Importing that migration would also change routes/rendering and the current default card, so it is held for explicit review.
- The production build was served locally with Vite preview: `/` and `/social-card.png` returned HTTP 200; the HTML exposed canonical `https://hawp.online/`, OG image `https://hawp.online/social-card.png`, OG dimensions 1200×630, and both social-image alt tags. `social-card.png`, `social-card-light.png`, and `social-card-dark.png` each inspect as 1200×630. This was a local preview only; no browser screenshot, hosted page, or live social crawler rendering was verified.
- No Zacatl preview was built because its cross-repo card material is not eligible to import while rights remain unknown. The Quick start link on the Sentzunhat site points to a different repository and was not treated as Zacatl marketing work.
- Branch-triggered workflow behavior was read from workflow configuration; no workflow was run.

#### Constraints
No changes to `main`, `development`, current public social cards, or deployment settings. The approved push was limited to `feature/marketing`; no PR, deployment, or deletion. No ZIP content, private notes, personal screenshots, credentials, or assets with unclear public-use rights.

#### Help Wanted
Review rights/provenance for external font/image assets and decide whether the broader HAWP website migration is in scope for a later integration.

#### Suggested Next Step
Resolve asset rights and decide whether the website migration is in scope. Then reconcile only eligible assets on `feature/marketing`, build and inspect the scoped preview, and present the exact diff. Keep the source branches until a reviewed feature diff fully accounts for a source branch; any later deletion requires a separate exact-list approval and fresh tip checks.
