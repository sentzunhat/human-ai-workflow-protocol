# Spike: reproducible cross-agent context handoff and drift evaluation

**UUID:** `d7e54b19-7c82-4c9a-a3e1-58130f2b6c74`
**Type:** improvement
**Reported:** 2026-11-25
**Status:** `plan-ready`
**Target Version:** Future release (TBD; not a current-release gate)

## Input and mission

Investigate a minimal, reproducible demonstration of HAWP preserving human intent across independent coding-agent sessions. Determine whether the existing context retrieval surface is sufficient, and gather evidence of constraint adherence, context retention, token use and scope drift. This is a spike, not an approved feature implementation or a prerequisite for distributing the existing public version.

## Context

- Baseline source for the investigation: `178fde6ebcb57f3e8100710c72ae71f06e62fb6d`.
- Existing [benchmark guide](../../../../benchmark/README.md) supplies an assisted/unassisted comparison method; reuse it rather than inventing a parallel harness.
- The README documents `hawp search --context`. Confirm actual CLI help and whether `hawp ctx` exists locally; do not assume or introduce an alias as part of the spike.
- Published README retrieval token savings (19% over ten queries) are context-compression evidence, not proof of behavioral drift reduction.
- Related historical benchmark: `288d543c` (token-reduction benchmark harness).

## Investigation plan

- [ ] Inspect local branch, working tree, release and CLI help; record exact revision, provider and command surface. Use a clean disposable workspace.
- [ ] Create the smallest synthetic fixture: request a health endpoint in an existing service, preserve its framework/architecture, add no dependencies, include tests. Capture input, context, mission, constraints, output and a handoff checkpoint.
- [ ] Agent A produces a bounded plan/checkpoint. Start Agent B in a fresh session without conversation history and retrieve the relevant shape from the repository. Evaluate the documented commands, verifying flags locally:
  ```bash
  hawp search index
  hawp search "health endpoint constraints" --context --max-tokens 2000
  ```
- [ ] Run a comparable unassisted arm using the same task, initial repository, model/version, tool permissions and evaluation rubric. Avoid exposing the HAWP context to the unassisted arm. Record any differences in inputs.
- [ ] Compare mandatory constraint adherence, retained mission/context, correct deliverables, unexpected changes, tests, total input/output tokens and time where available. Identify estimates vs measured token counts. Repeat if feasible; do not generalize from one trial.
- [ ] Save commands, fixture, sanitized outputs, scores and limitations under the existing benchmark/evidence conventions. Recommend whether a docs-only example, CLI improvement or no change is warranted.

## Constraints and scope

- No production changes, new release, provider changes, new CLI alias, or external submission as part of investigation.
- No private project material, credentials or conversation history in the public fixture.
- Keep this separate from publication/indexing readiness of existing HAWP source.
- Implementation work and version selection require subsequent review.

## Expected output / acceptance

A runnable minimal example with exact prerequisites, commands, expected outcomes and a reproducible scorecard; evidence for both arms (including failures); a clear distinction between retrieval compression and behavioral outcomes; and a recommendation for follow-up work. A negative or inconclusive result is acceptable if documented.

## Checkpoint

Stop after evidence and recommendations. Do not implement follow-up features or expand release scope without review.
