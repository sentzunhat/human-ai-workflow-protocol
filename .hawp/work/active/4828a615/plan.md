# Evaluate a clean recording VM for HAWP and Zacatl

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `4828a615-3685-47a9-80f9-e6edf57d1c14`
**Type:** decision
**Reported:** 2026-12-09

---

## Input (verbatim)

> Review whether a disposable virtual machine with free VS Code tooling is worth setting up for informational HAWP and Zacatl videos.

## Intake Summary

Decide whether a disposable VM is worth the setup and maintenance for repeatable,
safe instructional recordings of HAWP and Zacatl in VS Code.

## Current Context

Use a clean, synthetic demo under public-repo-safe conditions. Treat VS Code,
account sign-in, GitHub Copilot Free or another optional AI provider, and VM
hosting as separate choices; check current limits and terms rather than assuming
any account or hosted runtime is free.

## Investigation to run

- Compare a separate local VS Code profile and throwaway checkout, a local
  disposable VM with a restorable snapshot, and a hosted VM only if it adds value.
- Check end-to-end HAWP tools and Zacatl setup and demos, account and extension
  requirements, CPU architecture, setup/reset time, recording performance,
  visible secrets or personal files, and recurring cost.
- Pilot one short synthetic story: open the prompt and work item in HAWP, make
  one simple Zacatl change, run a test, and show the outcome slowly enough to
  read. Test both the local baseline and a reversible VM only after approval.
- Deliver a VM or no-VM recommendation, the reason it wins, cost and reset
  estimates, and the smallest repeatable recording checklist. Prefer the local
  profile if it provides a clean screen and repeatable reset without a VM.

## Risk + Review Gate

**Risk:** Low for comparison and paper planning; medium for provisioning,
account/extension sign-in, or using real data.
**Gate:** Item creation only. No VM, account, paid resource, credential,
recording publication, or real company data use without separate approval.

## Backlog + Plan Link

**Status now:** inbox
**Plan file:** work/active/4828a615/plan.md

## Next Step

- [ ] Investigation recorded above (required before planning)
- [ ] Write or update the plan file
- [ ] Move backlog status accordingly

## No-VM baseline to evaluate first

Use a disposable sample checkout and a new VS Code window with separate user
data and extension directories and extensions disabled. Keep sign-in and
Settings Sync off and record only that window. Portable Mode can override
the directory flags; an isolated editor instance does not isolate terminal
environment variables, the operating system, or other windows. See [VS
Code CLI options](https://code.visualstudio.com/docs/configure/command-line).

For a roughly 45-second rehearsal, give the HAWP handoff a readable hold,
then show one existing Zacatl layer and its expected behavior. Leave out an
authenticated extension, live agent, or shell until the story needs one.
Check the exported frames for account identifiers, paths and notifications.
Compare reset time and readability first; consider a disposable VM when
authenticated tooling, cleaner shell/process separation or repeatable
multi-app state justifies it. This note did not provision or record anything.

## Feasibility readback — 2026-12-10

The Dot cloud computer already runs Debian 13 on x86-64 (9.7 GiB memory and
about 60 GiB free at the check). It does not expose VMX/SVM CPU flags or
`/dev/kvm`; the VirtualBox driver and CLI and the host kernel build tree
were absent. The task runs unprivileged. This rules out treating a nested
VirtualBox guest as a supported, hardware-accelerated recording setup here.
FFmpeg is present, but VS Code desktop, Xvfb and QEMU were not installed.
No VM or recording was started. See [Oracle nested virtualization](https://download.virtualbox.org/virtualbox/7.2.2/UserManual.pdf#page=225).

The Mac is arm64 and already has desktop VS Code. Use its clean local VS Code
profile and a public-safe synthetic HAWP/Zacatl sample for the first
rehearsal. Record the window, validate a scrubbed terminal environment if it
is shown, and review the captured frames before sharing. If the rehearsal
requires stronger OS-level reset/isolation, evaluate a local Debian ARM64
guest with a snapshot; an x86 guest is not supported by VirtualBox on
Apple silicon. See [Oracle host and guest support](https://docs.oracle.com/en/virtualization/virtualbox/7.2/user/installation.html).
No install, cloud purchase, sign-in, or account changes were made.
