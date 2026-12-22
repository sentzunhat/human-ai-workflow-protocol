# Prepare HAWP 0.0.26 and verify dependency and historical findings

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `1763fe5e-7fa4-4ac9-a0f0-7e42e89757fd`
**Type:** release
**Reported:** 2026-12-20

---

## Input (verbatim)

> please go ahead and review the HAWP development changes, run the tests again, investigate the 8 dependency alerts and the 7 historical verification issues and let's get ready for 0.0.26 thank you if we need a new featire branch for 0.0.26 also if the go dependencies need updates or anything else need fixix cek it out

## Investigation

Development b817e39c adds Codex migration and first-item creation. The CLI accepts
both Go flag spellings for the root. The migration retained a single-dash
inline root, allowing the old path to override the new one.

GitHub alerts in website/package-lock.json cover Vite 8.3.0 (#4–9, #11)
and source-map-js 1.2.1 (#3). Vite development server and editor integration
are the relevant surfaces. No deployment exposure was established.
The separate Go scan reported 23 reachable findings on Go 1.26.4.
All seven ambiguous claims in 6d0254d1 have contemporaneous evidence.
The current source digest also matches the archived SHA-256.

## Plan

- Fix root option migration and cover both spellings with tests.
- Upgrade affected packages and Go toolchain, verify clean installs and scans.
- Link each historical claim to its original record without claiming a rerun.
- Prepare version and changelog, run release checks and cross-builds.

## Risk + Review Gate

Medium. Keep publication, main merge, and downstream installs separate.
**Status now:** done

## Outcome

Prepared the 0.0.26 release candidate on codex/prepare-0.0.26. The website
lockfile resolves Vite 8.3.8 and source-map-js 1.3.0. Both Go modules select
Go 1.26.12. Updated x/crypto, x/image, x/text and their required dependencies.
Kept optional Hugot and SQLite upgrades separate from the security changes.
The local checks do not establish remote alert closure, native Windows/Linux
behavior, optional native ORT packaging or publication.

## Verification

- [x] Website. Evidence: Node 24.17.0 npm ci, npm audit (zero findings),
  npm run check and npm run build passed including SSR and prerender.
- [x] Go. Evidence: go test -count=1 ./... and go test -short ./... passed
  in librarian/src (75 tested packages). go vet ./..., go mod verify and
  go mod tidy -diff passed. scripts/source-layout tests passed.
- [x] Security. Evidence: govulncheck ./... in both modules, -tags ORT ./...
  in librarian/src and -scan module in librarian/src/cmd/hawp found no
  vulnerabilities. go mod why -m found no need for retracted graph entries
  github.com/pierrec/lz4/v4 and github.com/viant/xunsafe.
- [x] MCP. Evidence: two temporary macOS Git checkouts (fresh and migrated
  single-dash path) were moved to paths with spaces. Reconfiguration was
  byte-stable. Nested launches returned version 0.0.26, seven tools and
  successful hawp_work_new twice, hawp_work_validate and hawp check (124 files each).
- [x] History. Evidence: the original [trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md)
  covers all seven assertions. shasum -a 256 benchmark/comparison-report.md
  matched the recorded digest. No historical render was repeated.
- [x] Packaging. Evidence: make dist VERSION=0.0.26 built all six standard
  targets. Local SHA-256 verification passed for all six and the kit bundle.
  Release notes extraction found the matching changelog section.

## Close Checklist

- [x] Provider and distribution sync produced no tracked drift.
- [x] Prepared the local release branch and recorded verification limits.
- [x] Moved the release preparation record to Recently Closed.
