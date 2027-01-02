# Fix nested Codex workspace launch and repeated intake IDs

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `cd06f0dd-376b-482b-b43a-bde1d420c3fc`
**Type:** bug
**Reported:** 2026-12-22

---

## Input (verbatim)

> Fix the HAWP PR 53 review findings; track them in one work item and verify with disposable synthetic fixtures.

## Intake Summary

Two findings from PR #53 affect Codex workspace portability and MCP intake
when a user mentions one work item more than once.

## Current Context

- The generated POSIX Codex launcher chooses the Git top-level even when
  setup was run in a nested HAWP workspace.
- Intake retries an implicit search with a work ID only after zero results.
  It currently counts occurrences instead of distinct IDs.

## Initial Analysis

**Directly verified:** The PR-head launcher discards the configured project
path; it calls the executable under the Git root. The intake fallback rejects
two matches even when both spell the same ID.

**Scope:** The Codex POSIX launcher, migration of its existing generated
settings, and implicit-query intake. Native Windows and other clients keep
their existing configuration behavior.

## Risk + Review Gate

**Risk:** medium. The maintainer requested both fixes on draft PR #53. Do not
merge the PR, publish a release, or change any real downstream checkout.

## Implementation Plan

- Resolve the nearest HAWP workspace from Codex's launch directory, stopping
  at the Git root. Stop rather than fall through an incomplete workspace.
  Preserve positional options and migration of previously generated settings.
- When implicit retrieval has no results, normalize and count distinct short
  IDs. Retry just one unique ID. Do not override a caller-supplied query.
- Check launch behavior in a synthetic parent Git repo with a nested HAWP
  workspace, plus failures and single/multiple-ID cases. Verify the real
  configured launcher with an MCP handshake and retain terminal evidence.

## Backlog + Plan Link

**Historical implementation status:** in-progress
**Former plan file:** work/active/cd06f0dd/plan.md

## Historical verification

- Full Go tests and vet passed on macOS arm64 with the declared Go 1.26.12
  toolchain. Focused intake tests cover repeated mixed-case mentions,
  multiple distinct IDs and an explicit query taking precedence.
- Real configured MCP launcher exercised nested and moved synthetic
  workspaces; no parent result appeared and a missing child binary failed
  closed. [Terminal evidence](../../../../../evidence/2026/12/22/cd06f0dd/evidence.md).
- Keep the draft held for maintainer review and fresh editor acceptance;
  this work item records functional acceptance, not a publication decision.


## Outcome

Merged PR #53 (90edea54) shipped the nested-workspace launcher and repeated-ID corrections, with original documented synthetic fixture evidence. Fresh local source archive of exact 0.0.34 (8da18fd) passed Go configure/server/intake packages, which include closest workspace, migration, and focused retrieval tests. The original evidence is linked above. The functional correction is closed; connected editor acceptance is separate and remains in b152c56c / 2eea565c; no claim of new live editor verification.

## Verification

- [x] Evidence: merged changes and exact current source inspected; see outcome and existing verification above.
- [x] Evidence: archive-only candidate passed all three HAWP validation groups (kit, work and links; 160 Markdown files checked, zero broken links).

## Close Checklist

- [x] Outcome and verification recorded, including limits.
- [x] Archived plan and moved backlog row.
- [x] No source changes, release edits, publication or downstream installation in this reconciliation.

**Status now:** done (historical implementation, closeout candidate awaits review).

**Backlog:** [Active work and recently closed](../../../../../BACKLOG.md)
