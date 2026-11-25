# Define an extensible model backend contract for v0.1.0

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `1387750f-a0df-4f67-91a3-4d488d867d55`
**Type:** feature
**Reported:** 2026-10-25

---

## Input (verbatim)

> Plan v0.1.0: define the smallest maintainable backend registration/configuration contract that supports existing Ollama and ONNX plus OpenAI API and Anthropic Claude API intelligence backends. Keep tool-host clients as a separate dimension. Specify secret handling, capability discovery, errors, testing seams, and provider onboarding without persisting credentials. Do not perform paid/live API calls as part of planning.

## Investigation and Release Plan

**Target release:** `v0.1.0 — extensible clients and model backends`

**Status:** `plan-ready`

**Directly verified:**

- `librarian/src/internal/domain/providers/llm` and `.../embeddings` define backend-facing interfaces.
- `librarian/src/internal/infrastructure/models/factory.go` uses backend-name switches for the existing `ollama`, `onnx`, and `none` choices.
- Current architecture keeps tool-host/MCP clients outside this model factory; OpenAI and Claude API adapters are not present in the factory.

**Options considered:**

1. Build a generic plugin framework. Rejected for this release as larger than needed.
2. Define a small typed configuration/selection seam around current domain interfaces and add the API adapters behind it. Recommended; leave dynamic third-party plugins out of scope.

**Plan:**

- [ ] Specify backend configuration and capability contract for current local backends and API-backed LLMs.
- [ ] Keep tool-host clients (Codex, Copilot, Cursor, Claude Code) distinct from model backends (Ollama, ONNX, OpenAI API, Claude API).
- [ ] Define secret sourcing from environment or an approved secret provider; never serialize secrets into HAWP config, logs, or plans.
- [ ] Define deterministic adapter tests, unavailable-provider errors, timeout behavior, and explicit opt-in live validation.
- [ ] Preserve existing factory callers or document a narrowly scoped migration.
- [ ] Make no paid API calls during planning; any live smoke test must be separately authorized and bounded.

**Risk:** Medium — shared model construction/configuration is affected. **Gate:** review before implementation.

## Risk + Review Gate

**Risk:** _pending_ (low | medium | high)
**Gate:** _pending_ (auto-implement on low | review first on medium/high)

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/1387750f/plan.md

## Next Step

- [ ] Review the contract proposal before implementing provider adapters.
