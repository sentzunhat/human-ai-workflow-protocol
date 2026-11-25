---
uuid: b152c56c
title: "Provider MCP smoke results 2026-10-25"
type: evidence
date: 2026-10-25
---

# Provider MCP smoke results

## Directly observed

- Local binary install: `make install VERSION=0.0.25` succeeded;
  `.hawp/bin/hawp version` reported `0.0.25`.
- `.hawp/bin/hawp check` passed kit (3 checks, 0 issues), work (0 issues,
  0 warnings), and links (152 Markdown files).
- In Cursor's fresh HAWP-bound chat, `hawp_search` with query `search index`
  and limit 1 returned `.hawp/kit/examples/mcp-intake-to-work-doc.md`.
  `hawp_work_validate` passed those same validation checks.
- Cursor's `hawp_work_doc` created the associated note. A follow-up validation
  passed. No approval prompt appeared for the write, so this does not verify
  manual approval enforcement.
- The prior fixed synthetic Cursor query returned 0 results and no source
  path; the different `search index` query returned one source. The zero-hit
  result is query-dependent evidence, not proof of a search failure.
- A direct Codex `hawp_work_doc` call created this evidence file scaffold.
  No meaningful content payload or Codex write-approval prompt was verified.

## Still unverified

- Copilot retest in a HAWP-bound VS Code session; its visible session was
  attached to an unrelated website workspace, which was left untouched.
- A client-enforced manual approval prompt for write-capable HAWP calls.
- Provider-reported token usage and full prompt sizes; these are outside the
  HAWP MCP server's observed payload boundary.
