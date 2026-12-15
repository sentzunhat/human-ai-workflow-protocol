# Align Ollama and ONNX local model workflows

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `882d8747-bd1e-4e8b-8f26-6a6f37ad2eca`
**Type:** improvement
**Reported:** 2026-10-25

---

## Input (verbatim)

> Plan v0.0.27: align existing Ollama and ONNX model workflows for configuration, capability reporting, selection, errors, and reproducible validation. Inventory current embedding and LLM support before proposing changes; ONNX runtime build-tag requirements must be explicit. Keep local model support extensible, avoid claiming parity where not demonstrated, and do not make online provider calls.

## Investigation and Release Plan

**Target release:** `v0.0.27 — Ollama and ONNX workflow alignment`

**Status:** `plan-ready`

**Directly verified:**

- `librarian/src/internal/infrastructure/models/factory.go` selects the Ollama, ONNX, or none implementation for embedding and LLM interfaces.
- Ollama embedder and LLM clients accept a URL and model; ONNX selection uses registered local models.
- ONNX LLM support is build-tag dependent (`ORT`); the MCP reshape path currently reports ONNX unsupported without the required runtime build.
- Repository integration and benchmark tests include optional local-runtime/model prerequisites, so a green default test run does not itself prove both workflows are available on every machine.

**Inferred / open:**

- Existing support may differ between embeddings, intake shaping, and LLM tasks; an explicit capability matrix is needed before implementation scope is chosen.
- Configuration parity should mean clear, validated selection and errors, not forcing identical runtime requirements.

**Options considered:**

1. Add another abstraction layer before inventorying capabilities. Rejected as likely premature.
2. Inventory current use cases, then make the smallest consistency and validation changes. Recommended; keeps the release incremental.

**Plan:**

- [ ] Inventory embedding, LLM, and HAWP MCP/intake uses for Ollama and ONNX, with exact configuration and build prerequisites.
- [ ] Define a shared capability/validation matrix and document different runtime requirements.
- [ ] Align model selection, configuration errors, readiness checks, and user-facing setup guidance where useful.
- [ ] Add deterministic tests that do not require online services; keep optional local runtime checks clearly gated.
- [ ] Record reproducible local validation for supported Ollama and ONNX paths before claiming parity.

**Risk:** Medium — shared model selection/configuration paths are affected. **Gate:** review before implementation.

## Risk + Review Gate

**Risk:** _pending_ (low | medium | high)
**Gate:** _pending_ (auto-implement on low | review first on medium/high)

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/882d8747/plan.md

## Next Step

- [ ] Review capability inventory and approve implementation scope.
