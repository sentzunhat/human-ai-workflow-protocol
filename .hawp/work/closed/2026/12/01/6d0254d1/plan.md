# Run a contained document-renderer compatibility trial

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `6d0254d1-0ff9-46b5-8dd2-1c97245a8419`
**Type:** test
**Reported:** 2026-12-01

---

## Input (sanitized)

> Run a contained document-renderer compatibility trial using the
> repository's existing Markdown-only benchmark comparison. Keep the benchmark
> source unchanged, keep generated files in an isolated ignored output folder,
> and use the renderer only through its explicit local-workspace mode.

## Intake Summary

An external generic document renderer can operate from an explicit owner-
project root. This repository needs one contained compatibility trial to
verify that owner-local Markdown, configuration, provenance, output placement,
and visual review work together without importing source material into the
renderer project.

## Current Context

- `benchmark/comparison-report.md` is an existing concise Markdown document
  with a top-level heading, headings, lists, and a table.
- The renderer provides `document build|check <config> --root <workspace>` and
  rejects configured paths that escape the chosen workspace.
- The source repository is clean before this trial except for this newly
  created HAWP work item.

## Initial Analysis

**Directly verified:**

- `benchmark/comparison-report.md` is a suitable existing Markdown-only input
  for a technical renderer trial.
- `benchmark/` documents human-runnable HAWP evaluation material; the new
  compatibility directory must not be represented as a scored HAWP-vs-no-HAWP
  benchmark run.
- The renderer's default fixture and disposable external-style workspace have
  already passed build/check; no owner-project document has yet been rendered.

**Inferred (not yet proven):**

- The generic neutral layout should render this benchmark legibly. A visual PDF
  review is required before that claim is made.

**Likely scope:**

- `benchmark/renderer-compatibility/` for the owner-local config, provenance,
  README, and ignored generated outputs.
- `.hawp/work/` for this trial's plan and status/evidence record.
- No edits to `benchmark/comparison-report.md`, generated distribution files,
  HAWP kit/provider files, or renderer source.

## Risk + Review Gate

**Risk:** medium. The trial writes generated HTML/PDF/ZIP into this source
repository, but uses a new isolated ignored directory and a single existing
non-client source. The user explicitly authorized the next compounding action.

**Gate:** implement only this isolated trial. Stop if the renderer requests an
unsupported source type, the output would leave the configured trial folder,
or the PDF is not visually suitable for a neutral document layout.

## Backlog + Plan Link

**Status now:** done and closed 2026-12-01
**Plan file:** work/closed/2026/12/01/6d0254d1/plan.md

## Next Step

- [x] Investigation recorded above
- [x] Define a dedicated owner-local config, provenance record, and ignored output location
- [x] Build/check through the renderer's explicit local-workspace mode
- [x] Inspect generated PDF and source ZIP
- [x] Record compatibility finding and close with evidence and a status report

## Outcome

Added a contained compatibility configuration at
`benchmark/renderer-compatibility/report.json`, a source provenance record at
`benchmark/renderer-compatibility/material-handoff.json`, and usage/boundary
documentation at `benchmark/renderer-compatibility/README.md`. The generated
HTML, PDF, ZIP, and PDF-review images were written only beneath the ignored
`benchmark/renderer-compatibility/output/` directory.

The renderer successfully processed the existing
`benchmark/comparison-report.md` through its explicit owner-workspace mode.
The neutral layout handled the title, headings, numbered list, bullet list,
inline code, and comparison table without a demonstrated generic gap. This
trial did not modify `benchmark/comparison-report.md`, add a HAWP benchmark
score, or copy source content into the renderer project.

## Verification

- [x] `npm run documents:build -- benchmark/renderer-compatibility/report.json --root <owner-workspace>` completed with a tagged three-page Letter PDF, two headings, and one three-column/five-row table whose print header computed as `table-header-group`.
<<<<<<< HEAD
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#commands-and-direct-results)
- [x] The matching `documents:check` command passed.
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#commands-and-direct-results)
- [x] `unzip -t benchmark/renderer-compatibility/output/sources.zip` passed;
  the archive contains the one declared input,
  `benchmark/comparison-report.md`.
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#commands-and-direct-results)
- [x] The SHA-256 of `benchmark/comparison-report.md` remains
  `d554d25a948511a32105181147ef5db1017757f02f79d0084e866b7ea6c4c50f`,
  matching `benchmark/renderer-compatibility/material-handoff.json`.
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#commands-and-direct-results)
- [x] `pdfinfo` reports a tagged three-page Letter PDF.
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#commands-and-direct-results)
=======
- [x] The matching `documents:check` command passed.
- [x] `unzip -t benchmark/renderer-compatibility/output/sources.zip` passed;
  the archive contains the one declared input,
  `benchmark/comparison-report.md`.
- [x] The SHA-256 of `benchmark/comparison-report.md` remains
  `d554d25a948511a32105181147ef5db1017757f02f79d0084e866b7ea6c4c50f`,
  matching `benchmark/renderer-compatibility/material-handoff.json`.
- [x] `pdfinfo` reports a tagged three-page Letter PDF.
>>>>>>> c543ffdb (test: record document renderer compatibility)
- [x] PDF pages rendered under
  `benchmark/renderer-compatibility/output/pdf-review/` were visually reviewed:
  cover hierarchy, body flow, table, repeated table header, headers/footers,
  and final-page conclusion are readable with no clipping or overlap observed.
<<<<<<< HEAD
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#visual-review)
- [x] Detailed command results and limits are recorded in
  `.hawp/work/evidence/2026/12/01/6d0254d1/evidence.md`.
  Evidence: [Trial record](../../../../../evidence/2026/12/01/6d0254d1/evidence.md#limits)
=======
- [x] Detailed command results and limits are recorded in
  `.hawp/work/evidence/2026/12/01/6d0254d1/evidence.md`.
>>>>>>> c543ffdb (test: record document renderer compatibility)

## Close Checklist

- [x] Outcome and evidence-backed verification recorded.
- [x] Evidence and status companion files created.
- [x] Plan moved to `work/closed/2026/12/01/6d0254d1/plan.md`.
- [x] Backlog row moved to Recently Closed.
- [x] Generated output remains in the ignored trial directory.
- [x] No renderer source, benchmark source, or client asset changed.
