# Provider MCP setup and tool availability allowlists

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `b152c56c-253e-4a48-a970-231b1764fa84`
**Type:** improvement
**Reported:** 2026-10-16

---

## Input (verbatim)

> Update HAWP MCP provider configuration so HAWP can set up every supported provider and configure per-tool availability allowlists where the client supports them. Preserve manual approval for write-capable tools. Verify Codex and VS Code GitHub Copilot only; document unsupported or client-managed allowlists for other providers.

## Intake Summary

The provider configuration command already creates repository-scoped MCP server
entries for Claude Code, Cursor, Codex, and VS Code GitHub Copilot; Continue
prints a snippet for the user's profile config. Codex's `enabled_tools` field
sets availability. VS Code supports a custom agent with an explicit `tools`
list, which can scope HAWP tools without changing approval behavior. Similar
allowlist terminology in Claude and Cursor refers to auto-approval, so HAWP must
not write it as a substitute for tool visibility.

## Current Context

- `librarian/src/internal/platform/mcp/configure/config.go` dispatches the
  supported provider configurations. `--provider all` expands to Claude,
  Cursor, Continue, Codex, and GitHub Copilot.
- Codex config already enables all seven HAWP tools through `enabled_tools`.
- VS Code's provider config is `.vscode/mcp.json`. The current VS Code guide
  documents custom-agent frontmatter `tools` entries and the `<server>/*`
  notation; tool-call approval is a separate client decision.
- Claude and Cursor have approval rules with allowlist names. Automatically
  populating them could preapprove write-capable HAWP tools such as
  `hawp_work_new` or `hawp_work_doc`.
- Continue config is user-scoped (`~/.continue/config.yaml`) and is not
  modified by the repository command.
- Earlier live verification scope was VS Code GitHub Copilot and Codex. On
  2026-10-24, the user made Codex, GitHub Copilot, and Cursor the priority
  providers for setup and live validation. This later direction supersedes
  the earlier two-provider limit.

## Initial Analysis

**Directly verified:**

- `./.hawp/bin/hawp mcp configure --provider all` ran successfully and emitted
  setup for all five named providers; Continue remains a printed user-config
  block.
- `codex mcp get hawp` reports the repository-scoped HAWP server enabled and
  lists all seven HAWP tools in `enabled_tools`.
- A Codex-hosted `hawp_work_validate` MCP call passed for this repository:
  kit/work checks passed and local links were valid across 149 Markdown files.
- The HAWP VS Code workspace has `.vscode/mcp.json`; after the user approved
  the per-session confirmation, Copilot called `hawp_work_validate` through
  MCP and validation passed. The generated custom-agent tool selection was
  not independently exercised in a HAWP agent session.
- Official VS Code documentation supports a custom agent's `tools` field for
  MCP tool selection and separately describes server enablement and tool-call
  trust/approval.

**Inferred (not yet proven):**

- A generated, repo-local VS Code custom agent can make HAWP's tool visibility
  repeatable without changing workspace-wide approval settings.
- Exact HAWP tool identifiers in the custom-agent allowlist still require
  client verification after generating the file.

**Likely scope:**

- Generate a Copilot custom agent in `.github/agents/` with only HAWP's seven
  MCP tools listed and instructions that preserve call approvals.
- Preflight the target path and refuse to overwrite an unrelated existing
  custom agent file.
- Keep Codex's existing tool allowlist intact; clarify other providers'
  client-managed behavior in MCP setup documentation.
- Do not write auto-approval rules or mutate user-level Continue config.
- Verify Codex, GitHub Copilot, and Cursor. Use read-only HAWP validation where
  supported and separately observe how each provider handles approval for a
  write-capable operation; do not approve or execute a write merely to test it.

## Risk + Review Gate

**Risk:** medium
**Gate:** User requested provider setup and verification. Keep changes
repo-scoped, preserve unrelated custom agent files, and do not auto-approve
write-capable tools.

## Backlog + Plan Link

**Status now:** in-progress
**Plan file:** work/active/b152c56c/plan.md

**Release alignment (2026-10-24):** This is the provider setup feature in the
owner-supplied `v0.0.25 — MCP capabilities and provider setup` snapshot. The
snapshot's feature title and acceptance currently name Codex and Copilot; the
user's later priority requires Codex, GitHub Copilot, and Cursor. Update the
What to Ship feature to include Cursor when the HAWP project is writable there.
Until then, this HAWP plan is the current record of the expanded three-provider
scope. The release stays a draft; no version is locked or released here.

**Release alignment correction (2026-10-25):** The existing HAWP project in
What to Ship was writable through the user's Chrome session. The `v0.0.25`
outcome and provider feature now name Codex, GitHub Copilot, and Cursor, with
Copilot's effective tool list/approval and Cursor's setup/tool/approval checks
still open. Draft scope remains unlocked.

## Next Step

- [x] Investigation recorded above (required before planning)
- [x] Write or update the plan file
- [x] Move backlog status accordingly

## Plan

1. [x] Add a generated HAWP-only VS Code agent allowlist with safe path checks,
   preserving manual tool approval.
2. [x] Keep the existing Codex `enabled_tools` allowlist and update provider
   setup guidance with the difference between availability and auto-approval.
3. [x] Verify Codex with its repo config and a read-only HAWP MCP validation.
4. [x] Run focused configuration tests and HAWP consistency checks.
5. [x] Verify Copilot's HAWP tool call after the user approves the per-session
   permission prompt.
6. [ ] In the already-selected fresh HAWP chat, inspect the live Tools list
   and approval behavior after refreshing the generated agent. Do not infer
   them from the file or ask the user to select the agent again.
7. [ ] Verify HAWP setup in a live Cursor session: server connection, available
   HAWP tools, and the client approval boundary for write-capable calls.

## Three-client MCP pilot (2026-10-25)

The user requested a small live pilot in Codex, GitHub Copilot, and Cursor,
with HAWP's binary CLI used for repo-scoped setup and client prompts approved
for pilot tool calls. Treat client visibility and tool-call approval as
separate controls: configuration makes tools available; it must not silently
pre-approve write-capable calls.

### Pilot procedure

- [x] Run `.hawp/bin/hawp mcp configure --repo-root <repo-root> --provider codex --provider github --provider cursor`; the `github` selector configures the repo-local VS Code/Copilot MCP entry. Keep other provider settings and normal approvals intact.
- [ ] Restart or refresh each client as required; record client/version, HAWP server connection, and the effective visible HAWP tool list.
- [ ] In each client, approve and run the bounded read-only pilot calls: `hawp_search` for a fixed synthetic query and `hawp_work_validate` for this repository. Run resource read/prompt get only where the client actually exposes them.
- [ ] Record success/error, retries, response counts/sizes, and whether any capability is listed but not invokable. Do not call write-capable tools for this pilot.
- [ ] For `hawp_search`, record exact byte/character sizes where available; label token figures as estimates. Record candidate items before context shaping, items used/dropped, returned block size and its estimate where the response exposes them.
- [ ] Measure only the HAWP query/tool input and HAWP-returned context. The provider's full system/main prompt is client-owned and unavailable to the server; use a fixed synthetic evaluation prompt for a separate estimate if needed, and never capture a real private conversation prompt to fill the gap.
- [ ] Keep the pilot descriptive. Client preference and fallback comparison are tracked separately in `b921093c` for v0.0.26.

### Provider continuation checkpoint (2026-10-25)

- [x] Re-ran the repo-scoped HAWP binary setup for Codex, GitHub Copilot, and
  Cursor; the command reported writing `.codex/config.toml`,
  `.vscode/mcp.json`, `.github/agents/hawp.agent.md`, and `.cursor/mcp.json`.
- The configure command regenerated `.github/agents/hawp.agent.md` with only
  HAWP MCP tools, replacing the existing VS Code workspace tool scope and
  guidance. Restored the pre-existing `read`, `search`, `edit`, and `execute`
  tools and HAWP workflow guidance, preserving the repo's intended Copilot
  agent surface. `git diff --check` passed after restoration.
- Cursor's existing repository-bound chat reported that the HAWP server was
  absent before this setup. After setup, Cursor's Customize → MCPs inventory
  showed a `hawp` entry scoped to `human-ai-workflow-protocol`, with status
  `Disabled`. Therefore no live Cursor HAWP tool call or approval behavior is
  verified yet.
- The Cursor MCP settings panel was not successfully opened from the app UI;
  do not infer that the server was enabled or restart/reload completed.
- A follow-up Cursor chat, after repo-scoped configuration was written, again
  reported no HAWP namespace/tools and ran neither `hawp_search` nor
  `hawp_work_validate`; it reported no approval prompt because no HAWP call
  was available. The Customize → MCPs list still showed the repository's
  `hawp` server as `Disabled`. Attempts to open that entry's controls were
  routed to Cursor's menu, so no setting was changed.
- The currently open VS Code Copilot session is configured with permission
  mode `Allow all`. No further Copilot call was made in that session because
  it does not establish the manual per-call approval boundary required by this
  pilot. Effective HAWP tool visibility and approval behavior remain unverified
  in a suitable session.
- No write-capable HAWP operation was called. Keep both live client gates open.

### Cursor read-only pilot result (2026-10-25)

- Cursor Customize → MCPs showed the repo-scoped `hawp` connection with 7
  tools and 3 resources enabled. A fresh chat on the
  `human-ai-workflow-protocol` repository then exposed and called HAWP MCP.
- `hawp_search` with the fixed synthetic query `synthetic provider pilot
  read-only search` and `limit: 1` succeeded but returned 0 results and no
  source path. This is a no-hit result, not a search or client failure.
- `hawp_work_validate` succeeded: kit validation passed (3 checks, 0 issues),
  work validation passed (0 issues, 0 warnings), and link checking passed for
  152 Markdown files. Overall all three validations passed.
- No approval prompt appeared for these read-only calls. No write-capable call
  was made, so manual approval behavior for writes remains unverified.
- No resource read or prompt get was called in this bounded two-call check.

### Directly observed measurement boundary

- `librarian/src/internal/platform/mcp/server/tool_search.go` exposes `ChunksUsed`, `ChunksDropped`, `Budget`, and `TokenCount` for context-shaped search. The pipeline currently uses `(len(content)+3)/4` as a token estimate and does not expose all pre/post shaping counters.
- `librarian/src/internal/platform/mcp/server/tools.go` logs `tools/call` events only when opt-in usage logging is enabled. `librarian/src/internal/infrastructure/repositories/usage/store.go` stores request/response byte-derived token estimates. Resource and prompt protocol requests are not included in this tool-call log.
- Provider-reported model tokens, the complete main/system prompt, and model billing are not available from these MCP-server observations.

The durable metrics/report improvements belong to `1baa2747` in v0.0.26;
v0.0.25 records the bounded pilot evidence without claiming provider token
counts or broad client preference.

### Codex pilot checkpoint (2026-10-25)

- [x] Ran the HAWP binary setup for repo-scoped Codex, Copilot (`github`), and Cursor entries using `./.hawp/bin/hawp mcp configure`.
- [x] Through the current Codex HAWP MCP connection, a fixed synthetic `hawp_search` query succeeded in raw and context-shaped modes.
- The controlled query was 41 UTF-8 bytes (11 chars-per-four estimate). Raw mode returned 2 items; the serialized MCP result was 3,090 bytes and the two result contents totaled 2,290 bytes. Context-shaped mode used 2 chunks, dropped 0, and returned 2,268 bytes; the response reported 567 estimated tokens. These are HAWP payload measurements, not provider token counts.
- Opt-in usage logging was enabled with `log_bodies:false`; the query text is still stored by the current logger. The HAWP total moved from 362 to 369 calls during this pilot/checkpoint sequence, which includes tool calls beyond the measured search pair and is not a per-provider count.
- The current Codex session's tool calls succeeded, but this does not prove that the session restarted from the newly written project config. Copilot and Cursor live pilot runs, resource reads, prompt gets, and effective approval behavior remain unverified.
- No main/system prompt size or provider token count was observable from the MCP server. Do not collect a real private conversation prompt; use a fixed synthetic prompt in any future comparison.

### Binary rebuild and provider retest (2026-10-25)

- Rebuilt and installed the local HAWP binary as `0.0.25` with
  `make install VERSION=0.0.25` from `librarian/src`; `.hawp/bin/hawp version`
  reported `0.0.25`. This is a local build/install, not a published release.
- `.hawp/bin/hawp check` passed kit (3 checks, 0 issues), work (0 issues,
  0 warnings), and links (152 Markdown files). `git diff --check` also passed.
- After restarting Cursor, a repository-bound HAWP session exposed the server.
  `hawp_search` for `search index` with limit 1 returned one result at
  `.hawp/kit/examples/mcp-intake-to-work-doc.md`; `hawp_work_validate` passed
  the same three checks. No approval prompt appeared for these read-only calls.
- Cursor `hawp_work_doc` created
  `.hawp/work/notes/2026/10/25/b152c56c/note.md`; a subsequent Cursor
  `hawp_work_validate` passed. No approval prompt appeared for the write call.
  This proves the write tool executed, but does not prove manual approval is
  enforced. Keep the approval gate open and do not claim that boundary passed.
- A direct Codex `hawp_work_doc` call created only the empty evidence scaffold
  at `.hawp/work/evidence/2026/10/25/b152c56c/evidence.md`. This is artifact
  creation evidence, not a recorded successful test payload or an approval
  boundary check. No Codex write-approval prompt was verified.
- The fixed synthetic Cursor search previously recorded in this plan returned
  zero results and no source path. The separate `search index` query above
  returned a result, so the earlier zero-result behavior is query-dependent;
  it is not evidence that the binary fix or search index failed.
- Copilot was not retested in this pass. The only visible VS Code session was
  attached to a different website workspace with unrelated pending changes;
  it was left untouched. Copilot visibility and approval behavior remain open.
- The three-client pilot remains incomplete. Next, verify Copilot from a
  HAWP-bound VS Code session and observe an explicit manual approval boundary
  in each provider before closing the corresponding gate. Keep write-capable
  approvals manual.

## Verification

- `go test ./internal/platform/mcp/configure` passed.
- `go run ./cmd/hawp mcp configure --provider all` completed. It wrote Claude,
  Cursor, Codex, and VS Code config, generated the VS Code HAWP agent, and
  printed Continue's user-scoped config block.
- `codex mcp get hawp` confirms the project server is enabled and its seven
  tools are allowlisted. A read-only HAWP `hawp_work_validate` MCP call passed:
  kit/work checks passed and links were valid across 149 Markdown files.
- `.hawp/bin/hawp work validate` passed with zero issues and one existing
  verification-clarity warning; `links check` passed for 150 Markdown files;
  `git diff --check` passed.
- VS Code Copilot called `hawp-hawp_work_validate` through MCP after the user
  approved the session prompt. Kit validation passed (3 checks, 0 issues); work
  validation passed (0 issues, 1 warning); link validation passed (150
  Markdown files, all local links valid). The generated HAWP custom-agent scope
  still needs a separate session selected explicitly with that agent.

## Scope extension: VS Code workspace tools and HAWP-aware docs (2026-10-22)

### Directly verified

- `librarian/src/internal/platform/mcp/configure/config_agent.go` and the
  generated `.github/agents/hawp.agent.md` enumerate the seven HAWP MCP tools
  but no VS Code workspace tools. `configure_test.go` asserts that allowlist
  and preserves the client confirmation wording.
- `.github/agents/master-builder.agent.md` already has broad VS Code tool
  aliases and `hawp/*`; its HAWP workflow section does not explain when to use
  the MCP tools or how to interpret empty search results.
- `.github/agents/docs-alignment.agent.md` has VS Code workspace tools but no
  HAWP MCP tools.
- `.github/skills/hawp-change-review-and-reference-sync/SKILL.md` and
  `core/providers/.github/prompts/hawp-change-review-and-reference-sync.prompt.md`
  do not specify HAWP MCP usage. The provider prompt can carry a tool allowlist.
- `.github/copilot-instructions.md` points to a prompt path that is absent in
  this workspace; the matching local docs-sync skill exists.
- The HAWP Copilot usage guides describe the generated agent as exposing only
  the seven HAWP MCP tools.

### Decision

- Give the generated HAWP agent the native VS Code `read`, `search`, `edit`,
  and `execute` tools plus the seven explicit HAWP MCP tools. Keep the HAWP MCP
  allowlist explicit and preserve normal client confirmation prompts.
- Keep Master Builder's existing tool scope and add HAWP-first usage guidance.
- Give Docs Alignment and docs sync only the read-oriented HAWP
  `hawp_search` and `hawp_work_validate` tools; their existing workspace tools
  remain available. Do not grant HAWP work-creation tools to a docs audit.
- Update the local skill, provider prompt source, Copilot guidance, and
  affected HAWP usage guides. Do not alter ignored MCP configuration files.

### Plan

- [x] Update the generated-agent source, output message, and tests for the
  seven HAWP tools plus four VS Code workspace tools.
- [x] Add read-oriented HAWP tool guidance to Master Builder, Docs Alignment,
  and docs sync; retain client-managed approval behavior.
- [x] Align the Copilot reference and HAWP setup guides with the generated
  tool allowlist.
- [x] Run the configure tests and canonical HAWP checks; record known
  unrelated validation failures without expanding scope.
- [ ] Verify the actual Tools list and approval behavior in the selected
  Copilot session after the agent definition refresh.
- [ ] Keep the same-name MCP migration preview unresolved until its exact
  effect is visible; make no MCP config changes meanwhile.

### Verification results (2026-10-22)

- `go test ./internal/platform/mcp/configure` and `go test ./...` passed.
- `go run ./cmd/hawp distribution sync` updated 0 of 40 generated files and
  reported generated outputs current.
- `hawp check` did not pass: kit validation passed (3 checks, 0 issues), work
  validation reported 2 issues and 1 warning, and link checking found two
  pre-existing missing backlog targets: `active/2eea565c/plan.md` and
  `active/429e075e/plan.md`.
- Detailed `go run ./cmd/hawp work validate` confirmed those two missing-plan
  issues. Verification clarity reported 309/392 evidence-backed, 73 explicitly
  unproven, and 10 ambiguous. These unrelated backlog records were not changed.
- YAML frontmatter parsing passed for the updated agent, skill, and prompt
  files; `git diff --check` passed.

### Deferred live checks

- The VS Code session's actual post-change Tools list and client approval
  behavior remain unverified; generated frontmatter is not live-session proof.
- The migration preview for the existing `hawp` entry remains unverified.
- No ignored MCP configuration file or downstream consumer was changed.

## Manager continuation update (2026-10-24)

**Directly verified:**

- `codex mcp get hawp` reports the project-scoped local stdio server enabled
  with all seven HAWP tools in `enabled_tools`.
- `hawp_work_validate` through the connected HAWP MCP server passed kit, work,
  and link validation with 0 issues and 0 warnings; connected search returned
  indexed results after the local corpus sync.
- In VS Code, the generated `HAWP` agent is present and selected in the
  current blank Copilot chat. The workspace `hawp` server is enabled but
  stopped; VS Code reports it cannot start before the session runtime is
  created and a message is sent. No post-refresh Copilot MCP call or effective
  tool list was observed in this pass.
- VS Code's Migrations view lists ten workspace prompt-to-skill conversions
  under `.github/prompts/`; it does not show an MCP server migration preview.
  No migration was applied and no MCP config was changed.
- At this checkpoint, live test scope covered Codex and VS Code GitHub Copilot;
  the user's 2026-10-24 direction now adds Cursor. Claude Code receives server
  configuration and Continue receives a user-scoped snippet; those two remain
  setup-supported but outside this item's live verification scope.

**Remaining gate:** Complete the Copilot session runtime and observe the
generated HAWP agent's effective tools and manual approval behavior. If this
requires a Copilot-hosted model request, confirm it is acceptable alongside
the local Ollama model preference. Locate the actual same-name MCP server
migration preview if one exists; the current prompt-to-skill migration is a
separate operation.

## Manager continuation update (2026-10-24, provider scope clarification)

- The user explicitly prioritized Codex, GitHub Copilot, and Cursor for setup
  support and live validation. Cursor's live setup, HAWP tool availability,
  and write-approval boundary are now required before this item can close.
- One Copilot chat message was sent with the user's approval to call only
  `hawp_work_validate`. The VS Code UI remained at `Search Tools` / `Working`
  and returned neither a tool call nor the effective Tools list. Record this as
  a stalled attempt, not successful client proof. The approval covered one
  request; do not retry Copilot without fresh user direction.
- No VS Code MCP migration was applied and no MCP configuration changed. The
  visible Migrations view showed prompt-to-skill conversions, not a same-name
  MCP server migration preview.
- The reusable provider-customization follow-on is `45869710`, planned after
  this item's three-provider MCP setup and validation. No release version is
  locked by this scope clarification.

## Release plan alignment update (2026-10-24)

- Keep this item in `v0.0.25 — MCP capabilities and provider setup` as shown in
  the supplied HAWP What to Ship export. Existing setup and Codex/Copilot
  validation records are partial evidence, not closeout for the full feature.
- The feature acceptance must cover Codex's seven-tool availability list,
  Copilot MCP access plus generated-agent effective tool scope, and Cursor's
  live connection/tool visibility. For all three, observe the write-approval
  boundary without executing a write.
- The Copilot custom-agent live gate remains unresolved; the one authorized
  read-only attempt stalled. Cursor live verification is also unresolved.
- The supplied What to Ship snapshot still says “Codex/Copilot”; this is a
  known release-plan drift to correct in the external project when the
  connector exposes HAWP. No external release data was changed in this pass.
- Keep `45869710` in a later, separate, version-unassigned release lane. Do not
  absorb its prompt/instruction/skill portability scope into this item.

## What to Ship synchronization (2026-10-25)

- Updated the existing HAWP project in Chrome; no duplicate project was made.
- The provider setup feature now includes all three priority clients. Its
  mapped work keeps the earlier Codex evidence complete and Copilot/Cursor
  checks open until observed.
- The project now has draft lanes for `v0.0.26` usage evidence,
  `v0.0.27` Ollama/ONNX alignment, and `v0.1.0` extensible clients/model
  backends. No release was locked or published.
- `v0.1.0` treats Claude Code as a HAWP MCP tool-host client, separate from the
  Anthropic Claude API intelligence backend.

### Copilot release check

- In a HAWP-bound VS Code window, the local Copilot chat showed Default
  permissions and an enabled `hawp` server entry in Configure Tools. A second
  `hawp` entry was disabled. One bounded read-only prompt completed
  `hawp_work_validate` via the `hawp` MCP server.
- This verifies default local chat visibility and invocation for that tool.
  The selected generated HAWP custom agent's effective seven-tool scope,
  resource and prompt access, and write approval remain open.
- Cursor's earlier write probe ran without a prompt. Treat that as a failed
  manual approval check for that session. Codex and Copilot still need
  direct write approval evidence. Use an isolated fixture for any probe
  capable of writing, and stop at the approval prompt when it appears.

### Repository proof before edits

```text
pwd: <repo-root-abs>/human-ai-workflow-protocol
git rev-parse --show-toplevel: <repo-root-abs>/human-ai-workflow-protocol
git rev-parse --show-prefix: (empty)
git status --short:
 M .hawp/work/BACKLOG.md
?? .hawp/work/active/09ee9986/
```

# Provider MCP setup and tool availability allowlists

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `b152c56c-253e-4a48-a970-231b1764fa84`
**Type:** improvement
**Reported:** 2026-10-16

---

## Input (verbatim)

> Update HAWP MCP provider configuration so HAWP can set up every supported provider and configure per-tool availability allowlists where the client supports them. Preserve manual approval for write-capable tools. Verify Codex and VS Code GitHub Copilot only; document unsupported or client-managed allowlists for other providers.

## Intake Summary

The provider configuration command already creates repository-scoped MCP server
entries for Claude Code, Cursor, Codex, and VS Code GitHub Copilot; Continue
prints a snippet for the user's profile config. Codex's `enabled_tools` field
sets availability. VS Code supports a custom agent with an explicit `tools`
list, which can scope HAWP tools without changing approval behavior. Similar
allowlist terminology in Claude and Cursor refers to auto-approval, so HAWP must
not write it as a substitute for tool visibility.

## Current Context

- `librarian/src/internal/platform/mcp/configure/config.go` dispatches the
  supported provider configurations. `--provider all` expands to Claude,
  Cursor, Continue, Codex, and GitHub Copilot.
- Codex config already enables all seven HAWP tools through `enabled_tools`.
- VS Code's provider config is `.vscode/mcp.json`. The current VS Code guide
  documents custom-agent frontmatter `tools` entries and the `<server>/*`
  notation; tool-call approval is a separate client decision.
- Claude and Cursor have approval rules with allowlist names. Automatically
  populating them could preapprove write-capable HAWP tools such as
  `hawp_work_new` or `hawp_work_doc`.
- Continue config is user-scoped (`~/.continue/config.yaml`) and is not
  modified by the repository command.
- Earlier live verification scope was VS Code GitHub Copilot and Codex. On
  2026-10-24, the user made Codex, GitHub Copilot, and Cursor the priority
  providers for setup and live validation. This later direction supersedes
  the earlier two-provider limit.

## Initial Analysis

**Directly verified:**

- `./.hawp/bin/hawp mcp configure --provider all` ran successfully and emitted
  setup for all five named providers; Continue remains a printed user-config
  block.
- `codex mcp get hawp` reports the repository-scoped HAWP server enabled and
  lists all seven HAWP tools in `enabled_tools`.
- A Codex-hosted `hawp_work_validate` MCP call passed for this repository:
  kit/work checks passed and local links were valid across 149 Markdown files.
- The HAWP VS Code workspace has `.vscode/mcp.json`; after the user approved
  the per-session confirmation, Copilot called `hawp_work_validate` through
  MCP and validation passed. The generated custom-agent tool selection was
  not independently exercised in a HAWP agent session.
- Official VS Code documentation supports a custom agent's `tools` field for
  MCP tool selection and separately describes server enablement and tool-call
  trust/approval.

**Inferred (not yet proven):**

- A generated, repo-local VS Code custom agent can make HAWP's tool visibility
  repeatable without changing workspace-wide approval settings.
- Exact HAWP tool identifiers in the custom-agent allowlist still require
  client verification after generating the file.

**Likely scope:**

- Generate a Copilot custom agent in `.github/agents/` with only HAWP's seven
  MCP tools listed and instructions that preserve call approvals.
- Preflight the target path and refuse to overwrite an unrelated existing
  custom agent file.
- Keep Codex's existing tool allowlist intact; clarify other providers'
  client-managed behavior in MCP setup documentation.
- Do not write auto-approval rules or mutate user-level Continue config.
- Verify Codex, GitHub Copilot, and Cursor. Use read-only HAWP validation where
  supported and separately observe how each provider handles approval for a
  write-capable operation; do not approve or execute a write merely to test it.

## Risk + Review Gate

**Risk:** medium
**Gate:** User requested provider setup and verification. Keep changes
repo-scoped, preserve unrelated custom agent files, and do not auto-approve
write-capable tools.

## Backlog + Plan Link

**Status now:** in-progress
**Plan file:** work/active/b152c56c/plan.md

**Release alignment (2026-10-24):** This is the provider setup feature in the
owner-supplied `v0.0.25 — MCP capabilities and provider setup` snapshot. The
snapshot's feature title and acceptance currently name Codex and Copilot; the
user's later priority requires Codex, GitHub Copilot, and Cursor. Update the
What to Ship feature to include Cursor when the HAWP project is writable there.
Until then, this HAWP plan is the current record of the expanded three-provider
scope. The release stays a draft; no version is locked or released here.

**Release alignment correction (2026-10-25):** The existing HAWP project in
What to Ship was writable through the user's Chrome session. The `v0.0.25`
outcome and provider feature now name Codex, GitHub Copilot, and Cursor, with
Copilot's effective tool list/approval and Cursor's setup/tool/approval checks
still open. Draft scope remains unlocked.

## Next Step

- [x] Investigation recorded above (required before planning)
- [x] Write or update the plan file
- [x] Move backlog status accordingly

## Plan

1. [x] Add a generated HAWP-only VS Code agent allowlist with safe path checks,
   preserving manual tool approval.
2. [x] Keep the existing Codex `enabled_tools` allowlist and update provider
   setup guidance with the difference between availability and auto-approval.
3. [x] Verify Codex with its repo config and a read-only HAWP MCP validation.
4. [x] Run focused configuration tests and HAWP consistency checks.
5. [x] Verify Copilot's HAWP tool call after the user approves the per-session
   permission prompt.
6. [ ] In the already-selected fresh HAWP chat, inspect the live Tools list
   and approval behavior after refreshing the generated agent. Do not infer
   them from the file or ask the user to select the agent again.
7. [ ] Verify HAWP setup in a live Cursor session: server connection, available
   HAWP tools, and the client approval boundary for write-capable calls.

## Three-client MCP pilot (2026-10-25)

The user requested a small live pilot in Codex, GitHub Copilot, and Cursor,
with HAWP's binary CLI used for repo-scoped setup and client prompts approved
for pilot tool calls. Treat client visibility and tool-call approval as
separate controls: configuration makes tools available; it must not silently
pre-approve write-capable calls.

### Pilot procedure

- [x] Run `.hawp/bin/hawp mcp configure --repo-root <repo-root> --provider codex --provider github --provider cursor`; the `github` selector configures the repo-local VS Code/Copilot MCP entry. Keep other provider settings and normal approvals intact.
- [ ] Restart or refresh each client as required; record client/version, HAWP server connection, and the effective visible HAWP tool list.
- [ ] In each client, approve and run the bounded read-only pilot calls: `hawp_search` for a fixed synthetic query and `hawp_work_validate` for this repository. Run resource read/prompt get only where the client actually exposes them.
- [ ] Record success/error, retries, response counts/sizes, and whether any capability is listed but not invokable. Do not call write-capable tools for this pilot.
- [ ] For `hawp_search`, record exact byte/character sizes where available; label token figures as estimates. Record candidate items before context shaping, items used/dropped, returned block size and its estimate where the response exposes them.
- [ ] Measure only the HAWP query/tool input and HAWP-returned context. The provider's full system/main prompt is client-owned and unavailable to the server; use a fixed synthetic evaluation prompt for a separate estimate if needed, and never capture a real private conversation prompt to fill the gap.
- [ ] Keep the pilot descriptive. Client preference and fallback comparison are tracked separately in `b921093c` for v0.0.26.

### Provider continuation checkpoint (2026-10-25)

- [x] Re-ran the repo-scoped HAWP binary setup for Codex, GitHub Copilot, and
  Cursor; the command reported writing `.codex/config.toml`,
  `.vscode/mcp.json`, `.github/agents/hawp.agent.md`, and `.cursor/mcp.json`.
- The configure command regenerated `.github/agents/hawp.agent.md` with only
  HAWP MCP tools, replacing the existing VS Code workspace tool scope and
  guidance. Restored the pre-existing `read`, `search`, `edit`, and `execute`
  tools and HAWP workflow guidance, preserving the repo's intended Copilot
  agent surface. `git diff --check` passed after restoration.
- Cursor's existing repository-bound chat reported that the HAWP server was
  absent before this setup. After setup, Cursor's Customize → MCPs inventory
  showed a `hawp` entry scoped to `human-ai-workflow-protocol`, with status
  `Disabled`. Therefore no live Cursor HAWP tool call or approval behavior is
  verified yet.
- The Cursor MCP settings panel was not successfully opened from the app UI;
  do not infer that the server was enabled or restart/reload completed.
- A follow-up Cursor chat, after repo-scoped configuration was written, again
  reported no HAWP namespace/tools and ran neither `hawp_search` nor
  `hawp_work_validate`; it reported no approval prompt because no HAWP call
  was available. The Customize → MCPs list still showed the repository's
  `hawp` server as `Disabled`. Attempts to open that entry's controls were
  routed to Cursor's menu, so no setting was changed.
- The currently open VS Code Copilot session is configured with permission
  mode `Allow all`. No further Copilot call was made in that session because
  it does not establish the manual per-call approval boundary required by this
  pilot. Effective HAWP tool visibility and approval behavior remain unverified
  in a suitable session.
- No write-capable HAWP operation was called. Keep both live client gates open.

### Cursor read-only pilot result (2026-10-25)

- Cursor Customize → MCPs showed the repo-scoped `hawp` connection with 7
  tools and 3 resources enabled. A fresh chat on the
  `human-ai-workflow-protocol` repository then exposed and called HAWP MCP.
- `hawp_search` with the fixed synthetic query `synthetic provider pilot
  read-only search` and `limit: 1` succeeded but returned 0 results and no
  source path. This is a no-hit result, not a search or client failure.
- `hawp_work_validate` succeeded: kit validation passed (3 checks, 0 issues),
  work validation passed (0 issues, 0 warnings), and link checking passed for
  152 Markdown files. Overall all three validations passed.
- No approval prompt appeared for these read-only calls. No write-capable call
  was made, so manual approval behavior for writes remains unverified.
- No resource read or prompt get was called in this bounded two-call check.

### Directly observed measurement boundary

- `librarian/src/internal/platform/mcp/server/tool_search.go` exposes `ChunksUsed`, `ChunksDropped`, `Budget`, and `TokenCount` for context-shaped search. The pipeline currently uses `(len(content)+3)/4` as a token estimate and does not expose all pre/post shaping counters.
- `librarian/src/internal/platform/mcp/server/tools.go` logs `tools/call` events only when opt-in usage logging is enabled. `librarian/src/internal/infrastructure/repositories/usage/store.go` stores request/response byte-derived token estimates. Resource and prompt protocol requests are not included in this tool-call log.
- Provider-reported model tokens, the complete main/system prompt, and model billing are not available from these MCP-server observations.

The durable metrics/report improvements belong to `1baa2747` in v0.0.26;
v0.0.25 records the bounded pilot evidence without claiming provider token
counts or broad client preference.

### Codex pilot checkpoint (2026-10-25)

- [x] Ran the HAWP binary setup for repo-scoped Codex, Copilot (`github`), and Cursor entries using `./.hawp/bin/hawp mcp configure`.
- [x] Through the current Codex HAWP MCP connection, a fixed synthetic `hawp_search` query succeeded in raw and context-shaped modes.
- The controlled query was 41 UTF-8 bytes (11 chars-per-four estimate). Raw mode returned 2 items; the serialized MCP result was 3,090 bytes and the two result contents totaled 2,290 bytes. Context-shaped mode used 2 chunks, dropped 0, and returned 2,268 bytes; the response reported 567 estimated tokens. These are HAWP payload measurements, not provider token counts.
- Opt-in usage logging was enabled with `log_bodies:false`; the query text is still stored by the current logger. The HAWP total moved from 362 to 369 calls during this pilot/checkpoint sequence, which includes tool calls beyond the measured search pair and is not a per-provider count.
- The current Codex session's tool calls succeeded, but this does not prove that the session restarted from the newly written project config. Copilot and Cursor live pilot runs, resource reads, prompt gets, and effective approval behavior remain unverified.
- No main/system prompt size or provider token count was observable from the MCP server. Do not collect a real private conversation prompt; use a fixed synthetic prompt in any future comparison.

### Binary rebuild and provider retest (2026-10-25)

- Rebuilt and installed the local HAWP binary as `0.0.25` with
  `make install VERSION=0.0.25` from `librarian/src`; `.hawp/bin/hawp version`
  reported `0.0.25`. This is a local build/install, not a published release.
- `.hawp/bin/hawp check` passed kit (3 checks, 0 issues), work (0 issues,
  0 warnings), and links (152 Markdown files). `git diff --check` also passed.
- After restarting Cursor, a repository-bound HAWP session exposed the server.
  `hawp_search` for `search index` with limit 1 returned one result at
  `.hawp/kit/examples/mcp-intake-to-work-doc.md`; `hawp_work_validate` passed
  the same three checks. No approval prompt appeared for these read-only calls.
- Cursor `hawp_work_doc` created
  `.hawp/work/notes/2026/10/25/b152c56c/note.md`; a subsequent Cursor
  `hawp_work_validate` passed. No approval prompt appeared for the write call.
  This proves the write tool executed, but does not prove manual approval is
  enforced. Keep the approval gate open and do not claim that boundary passed.
- A direct Codex `hawp_work_doc` call created only the empty evidence scaffold
  at `.hawp/work/evidence/2026/10/25/b152c56c/evidence.md`. This is artifact
  creation evidence, not a recorded successful test payload or an approval
  boundary check. No Codex write-approval prompt was verified.
- The fixed synthetic Cursor search previously recorded in this plan returned
  zero results and no source path. The separate `search index` query above
  returned a result, so the earlier zero-result behavior is query-dependent;
  it is not evidence that the binary fix or search index failed.
- Copilot was not retested in this pass. The only visible VS Code session was
  attached to a different website workspace with unrelated pending changes;
  it was left untouched. Copilot visibility and approval behavior remain open.
- The three-client pilot remains incomplete. Next, verify Copilot from a
  HAWP-bound VS Code session and observe an explicit manual approval boundary
  in each provider before closing the corresponding gate. Keep write-capable
  approvals manual.

## Verification

- `go test ./internal/platform/mcp/configure` passed.
- `go run ./cmd/hawp mcp configure --provider all` completed. It wrote Claude,
  Cursor, Codex, and VS Code config, generated the VS Code HAWP agent, and
  printed Continue's user-scoped config block.
- `codex mcp get hawp` confirms the project server is enabled and its seven
  tools are allowlisted. A read-only HAWP `hawp_work_validate` MCP call passed:
  kit/work checks passed and links were valid across 149 Markdown files.
- `.hawp/bin/hawp work validate` passed with zero issues and one existing
  verification-clarity warning; `links check` passed for 150 Markdown files;
  `git diff --check` passed.
- VS Code Copilot called `hawp-hawp_work_validate` through MCP after the user
  approved the session prompt. Kit validation passed (3 checks, 0 issues); work
  validation passed (0 issues, 1 warning); link validation passed (150
  Markdown files, all local links valid). The generated HAWP custom-agent scope
  still needs a separate session selected explicitly with that agent.

## Scope extension: VS Code workspace tools and HAWP-aware docs (2026-10-22)

### Directly verified

- `librarian/src/internal/platform/mcp/configure/config_agent.go` and the
  generated `.github/agents/hawp.agent.md` enumerate the seven HAWP MCP tools
  but no VS Code workspace tools. `configure_test.go` asserts that allowlist
  and preserves the client confirmation wording.
- `.github/agents/master-builder.agent.md` already has broad VS Code tool
  aliases and `hawp/*`; its HAWP workflow section does not explain when to use
  the MCP tools or how to interpret empty search results.
- `.github/agents/docs-alignment.agent.md` has VS Code workspace tools but no
  HAWP MCP tools.
- `.github/skills/hawp-change-review-and-reference-sync/SKILL.md` and
  `core/providers/.github/prompts/hawp-change-review-and-reference-sync.prompt.md`
  do not specify HAWP MCP usage. The provider prompt can carry a tool allowlist.
- `.github/copilot-instructions.md` points to a prompt path that is absent in
  this workspace; the matching local docs-sync skill exists.
- The HAWP Copilot usage guides describe the generated agent as exposing only
  the seven HAWP MCP tools.

### Decision

- Give the generated HAWP agent the native VS Code `read`, `search`, `edit`,
  and `execute` tools plus the seven explicit HAWP MCP tools. Keep the HAWP MCP
  allowlist explicit and preserve normal client confirmation prompts.
- Keep Master Builder's existing tool scope and add HAWP-first usage guidance.
- Give Docs Alignment and docs sync only the read-oriented HAWP
  `hawp_search` and `hawp_work_validate` tools; their existing workspace tools
  remain available. Do not grant HAWP work-creation tools to a docs audit.
- Update the local skill, provider prompt source, Copilot guidance, and
  affected HAWP usage guides. Do not alter ignored MCP configuration files.

### Plan

- [x] Update the generated-agent source, output message, and tests for the
  seven HAWP tools plus four VS Code workspace tools.
- [x] Add read-oriented HAWP tool guidance to Master Builder, Docs Alignment,
  and docs sync; retain client-managed approval behavior.
- [x] Align the Copilot reference and HAWP setup guides with the generated
  tool allowlist.
- [x] Run the configure tests and canonical HAWP checks; record known
  unrelated validation failures without expanding scope.
- [ ] Verify the actual Tools list and approval behavior in the selected
  Copilot session after the agent definition refresh.
- [ ] Keep the same-name MCP migration preview unresolved until its exact
  effect is visible; make no MCP config changes meanwhile.

### Verification results (2026-10-22)

- `go test ./internal/platform/mcp/configure` and `go test ./...` passed.
- `go run ./cmd/hawp distribution sync` updated 0 of 40 generated files and
  reported generated outputs current.
- `hawp check` did not pass: kit validation passed (3 checks, 0 issues), work
  validation reported 2 issues and 1 warning, and link checking found two
  pre-existing missing backlog targets: `active/2eea565c/plan.md` and
  `active/429e075e/plan.md`.
- Detailed `go run ./cmd/hawp work validate` confirmed those two missing-plan
  issues. Verification clarity reported 309/392 evidence-backed, 73 explicitly
  unproven, and 10 ambiguous. These unrelated backlog records were not changed.
- YAML frontmatter parsing passed for the updated agent, skill, and prompt
  files; `git diff --check` passed.

### Deferred live checks

- The VS Code session's actual post-change Tools list and client approval
  behavior remain unverified; generated frontmatter is not live-session proof.
- The migration preview for the existing `hawp` entry remains unverified.
- No ignored MCP configuration file or downstream consumer was changed.

## Manager continuation update (2026-10-24)

**Directly verified:**

- `codex mcp get hawp` reports the project-scoped local stdio server enabled
  with all seven HAWP tools in `enabled_tools`.
- `hawp_work_validate` through the connected HAWP MCP server passed kit, work,
  and link validation with 0 issues and 0 warnings; connected search returned
  indexed results after the local corpus sync.
- In VS Code, the generated `HAWP` agent is present and selected in the
  current blank Copilot chat. The workspace `hawp` server is enabled but
  stopped; VS Code reports it cannot start before the session runtime is
  created and a message is sent. No post-refresh Copilot MCP call or effective
  tool list was observed in this pass.
- VS Code's Migrations view lists ten workspace prompt-to-skill conversions
  under `.github/prompts/`; it does not show an MCP server migration preview.
  No migration was applied and no MCP config was changed.
- At this checkpoint, live test scope covered Codex and VS Code GitHub Copilot;
  the user's 2026-10-24 direction now adds Cursor. Claude Code receives server
  configuration and Continue receives a user-scoped snippet; those two remain
  setup-supported but outside this item's live verification scope.

**Remaining gate:** Complete the Copilot session runtime and observe the
generated HAWP agent's effective tools and manual approval behavior. If this
requires a Copilot-hosted model request, confirm it is acceptable alongside
the local Ollama model preference. Locate the actual same-name MCP server
migration preview if one exists; the current prompt-to-skill migration is a
separate operation.

## Manager continuation update (2026-10-24, provider scope clarification)

- The user explicitly prioritized Codex, GitHub Copilot, and Cursor for setup
  support and live validation. Cursor's live setup, HAWP tool availability,
  and write-approval boundary are now required before this item can close.
- One Copilot chat message was sent with the user's approval to call only
  `hawp_work_validate`. The VS Code UI remained at `Search Tools` / `Working`
  and returned neither a tool call nor the effective Tools list. Record this as
  a stalled attempt, not successful client proof. The approval covered one
  request; do not retry Copilot without fresh user direction.
- No VS Code MCP migration was applied and no MCP configuration changed. The
  visible Migrations view showed prompt-to-skill conversions, not a same-name
  MCP server migration preview.
- The reusable provider-customization follow-on is `45869710`, planned after
  this item's three-provider MCP setup and validation. No release version is
  locked by this scope clarification.

## Release plan alignment update (2026-10-24)

- Keep this item in `v0.0.25 — MCP capabilities and provider setup` as shown in
  the supplied HAWP What to Ship export. Existing setup and Codex/Copilot
  validation records are partial evidence, not closeout for the full feature.
- The feature acceptance must cover Codex's seven-tool availability list,
  Copilot MCP access plus generated-agent effective tool scope, and Cursor's
  live connection/tool visibility. For all three, observe the write-approval
  boundary without executing a write.
- The Copilot custom-agent live gate remains unresolved; the one authorized
  read-only attempt stalled. Cursor live verification is also unresolved.
- The supplied What to Ship snapshot still says “Codex/Copilot”; this is a
  known release-plan drift to correct in the external project when the
  connector exposes HAWP. No external release data was changed in this pass.
- Keep `45869710` in a later, separate, version-unassigned release lane. Do not
  absorb its prompt/instruction/skill portability scope into this item.

## What to Ship synchronization (2026-10-25)

- Updated the existing HAWP project in Chrome; no duplicate project was made.
- The provider setup feature now includes all three priority clients. Its
  mapped work keeps the earlier Codex evidence complete and Copilot/Cursor
  checks open until observed.
- The project now has draft lanes for `v0.0.26` usage evidence,
  `v0.0.27` Ollama/ONNX alignment, and `v0.1.0` extensible clients/model
  backends. No release was locked or published.
- `v0.1.0` treats Claude Code as a HAWP MCP tool-host client, separate from the
  Anthropic Claude API intelligence backend.

### Copilot release check

- In a HAWP-bound VS Code window, the local Copilot chat showed Default
  permissions and an enabled `hawp` server entry in Configure Tools. A second
  `hawp` entry was disabled. One bounded read-only prompt completed
  `hawp_work_validate` via the `hawp` MCP server.
- This verifies default local chat visibility and invocation for that tool.
  The selected generated HAWP custom agent's effective seven-tool scope,
  resource and prompt access, and write approval remain open.
- Cursor's earlier write probe ran without a prompt. Treat that as a failed
  manual approval check for that session. Codex and Copilot still need
  direct write approval evidence. Use an isolated fixture for any probe
  capable of writing, and stop at the approval prompt when it appears.

### Repository proof before edits

```text
pwd: <repo-root-abs>/human-ai-workflow-protocol
git rev-parse --show-toplevel: <repo-root-abs>/human-ai-workflow-protocol
git rev-parse --show-prefix: (empty)
git status --short:
 M .hawp/work/BACKLOG.md
?? .hawp/work/active/09ee9986/
```


## Follow-up: finish the Codex search acceptance path (2026-12-18)

**Investigation.** PR #46’s exact build
`a0f8b618c91878e17700c4724f92dd6dde154723` returned validation in
Codex; its search did not return a client result before the session ended.
The same build returned results through direct MCP. This identifies an
evidence gap, not a verified Codex configuration or search implementation
defect. Copilot completed both calls on the exact build on a later run.

**Next action.** In a disposable repo, use the checked-in Codex setup guide
and verify the effective command, cwd, root, executable identity, and visible
tool IDs. Run one fixed synthetic search with ordinary interactive approval
while the client remains open. Capture the actual result or distinguish
unavailable tool, pending or denied approval, host exit, and returned tool
error. If it still does not return, capture only the minimum local diagnostics
needed to separate client configuration from result delivery. No persistent
policy changes or production data. Cursor remains separate and unverified.

The [capability catalog plan](../2eea565c/plan.md) owns the repeatable
cross-client evidence format. Do not use a direct-MCP control or a successful
validation call to mark Codex search passed.
