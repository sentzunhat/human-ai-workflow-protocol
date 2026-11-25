# Plan reusable customization guidance for HAWP tool clients

**Backlog ID (Legacy):** — (UUID-native item)

**UUID:** `45869710-4436-4edf-99ad-22963c1f5878`

**Type:** improvement

**Reported:** 2026-10-24

**Status:** `plan-ready`

---

## Input (verbatim)

> After b152c56c verifies the priority Codex, GitHub Copilot, and Cursor setup, plan a separate later-release effort for reusable HAWP provider customization guidance: prompts and instructions, skills, agents and tool access, discovery/invocation, and setup/validation. Include Claude Code as an additional HAWP tool-host client in the compatibility inventory, distinct from Anthropic Claude API model intelligence. Distinguish shared behavior from client-specific formats and locations; do not duplicate completed provider behavior parity work 5b6d4e21. Keep PRs/release slices small, make no version lock, and do not add runtime capabilities outside separately approved slices.

## Intake Summary

Plan a later, separately reviewable HAWP provider-guidance effort after MCP
setup and live validation for Codex, GitHub Copilot, and Cursor are complete in
`b152c56c`. The goal is to make HAWP's reusable task guidance portable while
being truthful about provider-specific formats, file locations, discovery,
invocation, and tool/approval behavior.

## Current Context

- `core/providers/shared/behaviors/` is the canonical source for shared
  provider-neutral behavior. Completed item `5b6d4e21` already propagated shared
  agent behaviors across provider overlays; this follow-on must not repeat it.
- HAWP maintains provider-specific packs under `core/providers/`, generated
  overlays under `distribution/generated/`, and repository-level Copilot
  customizations such as `.github/agents/`, `.github/prompts/`, and
  `.github/skills/`.
- Active item `b152c56c` covers MCP server setup, tool visibility, and approval
  safeguards. The user now prioritizes live verification for Codex, GitHub
  Copilot, and Cursor. Keep this new customization guidance out of its PR.
- What to Ship's existing HAWP project has been updated through the user's
  Chrome session with draft lanes `v0.0.25`, `v0.0.26`, `v0.0.27`, `v0.1.0`,
  and `Post-v0.1.0 — intake elicitation decision`. It is saved on this device;
  release scope remains unlocked.
- Keep this effort in a separate later release after `b152c56c`'s three
  provider checks; schedule it after `v0.1.0` as a distinct future lane. Leave
  its version unassigned and keep it separate from the post-v0.1.0 elicitation
  release.

## Initial Analysis

**Directly verified:**

- `5b6d4e21` is closed with evidence that shared behavioral guidance was
  propagated across providers; it does not establish a compatibility matrix
  for prompt, skill, or agent file formats and client discovery.
- HAWP has shared provider behavior sources, provider-specific overlays,
  Copilot prompts and skills, and a generated HAWP custom agent.
- `b152c56c` is active. Its live-test scope has been explicitly expanded to
  Codex, GitHub Copilot, and Cursor.
- What to Ship's existing HAWP project has been updated through the user's
  Chrome session with draft lanes `v0.0.25`, `v0.0.26`, `v0.0.27`, `v0.1.0`,
  and `Post-v0.1.0 — intake elicitation decision`. The release scope remains
  unlocked. `c8d9e1cb` stays in the post-v0.1.0 lane; `429e075e` remains
  release-unassigned.

**Inferred (not yet proven):**

- Some prompt and skill content can share provider-neutral task intent, while
  metadata, paths, discovery, invocation, and tool access differ by client.
  Reuse should preserve these differences rather than force a universal format.
- Provider-specific behavior claims must be grounded in current primary
  documentation and a minimal live client smoke, particularly for Cursor.

**Likely scope:**

- Produce a source-backed compatibility matrix for Codex, GitHub Copilot,
  Cursor, and Claude Code covering instructions, prompts, skills, agent
  definitions, MCP tool visibility, approval, discovery, invocation, and
  project/user configuration.
- Identify which guidance belongs in `core/providers/shared/behaviors/`, which
  belongs in provider-owned packs, and which belongs in repository docs or
  generated output. Include a source-to-generated-file map.
- Define portable authoring rules for each customization category without
  adding a HAWP runtime, configuration schema, or universal abstraction unless
  a separately reviewed decision supports one.
- Add concise setup, troubleshooting, discovery, invocation, and validation
  examples for the priority providers. Mark unsupported, client-managed, and
  unverified behavior explicitly.
- Keep implementation reviewable in category-sized PR slices: (1) prompt and
  instruction guidance, (2) skill discovery and invocation, and (3) agent/tool
  access plus setup/validation guidance. Regenerate overlays only where a
  canonical source requires generated outputs.
- Attach provider-specific validation evidence to its slice. Do not claim
  general support from generated files alone.
- Keep the priority live setup-validation set for `b152c56c` at Codex, GitHub
  Copilot, and Cursor. `v0.1.0` separately plans Claude Code as an HAWP
  tool-host client; it is not the Claude API model backend. Include Claude Code
  in later reusable guidance as a distinct client behavior/format row.

## Risk + Review Gate

**Risk:** medium

**Gate:** This planning item is approved for investigation and compatibility
mapping. Review each category-sized implementation slice before it changes
shared provider sources or generated files. Preserve manual approval for
write-capable MCP tools. Do not assign a release version or modify client
configuration during planning.

## Backlog + Plan Link

**Status now:** plan-ready

**Plan file:** work/active/45869710/plan.md

## Dependencies and release sequence

1. **Current release / current PR:** finish `b152c56c` for Codex, GitHub
   Copilot, and Cursor. Do not add general prompt/skill portability work to
   PR #46.
2. **Later release, first slice:** complete the provider compatibility/source
   inventory and land prompt/instruction portability guidance as a small
   documentation and provider-source PR.
3. **Later release, second slice:** document skill source placement,
   discovery, invocation, and provider-specific support in its own small PR.
4. **Later release, third slice:** document agent formats, tool visibility,
   approval boundaries, and setup/validation examples for the priority three.
   Include generated output only where canonical sources require it.

These are ordered candidates, not locked release commitments. Place the
slices in a separate draft release after `v0.1.0` and record the dependency on
`b152c56c`. Keep each release small and do not bundle these categories into the MCP setup,
provider-parity/usage, or elicitation releases.

## Plan

### Slice 0 - Compatibility inventory and authoring rules

- [ ] Record provider versions/surfaces and cite current primary documentation
  for Codex, GitHub Copilot, and Cursor.
- [ ] Build a matrix for project instructions, prompts, skills, agent
  definitions, MCP setup/tool visibility, approval, discovery, and invocation.
- [ ] Map canonical shared sources, provider-specific source packs, generated
  output paths, and repository-local overrides.
- [ ] Mark each matrix cell shared, provider-specific, client-managed,
  unsupported, or unverified; distinguish static file evidence from live proof.
- [ ] Define a portable-content rule: share task intent and safety contract;
  preserve provider metadata, paths, discovery, and invocation in provider
  adapters and examples.

### Slice 1 - Prompt and instruction guidance

- [ ] Identify prompt/instruction source files and generated overlays for the
  priority three; identify stale paths and duplicated sources.
- [ ] Document how to write provider-neutral task guidance and where each
  provider expects repository- or user-level instruction/prompt files.
- [ ] Include one minimal example expressing the same task intent in supported
  provider formats, with client differences labeled.
- [ ] Add source-to-generated parity checks where overlays are generated; do
  not add copies solely for cosmetic uniformity.

### Slice 2 - Skill guidance

- [ ] Inventory skill discovery conventions, directory scope, metadata needs,
  and invocation semantics using current primary docs and live evidence where
  available.
- [ ] Define how HAWP skills are authored for reuse and what provider-specific
  wrappers or metadata are required.
- [ ] Document how users discover, invoke, and troubleshoot a HAWP skill in
  Codex, Copilot, and Cursor; state unsupported behavior plainly.
- [ ] Add a small valid example and validation check for any generated skill
  metadata or provider adapter introduced by the implementation slice.

### Slice 3 - Agents, tools, setup, and validation

- [ ] Compare agent definition models, tool selection syntax, MCP server
  association, project/user scope, and approval behavior across providers.
- [ ] Keep tool availability separate from approval. Never translate an
  availability list into a write-tool auto-approval grant.
- [ ] Document a repeatable setup and verification checklist per provider:
  configured, connected, expected tools visible, read-only validation result,
  and approval boundary observed without executing a write.
- [ ] Reuse live Codex/Copilot/Cursor evidence from `b152c56c`; record any new
  version-sensitive check with client version and exact observed surface.
- [ ] Sync canonical provider docs and generated outputs; run focused checks,
  HAWP validation, and link checks.

### Slice 4 - Release and closeout

- [ ] Review each category-sized PR independently and keep unrelated MCP
  runtime/server changes out.
- [ ] Align `BACKLOG.md`, provider guides, release notes/plans, and What to Ship
  only after the correct HAWP project/release is selected.
- [ ] Record direct evidence and remaining provider gaps; close only when the
  promised three-provider guidance is accurate and generated files validate.

## Options considered

1. **One broad cross-provider PR.** Rejected: prompts, skills, and agents have
   different discovery and invocation contracts; one large change would hide
   which category and provider is actually proven.
2. **One work item per provider immediately.** Deferred: first identify which
   categories need provider-specific implementation. Duplicated provider plans
   before that comparison risk tracking the same shared-source change three
   times.
3. **One coordination plan with category-sized PR/release slices.**
   Recommended: keep one owner for the compatibility map and split changes by
   prompt/instruction, skills, and agents/tool/setup. Create provider-specific
   successor items only if the inventory shows materially different work.

## Verification

- Compatibility matrix cites primary documentation and separates direct
  evidence from inference.
- Each setup and usage claim names the provider and scope; unsupported and
  unverified cases are visible.
- Shared behavior changes originate in canonical source paths and generated
  outputs are synchronized with repository tooling.
- Write-capable MCP tools remain subject to provider approval; no auto-approval
  is introduced through tool-availability configuration.
- Implementation slices pass focused provider/generation tests, `go test ./...`,
  HAWP work validation, link validation, and `git diff --check`.
- What to Ship records are updated only in the selected HAWP project. No release
  is locked and no version is assigned by this plan.

## Investigation outcome

This work is distinct from completed shared behavior parity (`5b6d4e21`) and
active MCP setup/allowlisting (`b152c56c`). Recommended planning unit: one
compatibility matrix with separately reviewable prompt/instruction, skill,
and agent/tool/setup slices. Create additional provider-specific work items
only if the inventory demonstrates that the work cannot be implemented and
verified within those category slices.

## Review gate

Begin the compatibility inventory after `b152c56c` completes live MCP provider
proof for the priority three. Review the matrix and proposed release split
before implementation. Do not infer a release number from historical
`v0.0.25` notes.
