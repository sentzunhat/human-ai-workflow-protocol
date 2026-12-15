# Migrate the macOS ORT release runner

**UUID:** `97b2f5b8-c899-4527-a098-2eeada5e0152`
**Type:** improvement
**Reported:** 2026-10-31
**Status:** `in-progress`

## Findings

- `.github/workflows/release.yml:160` assigns `runs-on: macos-14` to the
  macOS ORT release build. This label is in the announced deprecation set and
  needs migration before retirement.
- `.github/workflows/test-auto-update.yml:24` uses `macos-latest`, a supported
  label in the supplied notice; no change is indicated there.
- No other deprecated macOS 14 labels were found under `.github/workflows/`.
- Because the affected job builds darwin/arm64 artifacts with native libraries,
  confirm runner architecture and library/tool compatibility before selecting
  `macos-15` or `macos-latest`.

## Plan

1. Select a supported macOS arm64 label after confirming architecture and
   required tool availability. Choose `macos-15` for a stable image or
   `macos-latest` if following the current image policy.
2. In a later approved implementation, change only the affected release job.
3. Validate workflow syntax and run the macOS arm64 ORT build and packaging in
   CI; inspect artifact architecture and smoke-test it where release process
   permits.
4. Search workflow files for deprecated labels and record successful CI
   evidence before closing.

## Release check

GitHub [retired its macOS 14 images](https://github.com/actions/runner-images/issues/13518)
and [lists `macos-15` as arm64](https://docs.github.com/en/actions/reference/runners/github-hosted-runners).
The local release workflow now selects the pinned macOS major label
`macos-15` for `build-ort-darwin-arm64`. The release job can publish standard
binaries if ORT fails, so this is a gate for shipping the darwin/arm64 ORT
artifact. Obtain build, packaging, and smoke evidence on a hosted runner
without publishing a release before closing this item.

## Acceptance Criteria

- [x] The local release job selects a supported macOS arm64 runner label.
- [ ] ORT darwin/arm64 build and packaging succeed on that runner.
- [ ] Workflow search finds no deprecated macOS 14 labels.
- [ ] Existing `macos-latest` auto-update coverage remains valid.
- [ ] Chosen label and image policy are documented with implementation evidence.

## Risk and Gate

**Risk:** medium. This job produces a native release artifact with external
runtime libraries; migration must preserve architecture and packaging.

**Gate:** review this plan before workflow changes.

## Backlog

**Status:** `in-progress`
**Plan:** `.hawp/work/active/97b2f5b8/plan.md`
