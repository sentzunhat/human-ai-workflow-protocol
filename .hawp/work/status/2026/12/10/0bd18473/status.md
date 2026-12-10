### Status Report

#### Intent
Reconcile reviewed public marketing assets into an isolated `feature/marketing` branch without changing public defaults, deployment settings, or remote branches. This report records the reconciliation baseline, provenance findings, and remaining review decisions.

#### Current State
`feature/marketing` tracks its origin branch and is based on `origin/development` at `055b8275`. That baseline already contains the HAWP draft bundle under `docs/assets/social-cards/drafts/2026-12-10-hawp/`. The React website source and alt-text metadata are now selectively reconciled into the branch. The Pages workflow and duplicate light/dark website copies were excluded; the existing site default card is unchanged. Rights for the Tlahcuiloa variants remain unknown. No deployment or branch deletion occurred.

#### What Was Inspected
- HAWP repository visibility, remotes, local and remote refs, PRs, worktrees, and workflows.
- Zacatl `feature/marketing` at `da60f39888eb8b1c01e42f74396436a376bb2014` and its active reconciliation report/worktree; left untouched.
- HAWP `feature/website-improvements` at local `ca4e6a77` and remote `aa1fec6f`; development drafts at `055b8275`.
- Zacatl `zacatl-social-card-verification` at local `ead70df4` and remote `17bd6e67`, plus development and card-agent branches.
- HAWP website metadata, build scripts, and card project rights records.

#### What Changed
Created `feature/marketing` from verified `origin/development`, added the status report and active HAWP improvement item `a83d8f76`. The feature delta now includes the website source, HAWP backlog row, plan, and status report. The draft pack is inherited from the baseline; no card asset was newly copied. The website migration was imported without `.github/workflows/website.yml`; the existing default card remains byte-identical to the source website baseline. Subsequent rights tracing found authored-vector notes but no license/public-use grant. Tlahcuiloa omits unconfirmed assets from attribution metadata.

#### What Was Directly Verified
- HAWP is public. Origin is `https://github.com/sentzunhat/human-ai-workflow-protocol.git`.
- HAWP open PRs are #47 (`feature/website-improvements`, head `aa1fec6f`, base `main`) and #46 (`feature/mcp-providers`, head `220a12fd`, base `main`).
- HAWP website source worktree is active at local `ca4e6a77`, three commits ahead of remote `aa1fec6f`. Its unique tip adds Tlahcuiloa export/evidence recording. The React site source and local alt-text change (`bca3e098`) are now in `feature/marketing`; `.github/workflows/website.yml` and duplicated light/dark website static copies were excluded. The current default `website/static/social-card.png` hashes to the same SHA-256 as the source site baseline (`352a9f57…`).
- HAWP and Zacatl editable projects set image rights to `unknown`, with blank `sourceUrl`, `licenseName`, `licenseUrl`, and `creditLine` fields. Their notes say the vector artwork was generated from CSS/SVG paths without third-party images, but provide no license/public-use grant. Searching the inspected draft trees by all four asset IDs found no separate provenance records. Tlahcuiloa development source at `5eddccc` exports attribution metadata only for `confirmed` assets; that does not establish permission to publish the image itself.
- The website workflow on the migration branch runs for PRs touching `website/**` or the workflow file and pushes to `main` or `feature/website-improvements`; a feature-branch push uploads a static preview artifact, while only a `main` push deploys Pages. Workflow dispatch is also enabled. No workflow or deployment settings were changed.
- HAWP `origin/development` and the local draft worktree are both at `055b8275`. The complete draft folder is therefore present in `feature/marketing` by ancestry. Its README marks the cards draft-only and calls for rights review. SHA-256 verification passed for all 11 bundle files; both PNGs inspect as 1200×630. The two Studio UI screenshots show the card and editor only, with no visible account/path details. The folder remains separate from current public defaults.
- Zacatl is public. Its card review branch is local `ead70df4` (one commit ahead of remote `17bd6e67`); review history includes `c8124b5d` and `17bd6e67`. Open PR #183 uses remote head `17bd6e67` to `main`; local tip includes unpushed draft changes. Zacatl's card README records image-rights status as unknown.
- Cleanup review: no branch is eligible now. HAWP `agent/hawp-social-card-drafts-20261210` at `055b82753d039ee18d68f05d2b69b6f40ffef6ab` has the same tip as `origin/development` and its content is in the marketing baseline, but its active worktree excludes it. HAWP `feature/website-improvements` local `ca4e6a77` / remote `aa1fec6f` has open PR #47, an active worktree, and unique migration/metadata work. Zacatl `zacatl-social-card-verification` local `ead70df4` / remote `17bd6e67` has open PR #183 and an active worktree. Zacatl `agent/zacatl-cards-20261210` at `2413bd1a` has an active worktree and unique card work. `agent/zacatl-dev-candidate-20261210` at `e1fcba60` is a local-only branch equal to Zacatl `origin/development`, with no active branch worktree or matching remote agent ref; its commit is represented in Zacatl development, but not in HAWP `feature/marketing`, so it is out of scope for this branch cleanup. Zacatl already has an active `feature/marketing` worktree at `da60f398`; it was left untouched. No branch was deleted.
- Website `npm run check` and `npm run build` passed under Node 24 in the integrated `feature/marketing` worktree, producing client and SSR builds. The local Vite preview returned HTTP 200 for `/` and `/social-card.png`; canonical URL, page title, Open Graph/Twitter image metadata and alt text were present. The default card is 1200×630. Browser inspection showed the page layout and release feed rendered. No hosted deployment or social-crawler test was performed.

#### What Remains Unproven
- Public-use rights and provenance remain unresolved for the HAWP and Zacatl card projects. HAWP drafts are present in `feature/marketing` only because they are part of the selected `origin/development` baseline; the feature delta does not add them. Do not promote them to website/default use until rights are established.
- The React migration and alt-text metadata are integrated in `feature/marketing`. The source Pages workflow is intentionally excluded. The current website source default card remains byte-identical to the migration branch baseline; the light/dark draft variants remain separate under the inherited docs draft folder.
- The production build was served locally with Vite preview: `/` and `/social-card.png` returned HTTP 200; the HTML exposed canonical `https://hawp.online/`, OG image `https://hawp.online/social-card.png`, OG dimensions 1200×630, and both social-image alt tags. `social-card.png`, `social-card-light.png`, and `social-card-dark.png` each inspect as 1200×630. This was a local preview only; a browser inspection confirmed the rendered page layout. No hosted page or live social crawler rendering was verified.
- No Zacatl preview was built because its cross-repo card material is not eligible to import while rights remain unknown. The Quick start link on the Sentzunhat site points to a different repository and was not treated as Zacatl marketing work.
- Branch-triggered workflow behavior was read from workflow configuration; no workflow was run.

#### Constraints
No changes to `main`, `development`, current public social cards, or deployment settings. No PR, deployment, or deletion. The inherited card pack stays in its draft folder; the current website default card remains unchanged. No ZIP content, private notes, personal screenshots, credentials, or new assets with unclear public-use rights were added.

#### Help Wanted
Establish public-use rights for the light/dark HAWP and Zacatl card variants. Reassess cleanup after active worktrees and source PRs resolve; no source branch currently meets deletion criteria.

#### Suggested Next Step
Review the final feature/marketing diff and verified tip. Establish rights for the light/dark card variants before using them as site defaults. Reassess cleanup only after source PRs/worktrees resolve; keep unique or unresolved branches.
