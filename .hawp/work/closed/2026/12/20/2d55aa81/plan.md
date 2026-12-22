# Portable Codex MCP configuration

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `2d55aa81-5a20-4a51-ad1b-55ea948bb6ec`
**Type:** bug
**Reported:** 2026-12-20

---

## Input (sanitized)

Fix the Codex launcher and empty backlog in HAWP and test both changes.

## Investigation

The generated command, arguments and working directory all embedded the installation path.

## Plan

Resolve the Git checkout at launch on POSIX systems, migrate old launch fields and preserve extra options as positional arguments. Keep native Windows setup.

## Outcome

Implemented and verified locally on 2026-12-20. No binary release published.

## Verification

- [x] Evidence: `go test ./internal/platform/mcp/configure ./internal/infrastructure/tomlconfig` passed from `librarian/src`. After moving a scratch checkout with spaces, setup produced identical bytes and launching from a nested directory listed seven tools. Native Windows execution remains unverified.

## Close Checklist

- [x] Regression covered and verification recorded.
- [x] Plan archived and backlog updated.
