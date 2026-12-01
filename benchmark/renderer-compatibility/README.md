# Document renderer compatibility trial

This is a contained technical compatibility trial for an external generic
Markdown-to-HTML/PDF renderer. It is **not** a scored HAWP benchmark run and
does not modify [the benchmark source](../comparison-report.md).

## Inputs and outputs

- Input: `benchmark/comparison-report.md`
- Renderer config: `benchmark/renderer-compatibility/report.json`
- Local provenance record: `benchmark/renderer-compatibility/material-handoff.json`
- Generated output: `benchmark/renderer-compatibility/output/` (ignored)

The source was selected because it is Markdown-only and non-client. Its exact
revision and SHA-256 are recorded in `material-handoff.json`.

## Reproduce

From the renderer repository, run the document commands with this repository
as the selected local workspace:

```sh
npm run documents:build -- benchmark/renderer-compatibility/report.json --root <hawp-repository-root>
npm run documents:check -- benchmark/renderer-compatibility/report.json --root <hawp-repository-root>
```

The generated directory should contain `report.html`, `report.pdf`, and
`sources.zip`. It is intentionally ignored so this technical trial does not
add generated binary artifacts to the HAWP source history.

## Boundaries

- No network retrieval or client content.
- No modifications to `benchmark/comparison-report.md`.
- The selected workspace root contains all source and output paths.
- The source archive is inspected as evidence but remains limited to the
  renderer's configured Markdown and raster inputs; the config and provenance
  record remain versioned beside the generated output.
