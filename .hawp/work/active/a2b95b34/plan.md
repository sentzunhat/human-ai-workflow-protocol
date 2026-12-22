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

## Output and acceptance checks

- [ ] A reader can copy the Markdown example and identify the goal, constraints and first visible check without installing anything. The five fields stand alone when checkpoint is omitted.
- [ ] Rehearse both handoffs in fresh sessions with only the saved work item and the stated evidence. Record the next action and confirm neither assumes a command ran, claims unavailable live checks or replaces greetings.
- [ ] Verify links, examples and applicable distribution checks. Clearly label unexecuted exercises and distinguish a proposed tutorial from released functionality.

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** `.hawp/work/active/a2b95b34/plan.md`
**Backlog:** [Active work](../../BACKLOG.md)
