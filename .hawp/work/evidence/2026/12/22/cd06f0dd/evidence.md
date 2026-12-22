---
uuid: cd06f0dd
title: "Nested Codex workspace and intake verification"
type: evidence
date: 2026-12-22
---

# Nested workspace and intake verification

## Environment and scope

Go 1.26.12 on macOS arm64, in an isolated clone of PR #53. The smoke
used a synthetic outer Git repository and a child HAWP workspace with a
space in its name. Each had its own freshly built HAWP executable and
one distinct indexed document. No real downstream repository, hosted
service, real data, credentials, or model endpoint was involved.

## Checks

- `go test ./...`: passed, including the generated shell launch tests and the
  focused/repeated/ambiguous intake retrieval test.
- `go vet ./...`: passed.
- `go build -o <scratch>/hawp ./cmd/hawp`: passed.
- Built HAWP indexed each fixture, generated scoped configuration using
  `hawp mcp configure --provider codex --repo-root <child>`, and launched
  the actual generated command and arguments. The local JSON-RPC client
  asserted initialize, the seven-tool catalog, the child hit, and zero parent
  hits. It then repeated the check after relocating the child and confirmed a
  missing child executable could not fall back to the parent.

## Terminal result

```text
PASS: real hawp mcp configure wrote portable project config
PASS: launch from nested subdirectory; initialize, 7 tools, child-only indexed result
PASS: same configuration after relocation; initialize, 7 tools, child-only indexed result
PASS: incomplete child stops without launching parent installation
```

## Limits

The launcher smoke deliberately invokes the generated configuration directly.
It is not a fresh Codex or VS Code editor acceptance run. Hosted Quality and
other native release targets are separate checks.
