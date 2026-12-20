# Add Anthropic Claude API intelligence backend

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `86089307-1e5e-4c99-8a04-8487c1577b34`
**Type:** feature
**Reported:** 2026-10-25

---

## Input (verbatim)

> Plan a v0.1.0 Anthropic Claude API model backend using the approved extensible contract. Scope model/inference API support; Claude Code is a separate tool-host client that uses HAWP MCP tools, not this backend. Define capabilities, configuration, secure secret sourcing, mocked tests, opt-in live validation, and limits on usage/billing claims. No API key or live paid call during planning.

## Investigation and Release Plan

**Target release:** `v0.1.0 — extensible clients and model backends`

**Dependency:** `1387750f` backend contract.

**Status:** `plan-ready`

**Directly verified:**

- Existing LLM adapters are selected through `librarian/src/internal/infrastructure/models/factory.go`; no Anthropic API model adapter is registered there.
- The domain LLM interface is the intended boundary; Claude Code's tool-host/client behavior is a separate concern and is not part of this API adapter.

**Plan:**

- [ ] Implement the smallest Anthropic Claude API LLM adapter compatible with `1387750f` and the current LLM interface.
- [ ] Validate required configuration and obtain credentials only from approved secret sources.
- [ ] Add mocked request/response, timeout, malformed response, and error tests; do not expose credentials in errors/logs.
- [ ] Document supported model capabilities and configuration; distinguish Claude API inference from Claude Code using HAWP MCP tools.
- [ ] Make live validation optional, bounded, and explicitly approved; do not claim API billing or cost from local HAWP estimates.

**Risk:** Medium — external network and credential handling. **Gate:** review before live validation.

## Risk + Review Gate

**Risk:** _pending_ (low | medium | high)
**Gate:** _pending_ (auto-implement on low | review first on medium/high)

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/86089307/plan.md

## Next Step

- [ ] Implement after `1387750f` contract review.
