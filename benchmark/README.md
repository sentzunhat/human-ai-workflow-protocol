# HAWP Benchmark

This folder contains a simple human-runnable benchmark for evaluating whether HAWP-guided work is better than unguided work.

## Quick start

Follow these three steps in order (two Cursor windows; stop between arms):

1. **[instructions/setup.md](instructions/setup.md)** — original repo: checks, choose task, launch clean copy
2. **[instructions/run.md](instructions/run.md)** — clean `/tmp/` workspace: no-HAWP arm only; close window when done
3. **[instructions/cleanup.md](instructions/cleanup.md)** — original repo: HAWP arm, score, record, then remove `/tmp/` copies

Reference while running: **[benchmark-prompt.md](benchmark-prompt.md)** (task types, scoring dimensions, interpretation).

Completed examples: **[runs/](runs/)**.

## Purpose

HAWP is a workflow protocol, not a runtime system. As such, its value cannot be measured by running automated tests. It can only be measured by comparing real work outputs — and asking whether the HAWP-guided output was more bounded, more trustworthy, and more useful than the unguided one.

This benchmark is a human evaluation aid. It is not a scoring framework, a scientific instrument, or an automated suite.

## What this folder contains

| File / folder | Purpose |
| --- | --- |
| [instructions/setup.md](instructions/setup.md) | Setup: choose task, launch clean workspace (original repo) |
| [instructions/run.md](instructions/run.md) | No-HAWP arm in clean `/tmp/` workspace — stop before HAWP |
| [instructions/cleanup.md](instructions/cleanup.md) | HAWP arm, scoring, recording, then cleanup (original repo) |
| [benchmark-prompt.md](benchmark-prompt.md) | Task types, scoring dimensions, interpretation |
| [prepare-clean-workspace.sh](prepare-clean-workspace.sh) | Fair no-HAWP workspace: copy repo to `/tmp/`, strip agent rules from copy only |
| [runs/](runs/) | Saved comparison runs (outputs, scorecards, comparisons) |

## Retrieval-quality evaluation

To isolate context shaping from the broader HAWP workflow, reuse two queries
from the [existing retrieval benchmark](runs/2026-09-11-search-token-savings.md).

| Case | Query | Intent |
| --- | --- | --- |
| Dense | `work item plan file format` | Plan file structure and fields |
| Sparse control | `HAWP shape template mission constraints output` | Core HAWP protocol shape fields |

Freeze one repository revision and index snapshot, the query, ranking mode,
ranked results and budget before comparing the unshaped results with the
shaped Markdown. Use equivalent disposable environments and verify which
rules, tools and model/version are active in each arm if testing a model's
answers. Neither arm should receive the other's result. Record an explicit
budget and a fixed acceptance rubric before running the pair.

- Require the same correct answer facts and source references for both arms.
  For the dense query, require the existing plan template's fields and work
  status guidance; for the sparse control, require the core protocol fields
  and its optional checkpoint. Verify against source at the frozen revision.
  A shorter result that drops required evidence does not pass.
- Record candidate and retained/dropped result counts where observable,
  payload byte counts at equivalent boundaries, and any byte-derived token
  estimate as an estimate. Distinguish omitted text from formatting overhead.
- For an answer comparison, record the accepted outcome, correction time and
  retries. If provider-metered usage is available, count all relevant calls
  including shaping and retries, recording cached input separately where
  available. Report unavailable values as unavailable, not zero.
- Keep the historical payload-only reports unchanged. The downstream benchmark
  compares request plus formatted search context with selected fields of the
  shaped draft; its totals exclude failed queries and the shaping model cost.
  It cannot establish net token, billing or workflow savings on its own.

First run the read-only retrieval comparison without an external model call.
Only add a model answer comparison if the separate evaluation is authorized.
Use fixed synthetic prompts and sources; do not capture private conversations.
This measures one mechanism, not the entire HAWP workflow.

## Installation note

This folder is part of this repository's content and is not part of the minimal installation pair.

When installing HAWP into a target repository, copy only:

- `.github/`
- `.hawp/` (includes `.hawp/LICENSE` with the Apache 2.0 text)

into `core/`.

The `benchmark/` folder is a reference resource for teams who want to evaluate HAWP's practical value. Copy it into a target repository only if you intend to use it there.

## Related docs

- [.hawp/kit/README.md](../core/.hawp/kit/README.md) — what HAWP is
- [.hawp/kit/references/authoring-patterns.md](../core/.hawp/kit/references/authoring-patterns.md) — guidance for specific task types
- [.hawp/kit/examples/](../core/.hawp/kit/examples/) — concrete filled-shape examples
