# Create first work item from empty backlog

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `d0b1cadc-17c2-4d59-b9c1-26c7f45e1d21`
**Type:** bug
**Reported:** 2026-12-20

---

## Input (sanitized)

Fix the Codex launcher and empty backlog in HAWP and test both changes.

## Investigation

The shipped empty marker had no table, so the first work item failed before writing its plan.

## Plan

Convert the empty marker to the standard active table on first insertion. Keep the existing row writer and reject unsupported custom sections.

## Outcome

Implemented and verified locally on 2026-12-20. No binary release published.

## Verification

- [x] Evidence: `go test ./internal/domain/work/intake` passed from `librarian/src`. Two successive `hawp_work_new` calls on a scratch copy of the shipped backlog created two plans. `hawp_work_validate` passed all three checks with zero warnings.

## Close Checklist

- [x] Regression covered and verification recorded.
- [x] Plan archived and backlog updated.
