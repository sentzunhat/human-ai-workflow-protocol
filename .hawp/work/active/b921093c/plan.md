# Evaluate HAWP MCP capability preference and fallback by client

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `b921093c-106c-46a3-89a0-3b6779e904d3`
**Type:** test
**Reported:** 2026-10-25

---

## Input (verbatim)

> Plan a separate v0.0.26 study after the v0.0.25 pilot. Compare whether Codex, GitHub Copilot, and Cursor actually choose HAWP tools, resources, and prompts when capability-appropriate options are available, using paired equivalent tasks with MCP capability available versus a documented baseline. Measure actual successful invocations, fallbacks, task quality, retries, and time; do not call discovery a preference signal and do not generalize beyond the small sample. Keep raw prompts private and use fixed synthetic test prompts.

## Investigation and Release Plan

**Target release:** `v0.0.26 — usage evidence and benefits`

**Prerequisite:** v0.0.25 client pilot in `b152c56c` and `2eea565c`.

**Status:** `plan-ready`

**Directly verified:**

- The existing HAWP usage log records `tools/call` data only when opt-in logging is enabled; resource and prompt protocol usage is not currently counted there.
- Listing a tool, resource, or prompt proves discoverability, not client selection or preference.
- The clients can expose different capabilities and approval flows, so comparison must record tested capabilities and limitations for each client.

**Plan:**

- [ ] Define a small paired test set of equivalent, synthetic tasks where a HAWP tool/resource/prompt is capability-appropriate.
- [ ] Compare each task with the MCP capability available and with a documented baseline; alternate order where practical to reduce order effects.
- [ ] For Codex, GitHub Copilot, and Cursor, record capability visibility separately from actual use: successful tool/resource/prompt invocation counts, eligible opportunities, baseline choice, fallback/manual re-prompt, and failures.
- [ ] Record task success and a consistent quality rating, retries, completion time, and the HAWP-observed query/tool input, search item totals, pre/post pipeline payload sizes, and returned context size where available. Link to `1baa2747` for measurement definitions and limits.
- [ ] Separate observed adoption from preference: describe preference only where paired choice and outcome evidence supports it, and report the small sample as exploratory.
- [ ] Use the same fixed synthetic prompts and task rubric across clients; do not capture real private conversation prompts. Label chars-per-four values as estimates and provider token counts as unavailable.
- [ ] Do not infer provider model token consumption, subscription cost, or billing savings from HAWP context size.

**Risk:** Low to medium — evaluation procedure and local evidence records. **Gate:** review the task set and scorecard before running comparisons.

## Risk + Review Gate

**Risk:** Low to medium — comparative evidence and client-use claims could be overstated.
**Gate:** Review the task set and scorecard before running comparisons; keep the sample exploratory.

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/b921093c/plan.md

## Next Step

- [ ] Complete after the v0.0.25 provider pilot provides a baseline matrix.
