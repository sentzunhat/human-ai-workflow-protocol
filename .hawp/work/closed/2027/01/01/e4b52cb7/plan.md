# Plan reusable unit and browser E2E testing guidance

**Backlog ID (Legacy):** — (UUID-native item)

**UUID:** `e4b52cb7-98f3-4218-8d6b-598874de9152`

**Type:** improvement

**Reported:** 2026-10-29

**Historical planning status:** `plan-ready`

---

## Current Request

> Plan an update to the testing guidance so it distinguishes unit tests from
> browser end-to-end tests in this repository.
>
> The canonical testing guide says Vitest is chosen “for all projects.”
> This website uses Vitest for unit tests and Playwright for browser E2E tests.
> Both are organized under src/apps/frontend/tests/unit and
> src/apps/frontend/tests/e2e. The test scripts and configs are already in
> place; the requested work is to assess and plan the guidance update.
>
> Investigate the current test guide, repo-local instructions, scripts, and
> test layout. Prepare a plan to make the guidance accurate and reusable while
> documenting the distinct roles of unit and E2E testing.
>
> Search the backlog and active plans first. Reuse an existing item if it owns
> this intent. Planning only: do not edit standards, package files, test
> configs, or tests. Do not add a test framework or prescribe one runner for
> every test type. Base claims on current repository evidence.
>
> Add or update one HAWP backlog item and its active plan. Include the affected
> guidance files, verified test commands and layout, options for revising the
> wording, recommended acceptance criteria, and focused checks for the later
> implementation.

## Scope Revision

This plan reuses the existing UUID `e4b52cb7-98f3-4218-8d6b-598874de9152`.
The earlier intake grouped style and testing guidance. This continuation narrows
the active scope to testing guidance only; no code-style work is planned here.
No standards, package files, test configs, or tests are edited by this planning
task.

## Investigation Evidence

### Directly verified in this HAWP repository

- `.hawp/kit/standards/guidelines/testing.md` states that Vitest is chosen “for
  all projects.” Its examples cover a Vite/Vitest setup and unit-test patterns.
  The guide does not distinguish browser end-to-end tests from unit tests.
- The repository's documented test command is `cd librarian/src && go test
  ./...` in `librarian/README.md`. The same README also lists it as a pre-PR
  check.
- `librarian/src/Makefile` defines `make test` as
  `CGO_ENABLED=0 go test ./...`; `make check` runs vet, tests, and build.
- Tests are arranged in two observed ways:
  - Package-internal tests are co-located with production packages under
    `librarian/src/internal/**` as `*_test.go`.
  - Black-box tests live under
    `librarian/src/tests/{application,domain,infrastructure,platform}/`; the
    purpose is documented in `librarian/src/tests/README.md`.
- HAWP also has Go tests with `_e2e_test.go` and `_integration_test.go` names,
  including `librarian/src/internal/platform/mcp/server/tools_e2e_test.go` and
  `librarian/src/internal/application/index/ingest_e2e_test.go`. These are Go
  application/protocol-level tests, not browser E2E tests.
- Root `AGENTS.md` and `CLAUDE.md` direct contributors to run
  `cd librarian/src && go test ./...`; `.github/copilot-instructions.md` gives
  the same validation command.
- No `src/apps/frontend/tests/unit`, `src/apps/frontend/tests/e2e`,
  `vitest.config.*`, or `playwright.config.*` was found in the inspected HAWP
  checkout. Thus the site-specific Vitest/Playwright details in the request
  are not confirmed by this repository's files.
- Search of `.hawp/work/BACKLOG.md` and `.hawp/work/active/` found the existing
  item `e4b52cb7` owns this guidance-reconciliation intent. No new work item is
  created.

### Evidence boundary

The request reports a website setup using Vitest for unit tests and Playwright
for browser E2E tests under `src/apps/frontend/tests/{unit,e2e}`. Those paths
are absent from this HAWP checkout, so this plan does not list website test
commands or configs as verified. If an implementation needs to include that
website as an example, first identify and inspect its actual repository; do not
copy the reported setup into HAWP guidance as repository-verified evidence.

## Problem and Goal

The testing guide's global Vitest claim is broader than the evidence and
conflicts with HAWP's own Go test workflow. The guide should explain test roles
in portable terms and leave runner selection to the repository's stack and
configuration. It should distinguish unit-level checks from browser E2E tests
without implying that this HAWP repository currently has browser E2E tests.

## Affected Guidance Files

- `.hawp/kit/standards/guidelines/testing.md` — canonical guidance to revise.
- `.hawp/kit/standards/public/guidelines/testing.md` — read-only mirror; do not
  hand edit. Refresh through the existing standards publication workflow only
  if required by the later implementation.
- `librarian/README.md`, `librarian/src/Makefile`,
  `librarian/src/tests/README.md`, `AGENTS.md`, `CLAUDE.md`, and
  `.github/copilot-instructions.md` — reviewed as current repository command
  and layout evidence; not proposed change targets for this bounded guidance
  update unless the implementation review finds a direct contradiction.

## Wording Options

1. **Keep the guide Vitest-centered but narrow its scope.** Say Vitest is a
   supported choice for applicable TypeScript/Vite unit tests, and add a
   separate, tool-neutral browser E2E section. This preserves the existing
   Vitest detail but may leave the guide too tied to one ecosystem.
2. **Organize the guidance by test purpose and defer runner choice to projects.**
   State portable unit and browser E2E goals separately, tell readers to use
   their repository's existing runner/configuration, and retain Vitest details
   only as a clearly labeled example. This matches HAWP's observed Go commands
   while avoiding a universal runner claim.

**Recommendation:** Option 2. It makes the guide reusable, reflects current
HAWP repository evidence, and does not introduce a new framework or claim
Playwright is configured in this checkout.

## Proposed Acceptance Criteria

- [x] The canonical guide no longer says Vitest is selected for all projects.
- [x] Unit tests and browser E2E tests have separate descriptions of their
  goals and appropriate scope.
- [x] Runner and directory choices are explicitly repository-specific; no
  single framework is prescribed for every test type.
- [x] Existing Vitest setup/mock examples are labeled as Vitest-specific
  examples rather than universal setup instructions.
- [x] The guide's repository-specific example, if any, uses only verified
  commands and layouts. It must not present the unlocated
  `src/apps/frontend/tests/{unit,e2e}` layout as confirmed in this checkout.
- [x] HAWP's existing `go test ./...` and `make test` commands are documented
  accurately if used as a local example.
- [x] The public mirror is updated only through the established publication
  workflow if that workflow requires it.
- [x] No package scripts, test configurations, application code, or test
  behavior are changed.

## Focused Checks for Later Implementation

- Search the canonical guide for remaining universal Vitest claims and ensure
  every runner-specific example is clearly labeled.
- Confirm the documented HAWP commands against `librarian/README.md` and
  `librarian/src/Makefile`; confirm the described directory patterns against
  `librarian/src/tests/README.md` and representative test files.
- Verify the text distinguishes browser E2E from package/protocol-level Go
  E2E tests without claiming a browser test suite exists here.
- Run the repository's HAWP documentation/link/standards validation commands
  and review any generated mirror diff.
- Do not run, add, or change tests as part of a documentation-only update unless
  the approved implementation scope later requires separate validation.

## Risk and Review Gate

**Risk:** medium — the canonical guide is shared across HAWP consumers.

**Gate:** review the plan before implementation.

## Backlog and Plan

**Historical planning status:** `plan-ready`

**Former plan location:** `.hawp/work/active/e4b52cb7/plan.md`

## Next Step

- [x] Search the backlog and active plans; reuse the existing item.
- [x] Inspect canonical testing guidance, HAWP test instructions, commands,
  and current test layout.
- [x] Separate direct repository evidence from unverified website details.
- [x] Prepare wording options, acceptance criteria, and focused later checks.
- [ ] Review and approve before implementing guidance changes.


## Outcome

Merged PR #55 (b847a38f) delivered separate unit, integration and browser E2E guidance, runner/layout tied to project, and qualified TypeScript/Vitest examples. The canonical and installed kits match byte-for-byte; no scripts or test code changed in that PR. The guide describes native Go testing and does not claim unverified frontend directories or browser tests in this repository. The example commands remain in librarian README/Makefile. Reviewed the published main tree at 8da18fd. No new software or release change.

## Verification

- [x] Evidence: merged changes and exact current source inspected; see outcome above.
- [x] Evidence: archive-only candidate passed all three HAWP validation groups (kit, work and links; 160 Markdown files checked, zero broken links).

## Close Checklist

- [x] Outcome and verification recorded, including limits.
- [x] Archived plan and moved backlog row.
- [x] No source changes, release edits, publication or downstream installation in this reconciliation.

**Status now:** done (historical implementation, closeout candidate awaits review).

**Backlog:** [Active work and recently closed](../../../../../BACKLOG.md)
