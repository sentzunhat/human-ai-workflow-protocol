# Preserve GitHub username attribution in commit identity reviews

**UUID:** `f0366d2d-fd1f-4002-bc43-ab54a6e45e96`

**Type:** improvement

**Reported:** 2026-11-25

**Risk:** low

## Input

> When reviewing public Git commits for personal or private information, do not treat a GitHub noreply address that includes an already-public GitHub username as private email to scrub. Add this as an explicit HAWP rule and keep author identity attribution intact when the username is already part of the committed identity.

## Investigation

### Directly verified

- HAWP has authoring and public-repository guidance, but a scoped search of `.hawp/kit/` and the active work plans found no rule covering GitHub noreply identities that encode a username.
- `.hawp/kit/README.md` directs improvements toward authoring guidance and examples before schema changes.
- `.github/skills/commit-many-small/SKILL.md` already covers forming focused commits; this item should extend identity-review guidance without duplicating commit-grouping workflow.
- The current public repository review is read-only. No files were staged, committed, or pushed as part of the review.

### Inference

- A GitHub noreply identity containing an already-public account username is intended to preserve GitHub attribution. Future reviews should distinguish that case from a personal email address or unrelated identifying data.

## Goal and scope

Document a precise HAWP rule for reviewing commit author identities in public repositories. Preserve an existing GitHub username when it is embedded in a GitHub noreply identity. Do not infer that other email addresses or names are safe merely because they appear in Git metadata.

This item plans a documentation update only. It does not authorize rewriting commit history, changing Git identity, scrubbing repository contents, staging files, committing, or pushing.

## Options

### A — Add a focused rule to existing public-repository review guidance

Add a short rule and generic example to the existing guidance that covers public repository reviews. State what to preserve and where reviewers should continue to apply judgment.

### B — Add a standalone commit-identity policy document

Create a new reference and link it from public-repository guidance. This makes the rule more discoverable but adds another policy file for a narrow case.

## Recommendation

Choose **Option A**. Extend the existing guidance with a concise example such as `<numeric-id>+<username>@users.noreply.github.com`; do not include any account-specific address in the documentation.

## Acceptance criteria

- [x] Identify the authoritative HAWP guidance file for public-repository data review.
- [x] State that a username already present in a GitHub noreply commit identity is retained for attribution, as requested by the maintainer.
- [x] Use only a generic example; do not record a real person's address or account details.
- [x] Clarify that this rule does not establish that arbitrary email addresses or other personal information are safe to publish.
- [x] Keep this separate from any future content/data scrubbing review and from commit grouping guidance.
- [x] Verify links and the focused guidance change when implementation is authorized.

## Coordination and next step

No overlapping HAWP work item was found in the inspected public-review/identity guidance scope. The current HAWP branch already contains unrelated uncommitted work; preserve it. Next: inspect candidate guidance locations and present the specific documentation edit before implementation.

**Historical planning status:** `plan-ready` — implementation had not started.


## Outcome

Merged PR #55 (b847a38f) added the generic numeric-id+username noreply identity rule to publication-safety-guidelines.md, preserves attribution but does not authorize other email disclosures or rewriting history. Exact canonical/installed mirror equality verified at main 8da18fd. No actual identity or private email copied, no history rewritten.

## Verification

- [x] Evidence: merged changes and exact current source inspected; see outcome above.
- [x] Evidence: archive-only candidate passed all three HAWP validation groups (kit, work and links; 160 Markdown files checked, zero broken links).

## Close Checklist

- [x] Outcome and verification recorded, including limits.
- [x] Archived plan and moved backlog row.
- [x] No source changes, release edits, publication or downstream installation in this reconciliation.

**Status now:** done (historical implementation, closeout candidate awaits review).

**Backlog:** [Active work and recently closed](../../../../../BACKLOG.md)
