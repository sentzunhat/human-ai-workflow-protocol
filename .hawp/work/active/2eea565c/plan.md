# MCP capability catalog for HAWP resources and prompts

**UUID:** `2eea565c-f56d-4139-b4eb-06eebfc2b456`
**Type:** improvement
**Reported:** 2026-09-13
**Status:** `plan-ready`
**Target Version:** `v0.0.25`

---

## Input

User shared the YouTube video `https://youtu.be/BqRhBq-_kgE?si=Kt0vrAV5XYL4269g`
and asked to use its MCP architecture lesson as learning for planning HAWP
improvements.

## Source Notes

- Confirmed video metadata via YouTube oEmbed: title `MCP Just Got a Whole Lot Better`, author `Neon Postgres`.
- Transcript retrieval was blocked by YouTube during intake. Treat this plan as
  derived from the confirmed video topic plus current MCP architecture themes,
  not as a transcript-backed summary.
- Current HAWP MCP guidance is mostly tool-first: `hawp_search`,
  `hawp_work_reshape`, `hawp_work_new`, `hawp_work_doc`, `hawp_work_validate`,
  and `hawp_usage`.

## Lesson

MCP is more useful when the server advertises the right kind of capability for
the job. HAWP currently exposes most behavior as tools, even when some material
is better modeled as discoverable, read-only context or reusable task templates.

## Release Scope

This is a `v0.0.25` lane item. Keep it out of the `v0.0.24` cutoff unless the
maintainer explicitly expands the release beyond the compound intake tool.

Version-scope note: see
`.hawp/work/status/2026/09/13/6059dd4b/status.md`.

## Release alignment update (2026-10-24)

The owner-supplied What to Ship snapshot keeps the MCP capability catalog in
`v0.0.25`. Its separate resource and intake-prompt features record their
implementation work as done, while supported-client resource/read and
prompt-selection verification remain open. The catalog work itself remains
open in `v0.0.25`; do not close this plan based only on those implementation
items or on release-snapshot completion flags.

## Client pilot and evidence update (2026-10-25)

The v0.0.25 verification is now a bounded pilot in Codex, GitHub Copilot, and
Cursor. Use the HAWP binary CLI to configure only these repo-scoped provider
entries, then refresh each client and observe its actual tool/resource/prompt
surface. Approve only the pilot's bounded read-only calls (`hawp_search` and
`hawp_work_validate`); do not call write-capable tools as an approval test.

For each pilot run, record client/version, capability discovery, actual
successful invocation, failures/retries, task outcome, and exact byte/character
sizes for what HAWP observes. Where context-shaped search exposes them, record
candidate result count, chunks used/dropped, and returned context size. The
current token estimate is a chars-per-four heuristic; label it estimated.
The full provider system/main prompt is not visible to the HAWP server and
must not be captured from private conversations. A fixed synthetic prompt may
be sized separately for the pilot.

Do not interpret capability discovery alone as client preference. The paired
preference/fallback study is a separate v0.0.26 work item, `b921093c`; durable
pre/post pipeline usage reporting is `1baa2747`.

Codex pilot observation on 2026-10-25: a fixed 41-byte synthetic search query
returned 2 raw results (2,290 bytes of result content; 3,090 bytes serialized)
and a context-shaped response with 2 chunks used, 0 dropped, 2,268 content
bytes, and 567 estimated tokens. This is one local HAWP observation, not a
provider token measurement or evidence of client preference. Copilot and
Cursor runs remain outstanding.

## Plan

### Slice A - Capability inventory

- [ ] Inventory HAWP MCP surfaces and classify each as tool, resource, prompt, or future extension.
- [ ] Identify high-value read-only resources, starting with kit start-here,
  backlog status, active-plan summaries, and provider setup guidance.
- [ ] Identify prompt candidates, starting with intake shaping, status report,
  release checkpoint, and provider connection verification.

### Slice B - Thin resource/prompt design

- [ ] Propose stable URI names for read-only HAWP resources.
- [ ] Propose prompt names and arguments that avoid copying large kit files into
  every agent prompt.
- [ ] Keep tools for actions and mutations; do not turn resources or prompts into
  hidden write paths.

### Slice C - Server implementation in PR #46

- [x] Implement resource list/read for kit start-here, the work backlog, and MCP usage guidance.
- [x] Implement prompt list/get for `hawp_intake_request`. The prompt drafts intake fields without creating or approving work.
- [x] Document resources and prompts in `.hawp/kit/usage/mcp/README.md`.

PR #46 contains the server implementation in
`librarian/src/internal/platform/mcp/server/{resources,prompts,server}.go`.
The focused server, provider configuration, and index test packages passed
locally. This establishes server behavior. Leave the client pilot open until
each priority client's resource and prompt support is observed or explicitly
scoped out. Active plan summaries, status prompts, and additional resource
types remain candidates.

### Slice D - v0.0.25 client pilot evidence

- [ ] Run one bounded, synthetic, read-only pilot per priority client after
  repo-scoped setup through `.hawp/bin/hawp mcp configure`.
- [ ] Record which tools/resources/prompts are listed and which are actually
  invoked successfully; distinguish server discovery from client selection.
- [ ] Record task outcome, errors/retries, searched result count, and HAWP
  input/output byte/character sizes. Label chars-per-four token values as
  estimates and identify unobservable client prompt context explicitly.
- [ ] Leave client preference/fallback comparison for `b921093c` and durable
  usage instrumentation for `1baa2747` in v0.0.26.

## Risk

Medium. This changes how clients discover HAWP, but the first slice is
read-only planning and should not alter existing tools.

## Verification

- Capability inventory cites exact source files.
- New resources, if implemented later, are read-only and scoped to the selected repository.
- MCP tool list remains backward compatible.
- `go test ./...`, `go vet ./...`, and `go run ./cmd/hawp work validate` pass from `librarian/src`.


## Follow-up: exact-build client acceptance (2026-12-18)

PR #46 was open at intake; observed build:
`a0f8b618c91878e17700c4724f92dd6dde154723`. Preserve this item as
the owner of the acceptance protocol and client evidence. The related
[provider setup plan](../b152c56c/plan.md) owns launch configuration and the
unresolved Codex search result.

- **Prior evidence:** VS Code Copilot returned validation and search results
  on the exact build. Codex returned a validation result; no Codex search
  result was observed before the session ended. Direct MCP returned search
  results on the same build, but that is a control, not Codex evidence.
- **Next check:** Run one repo-scoped, read-only fixture in each approved
  client. Record the source SHA, observed executable identity, client/version,
  approval outcome, and returned result for each call. Record resources and
  prompts separately from tool invocation. Treat an absent result as
  unverified, not a pass or a proven regression. Keep Cursor as a separate
  outstanding row.
- **Review gate:** Use a disposable fixture and interactive approval; no
  write tools, saved-policy changes, release claim, or closure from this
  planning update. Use [.hawp/kit/usage/harness-guide.md](../../../kit/usage/harness-guide.md)
  for the verification sequence.
