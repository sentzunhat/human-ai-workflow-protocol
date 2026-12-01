---
uuid: 6d0254d1
title: "Document renderer compatibility trial"
type: evidence
date: 2026-12-01
---

# Document renderer compatibility evidence

## Scope

This evidence covers a contained rendering trial only. The owner repository
provided `benchmark/comparison-report.md`; an external renderer was invoked
with the owner repository as its explicit local workspace root. No network
retrieval, source edit, or client material was involved.

## Commands and direct results

```text
npm run documents:build -- benchmark/renderer-compatibility/report.json --root <owner-workspace>
=> benchmark/renderer-compatibility/output/report.html
=> benchmark/renderer-compatibility/output/report.pdf
=> benchmark/renderer-compatibility/output/sources.zip
=> headings: 2; links: 0
=> table: 3 columns / 5 rows; header display: table-header-group
=> browser: Chromium 145.0.7632.6

npm run documents:check -- benchmark/renderer-compatibility/report.json --root <owner-workspace>
=> check: passed
```

`unzip -t benchmark/renderer-compatibility/output/sources.zip` passed. The ZIP
contains exactly `benchmark/comparison-report.md`.

`pdfinfo benchmark/renderer-compatibility/output/report.pdf` reported a tagged,
three-page Letter PDF (612 x 792 points).

The source SHA-256 was verified as
`d554d25a948511a32105181147ef5db1017757f02f79d0084e866b7ea6c4c50f`, matching
`benchmark/renderer-compatibility/material-handoff.json`.

## Visual review

Pages rendered to
`benchmark/renderer-compatibility/output/pdf-review/page-1.png`,
`benchmark/renderer-compatibility/output/pdf-review/page-2.png`, and
`benchmark/renderer-compatibility/output/pdf-review/page-3.png` were inspected.
The cover was readable; the body retained list hierarchy and inline code; the
three-column table was legible with its header repeated on the next page;
headers, footers, and the final conclusion were present without clipping or
overlap.

## Limits

This proves compatibility for one Markdown-only, neutral-layout document. It
does not establish branded-template support, complex image treatment,
multi-document linking, or parity with bespoke ReportLab layouts. The source
archive intentionally excludes the config and provenance record; those remain
versioned beside the owner-local output as documented in
`benchmark/renderer-compatibility/README.md`.
