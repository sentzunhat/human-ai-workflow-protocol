# Teach Markdown-first HAWP with a verifiable world clock handoff

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `a2b95b34-f5c4-45df-aa90-151d8ff4f4e6`
**Type:** improvement
**Reported:** 2026-12-22

---

## Input (verbatim)

> Add a HAWP work item for ZACATL and HAWP to improve the docs based on the findings here please

## Intake Summary

Show a first-time reader how to define, verify and hand off one small task in Markdown before choosing optional tooling.

## Current Context and Investigation

- The root `README.md` explains the five fields and optional checkpoint. Its “Start in five minutes” section opens with provider installation. `core/.hawp/kit/start-here.md` already has a minimal shape and `core/.hawp/kit/examples/` contains worked examples. Reuse these entry points.
- In the guided Zacatl conversation, a repeated request led to assumed setup progress and a proposed replacement of the greeting API. The intended next change was a device clock beside the existing UI. The agent also reported unavailable live GitHub access. The transcript does not establish why.
- A separate isolated test at Zacatl `3d5b3d6` verified the greeting after refresh. A learner’s own result remains unknown until reported. No world clock implementation or completed learner handoff was verified.

## Mission

Teach a reader to write one five-field work item, capture observable evidence and resume at the first unfinished milestone in a new session.

## Constraints and review

Low-risk documentation work. Keep v0.1 unchanged. No extra required fields, installation, CLI, account or repository access to write the work item. Distinguish optional tooling from the protocol. Use canonical sources and normal distribution checks if kit content changes. Do not hand-edit installed mirrors or generated copies.

## Plan

1. Add a short Markdown-only path in `README.md` before provider setup. Link a worked example under `core/.hawp/kit/examples/` from `core/.hawp/kit/start-here.md`. Explain when optional validation, search and provider setup help, with release-specific instructions kept separate.
2. Supply a copyable `task.md` using input, context, mission, constraints and output. Give one objective per milestone. Link the [official greetings example](https://github.com/sentzunhat/zacatl/tree/3d5b3d6e1a4f3a85f6e8ac2cd96e59527e3468d4/examples/fastify-sqlite-svelte) for context. Companion Zacatl item `sentzunhat/zacatl:d5a3da63` owns the setup fix. Avoid copying commands that can drift.
3. Show an optional checkpoint and two handoffs. If setup is unconfirmed, ask for the refresh result or first redacted error. If “Hello Winnipeg” entered with EN survives refresh as en, add the device clock in Svelte only. Preserve greetings and data. Distinguish recorded evidence, live inspection, proposed changes and pending checks.
4. Outline later work as separate examples of measurable outcomes. Format one instant across Winnipeg, London and Tokyo with seasonal offsets and date rollover. Save only favourite zone IDs locally and verify changes survive restart without per-second API requests.

## Outcome

Prepared the 0.0.27 patch on a local branch. The README now starts with a
Markdown-only task; the canonical kit includes the five-field world-clock
exercise and two alternative handoffs. The protocol itself was not changed.
The greetings app remains Zacatl's responsibility; this example proposes
the clock, it does not ship it.

Provider installs read `core/.hawp/kit`, but the release bundle used the
maintainer's installed kit. The two already differed in six usage guides on
tag 0.0.26. The release packer now uses the canonical source, with the six
previously released guides preserved there byte-for-byte. The checkout's
kit is materialized from source. A CI check extracts the actual bundle and
compares it with the canonical files, then validates it beside the starter
work scaffold. The work scaffold is not included in the release archive.

## Verification

- [x] First task. Evidence: the copyable task contains input, context, mission,
  constraints and output, with the check "Hello Winnipeg" / EN → en after
  refresh. The first file can be read without HAWP, a model, or an account.
  The pinned GitHub example URL returned HTTP 200 and its API listed the README.
- [x] Handoffs. Evidence: two independent, local, history-free Ollama requests
  to qwen3.5:4b received only the respective task and an instruction to distinguish
  evidence from next action. A asked for the missing refresh result; B asked for
  the existing Svelte file before editing it. Neither claimed live verification or
  replaced greetings. B did not explicitly repeat the learner's observed result.
  A separate gemma4:e2b trial also chose the right next action, but misclassified
  B's greeting result as unconfirmed. Treat the saved human observation, not
  either model's paraphrase, as the record. No actual application was run here.
- [x] Tests. Evidence: Go 1.26.12: go vet ./... and go test -count=1 ./...
  passed (75 tested packages). Distribution sync found zero generated changes.
  Source and extracted kits each passed all three kit checks, and repository
  work, kit and link checks passed. The extracted kit matched the source.
- [x] Packaging. Evidence: make dist VERSION=0.0.27 built six standard
  binaries. Local SHA-256 checks for the six files and the kit bundle passed.
  The native Darwin arm64 executable reported 0.0.27; the changelog extraction
  selected the 0.0.27 section. No non-native binary or optional ORT build
  was executed, and no workflow, tag or release was published.
- [x] Release baseline. Evidence: merged PR #53 is tagged 0.0.26 at 90edea54.
  Its public prerelease already lists six standard binaries, the kit, checksums
  and an optional Linux AMD64 ORT archive. This branch is one patch above it.

## Close Checklist

- [x] Reviewed the guidance, workflow changes and their limits.
- [x] Archived this item and removed its active backlog row.
- [x] Left merging, publishing and downstream installation to the maintainer.

**Status now:** done (verified local candidate, not a published release).
**Backlog:** [Active work and recently closed](../../../../../BACKLOG.md)
