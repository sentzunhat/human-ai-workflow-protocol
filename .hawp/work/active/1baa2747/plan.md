# Improve opt-in usage evidence and benefit reporting

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `1baa2747-e5b6-4708-b00c-6777f5da7e37`
**Type:** improvement
**Reported:** 2026-10-25

---

## Input (verbatim)

> Plan v0.0.26: improve HAWP MCP usage evidence with opt-in, local-first provenance for tool-host client and model backend only when observable; clearly distinguish measured from estimated tokens and avoid recording raw request bodies by default. Define repeatable reports and a small before/after evaluation of workflow benefits. Do not claim model-provider billing or subscription savings without direct evidence. Preserve privacy and backward compatibility.

## Investigation and Release Plan

**Target release:** `v0.0.26 — usage evidence and benefits`

**Status:** `plan-ready`

**Directly verified:**

- `librarian/src/internal/platform/mcp/server/tool_usage.go` exposes totals and a report only when usage logging is enabled.
- `librarian/src/internal/infrastructure/repositories/usage/store.go` stores input/output token fields calculated as `(len(body)+3)/4`; this is an estimate, not provider-reported token usage.
- The current usage configuration has an optional `LogBodies` setting, so body capture is available and must be handled explicitly in the privacy design.
- The current log reports HAWP tool calls; it does not establish tool-host subscription billing or model-provider spend.
- `librarian/src/internal/platform/mcp/server/tool_search.go` returns context-shaped search counters including chunks used/dropped and a token estimate, while the current path does not expose the full pre-shaping candidate/input/output size breakdown needed for the proposed report.
- The MCP server sees HAWP tool arguments and results, not the provider's full system or main conversation prompt. `hawp_usage` also does not log `resources/list`, `resources/read`, `prompts/list`, or `prompts/get` events.

**Inferred / open:**

- Tool-host identity and model backend may not be observable for every MCP call. Record provenance only when supplied by a trusted source and leave unknown values explicit.
- Benefit evaluation needs a repeatable task set and quality criteria; a lower token estimate alone does not prove a better workflow.

**Options considered:**

1. Add provider-specific cost attribution immediately. Rejected because HAWP does not currently have authoritative billing/token data from the host clients.
2. Improve the existing opt-in local record with provenance and accuracy labels, then define a small benefit evaluation. Recommended because it extends current behavior without overstating evidence.

**Plan:**

- [ ] Define a privacy-first event schema separating measured values, estimates, and unknowns; body capture remains disabled by default.
- [ ] For each synthetic pilot request, record the HAWP-observable input before the search pipeline: query/tool argument bytes and characters, result limit, and fixed synthetic prompt size used for the test. Do not imply that this includes the provider's hidden system/main prompt.
- [ ] Record search candidate/result totals before shaping, deduplicated candidates where available, chunks used and dropped, and response bytes/characters after shaping as delivered to the client. Identify any stage the current instrumentation cannot observe instead of estimating it silently.
- [ ] Report measured byte/character counts separately from chars-per-four token estimates. Provider model token counts, total prompt tokens, and billing are unavailable at the MCP boundary unless a separately approved client integration exposes them.
- [ ] Record tool-host/client or model-backend labels only when directly available, without inferring identity from prompts. Record resource/prompt calls only if the server can observe them without capturing private client conversation content.
- [ ] Add report output that labels estimated token counts and clearly scopes them to HAWP-observed payload sizes. The complete provider system/main prompt and provider token counts remain unavailable unless a safe client integration supplies them; use fixed synthetic prompts for controlled comparisons.
- [ ] Define a repeatable small before/after task evaluation covering usefulness/quality and resource estimates.
- [ ] Keep the comparative client preference/fallback study separate in `b921093c`.
- [ ] Provide the measurement definitions and limitations for `b921093c`, which evaluates capability choice and fallback separately.
- [ ] Document that external provider billing and subscription savings require independent client/provider evidence.
- [ ] Preserve opt-in behavior, local storage, and compatibility with existing logs/configuration.

**Risk:** Medium — persistent usage data and reporting semantics are involved. **Gate:** review before implementation.

## Risk + Review Gate

**Risk:** Medium — persistent usage data and reporting semantics are involved.
**Gate:** Review before implementation; preserve opt-in and local-only defaults.

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/1baa2747/plan.md

## Next Step

- [ ] Review plan and approve implementation scope.
