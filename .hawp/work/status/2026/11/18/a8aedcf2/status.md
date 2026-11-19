---
uuid: a8aedcf2-219c-4a65-8f6e-86c571404017
title: "HAWP continuity architecture checkpoint"
type: status
date: 2026-11-18
---

# HAWP continuity architecture checkpoint

## Decision

Keep one authoritative work reference across Intake, Activities, and Closure.
Context, Work, Release, and Execution are optional responsibilities at any
stage. Linked records retain their own authority. Humans and agents can work
alone or take manager, worker, reviewer, and approver roles within the existing
workflow. Preserve the five-field core and optional checkpoint.

## Continuation evidence

- A fresh agent read only the populated synthetic handoff in
  [the workflow loop guide](../../../../../../kit/usage/workflow-loop.md).
  It recovered the scoped link fix, simulated approval, open item status,
  remaining checks, and the point at which to stop for further approval.
- A separate fresh agent used a compact handoff and local repository access to
  resolve real item `97b2f5b8` on the MCP working tree. It matched the plan to
  the backlog, checked the referenced workflow, and recovered the next allowed
  step: review runner compatibility before editing. The experiment ended at
  reconstruction and did not exercise implementation.

## Open questions

Optional YAML still needs compatibility checks for current and legacy
records. Token savings still need a paired comparison on the same task and
model, including retrieved context and continuation accuracy.
