# Verify HAWP tool clients and model backends together

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `356cdcf8-bd35-4008-bdb1-391960cb4252`
**Type:** test
**Reported:** 2026-10-25

---

## Input (verbatim)

> Plan the v0.1.0 integration evidence matrix across HAWP tool-host clients Codex, GitHub Copilot, Cursor, and Claude Code, separately from model backends Ollama, ONNX, OpenAI API, and Anthropic Claude API. Verify supported combinations based on actual protocol and capability evidence, document unsupported combinations, approval behavior, privacy, and which usage fields are measured versus estimated. Do not imply every Cartesian combination is supported or attribute provider billing without direct evidence.

## Investigation and Release Plan

**Target release:** `v0.1.0 — extensible clients and model backends`

**Dependencies:** `b152c56c`, `2eea565c`, `1387750f`, `be2bf834`, `86089307`; `882d8747` supplies local-backend evidence.

**Status:** `plan-ready`

**Directly verified:**

- HAWP MCP tool-host setup and model backend selection are separate repository concerns.
- Existing local model factory supports Ollama and ONNX (with ONNX runtime constraints); HAWP usage logs count HAWP-observed calls and estimated payload tokens, not host-client billing.
- Current live client evidence for Codex, Copilot, and Cursor has distinct completion gates in `b152c56c`.

**Plan:**

- [ ] Build an evidence matrix with separate axes: tool-host clients Codex, GitHub Copilot, Cursor, and Claude Code; model/intelligence backends Ollama, ONNX, OpenAI API, and Claude API.
- [ ] Validate only combinations the architecture actually permits and record unsupported/unverified combinations; do not assume a full Cartesian product.
- [ ] Verify tool discovery, invocation, allowlists, approval behavior, model selection, error handling, and privacy boundaries.
- [ ] State exactly which usage fields are HAWP-measured, locally estimated, supplied by a backend, or unavailable.
- [ ] Record benefit results from repeatable tasks without equating reduced HAWP token estimates to provider billing savings.
- [ ] Use mock/local validation by default; any live API checks require available owner-controlled credentials and explicit bounds.

**Risk:** Medium — cross-client/provider compatibility claims. **Gate:** review evidence before release claims.

## Risk + Review Gate

**Risk:** _pending_ (low | medium | high)
**Gate:** _pending_ (auto-implement on low | review first on medium/high)

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/356cdcf8/plan.md

## Next Step

- [ ] Start the matrix after the client and backend implementation gates are ready.
