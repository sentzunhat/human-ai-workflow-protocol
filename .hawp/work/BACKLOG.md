# Backlog

Active coordination index for open work. Closed history is archived under `.hawp/work/closed/`.

---

## Status Key

| Status        | Meaning                             |
| ------------- | ----------------------------------- |
| `inbox`       | Received, not yet analyzed          |
| `analyzing`   | Under investigation                 |
| `plan-ready`  | Plan written, awaiting review       |
| `approved`    | Plan approved, ready to implement   |
| `in-progress` | Being implemented                   |
| `parked`      | Deferred without closing            |
| `done`        | Implemented and verified            |
| `blocked`     | Blocked — reason noted in plan file |
| `wont-fix`    | Decided not to fix — reason noted   |

---

## Active Work

Release alignment (2026-10-25): HAWP release plan is being split into small
lanes and synchronized to the existing What to Ship HAWP project in the
owner's Chrome session. The app saves to this device; this is a planning sync,
not a release lock, version change, merge, or publication.

- **`v0.0.25 — MCP capabilities and provider setup`**: keep capability catalog
  and client verification in `2eea565c`; retain setup and allowlist checks in
  `b152c56c`. Priority live tool-host clients are Codex, GitHub Copilot, and
  Cursor. Exact-build Copilot validation and search passed. Codex validation passed;
  Codex search, effective Copilot agent tool selection, and Cursor remain open. Do not include the
  reusable prompt/skill/agent portability effort.
- **`v0.0.26 — usage evidence and benefits`**: move usage metering out of the
  former v0.1.0 draft into `1baa2747`. Improve opt-in local evidence, separate
  measured from estimated values, and evaluate workflow benefit without
  claiming provider billing savings absent direct evidence. Capture HAWP-
  observable query/tool input size, search item totals, pre/post pipeline
  payload sizes, chunks used/dropped, and returned-to-agent payload size. The
  provider's full system/main prompt and model token usage are not observable
  at the MCP boundary; synthetic prompt sizing is separate and clearly
  labeled. Keep the paired client preference/fallback study separate in
  `b921093c`.
- **`v0.0.27 — Ollama and ONNX workflow alignment`**: `882d8747` audits and
  aligns the existing local model workflows, making current capabilities and
  ONNX runtime requirements explicit before claiming parity.
- **`v0.1.0 — extensible clients and model backends`**: planned work is
  `1387750f` (backend contract), `be2bf834` (OpenAI API), `86089307`
  (Anthropic Claude API), and `356cdcf8` (integration evidence). Keep the
  dimensions distinct: tool-host clients are Codex, GitHub Copilot, Cursor,
  and Claude Code; model/intelligence backends are Ollama, ONNX, OpenAI API,
  and Claude API. Verify supported combinations rather than assuming a full
  Cartesian matrix. Usage/effectiveness evidence is based on `1baa2747` and
  should be carried forward without overclaiming billing attribution.
- **`Post-v0.1.0 — intake elicitation decision`**: assign the remaining
  elicitation research and decision in `c8d9e1cb` here; its small `v0.0.24`
  structured-result subset remains historical and complete.
- **Unassigned**: `429e075e` is not represented in the supplied release map.
  Keep it plan-ready and unassigned until a release scope explicitly takes the
  transport/authorization audit; do not imply it is part of v0.0.25.
- **Later, version-unassigned**: keep reusable provider customization work in
  `45869710`, separately sequenced after `b152c56c` and outside the current MCP
  provider PR. Plan it as a small release after v0.1.0; do not lock a version.

The historic `v0.0.24`/`v0.0.25` cutoff context remains in
[`6059dd4b`](status/2026/09/13/6059dd4b/status.md); the release assignments
above supersede its old recommendation for current sequencing.

| UUID | Type | Title | Status | Owner | Plan File | Updated |
| ---- | ---- | ----- | ------ | ----- | --------- | ------- |
| `c8d9e1cb` | feature | Interactive MCP intake refinement with structured results (`v0.0.24` subset, post-v0.1.0 remainder) | `plan-ready` | Codex | [plan](active/c8d9e1cb/plan.md) | 2026-10-24 |
| `2eea565c` | improvement | MCP capability catalog for HAWP resources and prompts (`v0.0.25`) | `plan-ready` | Codex | [plan](active/2eea565c/plan.md) | 2026-12-18 |
| `429e075e` | improvement | Remote MCP transport and authorization readiness audit (release unassigned) | `plan-ready` | Codex | [plan](active/429e075e/plan.md) | 2026-10-24 |
| `429e075e` | improvement | Remote MCP transport and authorization readiness audit (`v0.0.25`) | `plan-ready` | Codex | [plan](active/429e075e/plan.md) | 2026-09-13 |
| `d7e54b19-7c82-4c9a-a3e1-58130f2b6c74` | improvement | Spike: reproducible cross-agent context handoff and drift evaluation (future release) | `plan-ready` | Unassigned | [plan](active/d7e54b19-7c82-4c9a-a3e1-58130f2b6c74/plan.md) | 2026-11-25 |
| `a83d8f76` | improvement | Reconcile public website and social-card marketing assets | in-progress | Codex | [plan](active/a83d8f76/plan.md) | 2026-12-12 |
<<<<<<< HEAD
| `b152c56c` | improvement | Provider MCP setup and tool availability allowlists | in-progress | maintainer | [plan](active/b152c56c/plan.md) | 2026-12-18 |
=======
| `b152c56c` | improvement | Provider MCP setup and tool availability allowlists | in-progress | maintainer | [plan](active/b152c56c/plan.md) | 2026-10-22 |
| `b152c56c` | improvement | Provider MCP setup and tool availability allowlists | in-progress | maintainer | [plan](active/b152c56c/plan.md) | 2026-10-24 |
>>>>>>> a0f8b61 (fix(work): remove stale active backlog entries)
| `45869710` | improvement | Plan reusable customization guidance for Codex, Copilot, and Cursor (later release, version unassigned) | plan-ready | maintainer | [plan](active/45869710/plan.md) | 2026-10-24 |
| `1baa2747` | improvement | Improve opt-in usage evidence and benefit reporting (`v0.0.26`) | plan-ready | maintainer | [plan](active/1baa2747/plan.md) | 2026-10-25 |
| `882d8747` | improvement | Align Ollama and ONNX local model workflows (`v0.0.27`) | plan-ready | maintainer | [plan](active/882d8747/plan.md) | 2026-10-25 |
| `1387750f` | feature | Define an extensible model backend contract (`v0.1.0`) | plan-ready | maintainer | [plan](active/1387750f/plan.md) | 2026-10-25 |
| `be2bf834` | feature | Add OpenAI API intelligence backend (`v0.1.0`) | plan-ready | maintainer | [plan](active/be2bf834/plan.md) | 2026-10-25 |
| `86089307` | feature | Add Anthropic Claude API intelligence backend (`v0.1.0`) | plan-ready | maintainer | [plan](active/86089307/plan.md) | 2026-10-25 |
| `356cdcf8` | test | Verify HAWP tool clients and model backends together (`v0.1.0`) | plan-ready | maintainer | [plan](active/356cdcf8/plan.md) | 2026-10-25 |
| `b921093c` | test | Evaluate HAWP MCP capability preference and fallback by client (`v0.0.26`) | plan-ready | maintainer | [plan](active/b921093c/plan.md) | 2026-10-25 |
| `e4b52cb7` | improvement | Plan reusable unit and browser E2E testing guidance | plan-ready | unassigned | [plan](active/e4b52cb7/plan.md) | 2026-10-29 |
| `9db80eb1` | improvement | Reconcile dependency audit policy and CI coverage for What to Ship | plan-ready | unassigned | [plan](active/9db80eb1/plan.md) | 2026-10-29 |
| `97b2f5b8` | improvement | Migrate the macOS ORT release runner | in-progress | unassigned | [plan](active/97b2f5b8/plan.md) | 2026-11-18 |
| `f0366d2d` | improvement | Preserve GitHub username attribution in commit identity reviews | plan-ready | unassigned | [plan](active/f0366d2d/plan.md) | 2026-11-25 |
| `a72dd98f` | improvement | Evaluate HAWP for non-coding everyday work | plan-ready | maintainer | [plan](active/a72dd98f/plan.md) | 2026-11-25 |
| `4828a615` | decision | Evaluate a clean recording VM for HAWP and Zacatl | inbox | unassigned | [plan](active/4828a615/plan.md) | 2026-12-09 |
<<<<<<< HEAD
| `b152c56c` | improvement | Provider MCP setup and tool availability allowlists | in-progress | maintainer | [plan](active/b152c56c/plan.md) | 2026-10-22 |
| `09ee9986` | bug | Diagnose empty HAWP search and add index regression tests | in-progress | maintainer | [plan](active/09ee9986/plan.md) | 2026-10-22 |
| `f8685e56` | task | Split the website and Librarian changes into separate main-targeted PRs | in-progress | unassigned | [plan](active/f8685e56/plan.md) | 2026-10-23 |
| `b152c56c` | improvement | Provider MCP setup and tool availability allowlists | in-progress | maintainer | [plan](active/b152c56c/plan.md) | 2026-10-24 |
=======
>>>>>>> 08f6ba4 (add plan to evaluate a clean recording VM for HAWP and Zacatl)

## Blocked / Parked

| ID                           | Type        | Title                                                                  | Reason                                                                                     | Detail                                            | Updated    |
| ---------------------------- | ----------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | ------------------------------------------------- | ---------- |
| `89cf7a85`                   | improvement | v0.0.23 legacy work-item UUID canonicalization follow-up               | Older-repo safety and archive-policy follow-up; not a live `v0.0.23` blocker               | [plan](parked/89cf7a85/plan.md)                   | 2026-08-31 |
| `release-benchmark-backfill` | planning    | Benchmark evidence gate for `v0.0.11` through `v0.0.13`                | Older patch-train backfill, intentionally kept out of the `v0.0.23` release lane           | [plan](parked/release-benchmark-backfill/plan.md) | 2026-08-31 |
| `usage-tracking`             | feature     | Legacy `hawp usage` CLI + `hawp_usage` MCP implementation plan | Superseded by shipped opt-in logging and active evidence follow-up `1baa2747` (`v0.0.26`) | [plan](parked/usage-tracking/plan.md) | 2026-10-25 |
| `bee15107`                   | improvement | Defer CLI participant adapters for Codex, Claude, and GitHub           | Not needed yet; provider packs are enough                                                  | [plan](parked/bee15107/plan.md)                   | 2026-07-06 |
| `v010-3-3a`                  | feature     | ONNX LLM Text2Text models (FLAN-T5-small)                              | Plan ready (FLAN-T5-small feasible via ONNX); deferred per incremental-only patch strategy | [detail](parked/v010-3-3a/plan.md)                | 2026-08-24 |
| `v010-3-2c`                  | feature     | OpenAI Embeddings (text-embedding-3-small/large)                       | Cloud-API tracks parked; see incremental-only strategy                                     | [detail](parked/v010-3-2c/plan.md)                | 2026-07-27 |
| `v010-3-3c`                  | feature     | OpenAI LLM (gpt-3.5-turbo, gpt-4-turbo)                                | Cloud-API tracks parked; see incremental-only strategy                                     | [detail](parked/v010-3-3c/plan.md)                | 2026-07-27 |
| `v010-3-2d`                  | feature     | Anthropic Embeddings Stub                                              | Cloud-API tracks parked; see incremental-only strategy                                     | [detail](parked/v010-3-2d/plan.md)                | 2026-07-27 |
| `v010-3-3d`                  | feature     | Anthropic LLM (claude-3-sonnet, claude-3-opus)                         | Cloud-API tracks parked; see incremental-only strategy                                     | [detail](parked/v010-3-3d/plan.md)                | 2026-07-27 |
| `v010-cost`                  | feature     | Cost Tracking + Rate Limiting (cross-cutting for cloud backends)       | Cloud-API tracks parked; see incremental-only strategy                                     | [detail](parked/v010-cost/plan.md)                | 2026-07-27 |

---

## Recently Closed

Limited to the last 5–10 items.

| ID                            | Type        | Title                                                                   | Closed     | Detail                                                        |
| ----------------------------- | ----------- | ----------------------------------------------------------------------- | ---------- | ------------------------------------------------------------- |
<<<<<<< HEAD
<<<<<<< HEAD
| `1763fe5e` | release | Prepare HAWP 0.0.26 and verify dependency and historical findings | 2026-12-20 | [plan](closed/2026/12/20/1763fe5e/plan.md) |
| `2d55aa81` | bug | Portable Codex MCP configuration | 2026-12-20 | [plan](closed/2026/12/20/2d55aa81/plan.md) |
| `d0b1cadc` | bug | Create first work item from empty backlog | 2026-12-20 | [plan](closed/2026/12/20/d0b1cadc/plan.md) |
| `6d0254d1` | test | Run a contained Tlahcuiloa document-renderer compatibility trial | 2026-12-01 | [plan](closed/2026/12/01/6d0254d1/plan.md); [evidence](evidence/2026/12/01/6d0254d1/evidence.md); [status](status/2026/12/01/6d0254d1/status.md) |
=======
>>>>>>> 4277975f (docs(hawp): close split and index sync work)
=======
| `6d0254d1` | test | Run a contained Tlahcuiloa document-renderer compatibility trial | 2026-12-01 | [plan](closed/2026/12/01/6d0254d1/plan.md); [evidence](evidence/2026/12/01/6d0254d1/evidence.md); [status](status/2026/12/01/6d0254d1/status.md) |
>>>>>>> c543ffdb (test: record document renderer compatibility)
| `09ee9986` | bug | Diagnose empty HAWP search and add index regression tests | 2026-10-24 | [plan](closed/2026/10/24/09ee9986/plan.md) |
| `f8685e56` | task | Split the website and Librarian changes into separate main-targeted PRs | 2026-10-24 | [plan](closed/2026/10/24/f8685e56/plan.md) |
| `348526a0` | fix | Make v0.0.24 release tagging retry-safe | 2026-10-01 | [plan](closed/2026/10/01/348526a0/plan.md) |
| `d605db54` | release | Prepare v0.0.24 release without a tracked binary | 2026-09-30 | [plan](closed/2026/09/30/d605db54/plan.md) |
| `a91cfdbe` | improvement | Restore coordination and harness guidance to the canonical kit | 2026-09-30 | [plan](closed/2026/09/30/a91cfdbe-5a15-4475-b588-ea82d3bec588/plan.md) |
| `c9e2225a` | bug | Close root ancestry gaps across MCP and filesystem guards | 2026-09-29 | [plan](closed/2026/09/29/c9e2225a/plan.md) |
<<<<<<< HEAD
=======
| `0fdd9893` | bug | Fix PR 41 context and SQLite review findings | 2026-09-29 | [plan](closed/2026/09/29/0fdd9893/plan.md) |
| `f5b2c7d1` | fix | Reject symlinked work trees before normalization traversal | 2026-09-25 | [plan](closed/2026/09/25/f5b2c7d1/plan.md) |
| `a406816d` | bug | Reject symlinked `.hawp` root in install/update shell scripts | 2026-09-25 | [plan](closed/2026/09/25/a406816d/plan.md) |
| `73bd501c` | fix | Apply MCP configuration preflight before public wrapper writes | 2026-09-25 | [plan](closed/2026/09/25/73bd501c/plan.md) |
>>>>>>> 4277975f (docs(hawp): close split and index sync work)
---

## Archive

- Closed work: `closed/`
- Status reports: `status/`
- Evidence: `evidence/`
- Decisions: `decisions/`

### Archived Recently-Closed (compacted 2026-12-20)

| ID | Type | Title | Closed | Detail |
| --- | --- | --- | --- | --- |
| `f5b2c7d1` | fix | Reject symlinked work trees before normalization traversal | 2026-09-25 | [plan](closed/2026/09/25/f5b2c7d1/plan.md) |
| `a406816d` | bug | Reject symlinked `.hawp` root in install/update shell scripts | 2026-09-25 | [plan](closed/2026/09/25/a406816d/plan.md) |
| `73bd501c` | fix | Apply MCP configuration preflight before public wrapper writes | 2026-09-25 | [plan](closed/2026/09/25/73bd501c/plan.md) |

### Archived Recently-Closed (compacted 2026-09-29)

| ID         | Type | Title                                            | Closed     | Detail                                              |
| ---------- | ---- | ------------------------------------------------ | ---------- | --------------------------------------------------- |
| `2c588680` | fix | Fix quality workflow all-zero base SHA handling | 2026-09-25 | [plan](closed/2026/09/25/2c588680/plan.md) |
| `84892d9d` | fix  | Make fenced-code masking byte-length preserving | 2026-09-25 | [plan](closed/2026/09/25/84892d9d/plan.md) |

### Archived Recently-Closed (compacted 2026-09-16)

| ID                            | Type        | Title                                                                   | Closed     | Detail                                                        |
| ----------------------------- | ----------- | ----------------------------------------------------------------------- | ---------- | ------------------------------------------------------------- |
| `cop-mcp-limit-overflow`      | fix         | **[High]** Security: MCP search limit overflow before multiply-by-3     | 2026-09-14 | [plan](closed/2026/09/14/cop-mcp-limit-overflow/plan.md)      |
| `cop-root-flag-bypass`        | fix         | **[High]** Security: `--root` flag bypass in source-layout run.sh       | 2026-09-14 | [plan](closed/2026/09/14/cop-root-flag-bypass/plan.md)        |
| `cop-doc-overwrite`           | fix         | **[Medium]** Bug: silent overwrite of existing work docs                | 2026-09-14 | [plan](closed/2026/09/14/cop-doc-overwrite/plan.md)           |
| `cop-mcp-contract-mismatch`   | fix         | **[Medium]** Bug: MCP contract mismatches (state, JSON tags, draft)     | 2026-09-14 | [plan](closed/2026/09/14/cop-mcp-contract-mismatch/plan.md)   |
| `cop-reshape-backend-default` | fix         | **[Medium]** Bug: `--reshape-backend` defaults to onnx                  | 2026-09-14 | [plan](closed/2026/09/14/cop-reshape-backend-default/plan.md) |
| `cop-onnx-model-default`      | improvement | **[Low]** ONNX default model updated to Phi-3-mini                      | 2026-09-14 | [plan](closed/2026/09/14/cop-onnx-model-default/plan.md)      |

### Archived Recently-Closed (compacted 2026-09-15)

| ID                            | Type        | Title                                                                   | Closed     | Detail                                                        |
| ----------------------------- | ----------- | ----------------------------------------------------------------------- | ---------- | ------------------------------------------------------------- |
| `288d543c`                    | improvement | Token-reduction benchmark harness for reshape and search context        | 2026-09-12 | [plan](closed/2026/09/12/288d543c/plan.md)                    |
| `a3df8a9c`                    | improvement | Investigate reshape support for HAWP work intake                        | 2026-09-12 | [plan](closed/2026/09/12/a3df8a9c/plan.md)                    |
| `5b6d4e21`                    | improvement | Provider parity for shared HAWP agent guidance                          | 2026-09-11 | [plan](closed/2026/09/11/5b6d4e21/plan.md)                    |
| `d1fa0b72`                    | improvement | Install/update contract hardening for all HAWP providers                | 2026-09-11 | [plan](closed/2026/09/11/d1fa0b72/plan.md)                    |
| `e5fca9c7`                    | release     | HAWP v0.0.24 work-folder normalization and README positioning           | 2026-09-11 | [plan](closed/2026/09/11/e5fca9c7/plan.md)                    |
| `47c793d6`                    | improvement | v0.0.24 CLI decomposition and architecture audit continuation           | 2026-09-11 | [plan](closed/2026/09/11/47c793d6/plan.md)                    |
| `multi-repo-context-d9b2f3a1` | improvement | Multi-repo context skill for agent                                      | 2026-09-10 | [plan](closed/2026/09/10/multi-repo-context-d9b2f3a1/plan.md) |
| `8ddb06ea`                    | improvement | Move filesystem ops out of domain/kit, kitsync, provision, distribution | 2026-09-10 | [plan](closed/2026/09/10/8ddb06ea/plan.md)                    |

### Archived Recently-Closed (compacted 2026-09-12)

| ID                        | Type        | Title                                                          | Closed     | Detail                                                    |
| ------------------------- | ----------- | -------------------------------------------------------------- | ---------- | --------------------------------------------------------- |
| `74aaa332`                | improvement | Strengthen HAWP slice harnesses — providers, tools, UUID artifacts | 2026-09-10 | [plan](closed/2026/09/10/74aaa332/plan.md)            |
| `742aa60b`                | improvement | Separate work domain rules, use cases, and filesystem adapters | 2026-09-10 | [plan](closed/2026/09/10/742aa60b/plan.md)                |
| `b61770a6`                | improvement | Move model and usage adapters out of domain packages           | 2026-09-09 | [plan](closed/2026/09/09/b61770a6/plan.md)                |
| `e7a5e294`                | improvement | Group CLI commands into nested family/operation packages        | 2026-09-08 | [plan](closed/2026/09/08/e7a5e294/plan.md)                |
| `0cb0f9b0`                | improvement | Single-executable installation and configuration migration     | 2026-09-07 | [plan](closed/2026/09/07/0cb0f9b0/plan.md)                |
| `03299078`                | improvement | v0.0.23 TypeScript script deprecation plan and Go parity audit | 2026-08-31 | [plan](closed/2026/08/31/03299078/plan.md)                |
| `5957aaf4`                | task        | v0.0.23 follow-up architecture audit and simplification queue  | 2026-08-31 | [plan](closed/2026/08/31/5957aaf4/plan.md)                |
| `c804eec0`                | test        | v0.0.23 benchmark evidence and release artifact refresh        | 2026-08-31 | [plan](closed/2026/08/31/c804eec0/plan.md)                |

### Archived Recently-Closed (compacted 2026-09-10)

| ID                        | Type        | Title                                                   | Closed     | Detail                                                    |
| ------------------------- | ----------- | ------------------------------------------------------- | ---------- | --------------------------------------------------------- |
| `0bd32051`                | refactor    | v0.0.23 root tests layout and port adapter segregation  | 2026-08-31 | [plan](closed/2026/08/31/0bd32051/plan.md)                |
| `387a37b7`                | improvement | v0.0.23 refactor search pipeline and layout unification | 2026-08-31 | [plan](closed/2026/08/31/387a37b7/plan.md)                |
| `v0014-token-speed-bench` | feature     | Token-savings and speed benchmark gate                  | 2026-08-30 | [plan](closed/2026/08/30/v0014-token-speed-bench/plan.md) |

### Archived Recently-Closed (compacted 2026-08-24)

| ID                        | Type        | Title                                                                         | Closed     | Detail                                                    |
| ------------------------- | ----------- | ----------------------------------------------------------------------------- | ---------- | --------------------------------------------------------- |
| `b7e2a4f9`                | refactor    | Rename `librarian/go/` → `src/` + retire TS validators                        | 2026-08-22 | [plan](closed/2026/08/22/b7e2a4f9/plan.md)                |
| `b8d3e1f0`                | batch-close | All v0.0.1/0.0.2/0.0.3 planned work — shipped in 0.0.1 release (2026-08-21)   | 2026-08-22 | [index](closed/2026/08/22/b8d3e1f0/plan.md)               |
| `cursor-mcp-type-wrapper` | fix         | Cursor MCP: add `type: stdio` and `hawp-mcp` wrapper (relative command fails) | 2026-08-25 | [plan](closed/2026/08/25/cursor-mcp-type-wrapper/plan.md) |
| `w4x6y8z0`                | fix         | `--llm-reshape` wired into the CLI                                            | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |
| `n4o6p8q0`                | fix         | `ReshapingConfig` now honors configured Ollama URL                            | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |
| `j2k4l6m8`                | fix         | `DefaultConfig()` no longer defaults to nonexistent ONNX LLM model            | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |
| `a1b3c5d7`                | fix         | 8 failing Ollama LLM tests repaired                                           | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |
| `e9f1g3h5`                | fix         | Token budget `1995/0` display bug fixed                                       | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |
| `i7j9k1l3`                | fix         | `aes256` silent downgrade now rejected at config validation                   | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |
| `r5s7t9u1`                | fix         | `Reshape()` empty-block guard fixed                                           | 2026-07-26 | [plan](closed/2026/07/26/v003-ship-audit/plan.md)         |

## Notes

- Check this file before starting any new item.
- Active plan files go in `active/{uuid}/plan.md`. Close by moving to `closed/YYYY/MM/DD/{uuid}/plan.md`.
- Deferred items live in `parked/{id}/plan.md` without being closed.
- ADRs and decisions go in `decisions/YYYY/MM/DD/`.
- Each item gets one plan folder — no two agents on the same ID.
- Keep `Recently Closed` capped at 10; archive history lives in `closed/`.

## Future Improvements

- **Evidence recovery for legacy unproven claims** (optional, low priority): 85 legacy claims carry explicit unproven annotations (`a7ebe68a`, 2026-07-20).
