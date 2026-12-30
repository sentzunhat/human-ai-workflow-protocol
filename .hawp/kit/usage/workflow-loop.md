# Workflow Loop (Instruction-Based)

Multi-iteration work pattern for tasks that exceed one agent session or need explicit review between passes.
This guide is **prompt and artifact guidance only** — no CLI, bash scripts, or runtime orchestration.

HAWP remains a shaping protocol. The loop reuses existing work artifacts (BACKLOG, active plans, status reports, the optional `checkpoint` field) and extends [intake-workflow.md](intake-workflow.md); it does not replace it.

---

## When to Use

Use the Workflow Loop when:

- A backlog item is too large for one session (multi-file refactors, feature epics, audit remediation)
- You want a repeatable **continue → execute → review → approve/reject → reflect → retry or close** cycle
- Context must survive across sessions — with optional **autonomous** multi-pass runs (no human "loop again" between iterations)

Skip the loop for trivial one-shot items — follow intake workflow only.

---

## Loop Contract

Every loop run declares a fixed contract in the active plan. Agents read these fields before iteration 1 and honor them through the final handoff.

| Field | Required values | Purpose |
| ----- | --------------- | ------- |
| **Loop mode** | `autonomous` \| `gated` | Whether the agent auto-advances to iteration N+1 without human prompts |
| **Iteration budget** | `3` \| `5` \| `8` | Hard cap on execution passes for this loop run |
| **Current iteration** | integer (0 before first pass) | Tracks progress; handoff filenames use this number |
| **Auto-approve** | `true` \| `false` (optional) | Override medium/high per-iteration gates when stakeholders accept agent-only transitions |

Plan snippet: [../templates/workflow-loop-plan-section.md](../templates/workflow-loop-plan-section.md)

**Budget guidance:**

| Budget | Typical use |
| ------ | ----------- |
| **3** | Tight doc fixes, small refactors, validation-only passes |
| **5** | Default — feature slices, audit remediation, trial runs |
| **8** | Large epics where each pass is a scoped slice |

**Hard stops** (both modes): success transition, park, escalate, blocked, or budget exhausted → no further auto-advance.

**Final human gate:** After all N iterations **or** early success, update the
UUID-scoped status handoff at `.hawp/work/status/YYYY/MM/DD/<ID>/status.md`
(mark the final entry `success`) for human review before intake close.

---

## Relationship to Intake Workflow

| Intake step | Loop behavior |
| ----------- | ------------- |
| 1–3 Intake, Investigate, Plan | Once per backlog item (before the loop starts) |
| 4 Review gate | Applies at plan approval **and** at each iteration transition |
| 5 Implement | Repeats each iteration until done or parked |
| 6 Verify | Each iteration; evidence accumulates in the plan |
| 7 Close | Once when the item succeeds or is wont-fix |

The loop adds **iteration discipline** and **structured reflection** on retry. Closing still follows intake Step 7.

## Work Item Lifecycle and Responsibilities

A work item is one bounded objective with one authoritative work record and a
stable reference. Intake, activities, and closure are stages within that item;
they are not separate work items by default. HAWP's required shape remains
`input`, `context`, `mission`, `constraints`, and `output`, with the optional
`checkpoint` field. This section illustrates how to continue an existing item
across messages without saving each message as a separate event.

Responsibilities can be used at any lifecycle stage. Each may have zero, one,
or multiple providers:

| Responsibility | Example providers |
| -------------- | ----------------- |
| Context | HAWP Search, another approved context source |
| Work | HAWP Work, an external work tracker, Markdown |
| Release | What to Ship, another release tracker |
| Execution | Human, one or more agents, local tools, other MCP providers |

Choose one authoritative record for each domain. Other provider records are
references; a reference does not synchronize status, transfer ownership, or
authorize a write. Provider absence does not prevent use of the Markdown
workflow.

### Synthetic continuation example

Every fact and record below is fictional, created only to demonstrate
continuation. The identifier does not resolve to a real HAWP record, and no
repository link or test result is being reported.

**Work item:** `hawp-work:synthetic-doc-link-001` — fix one broken link in
`docs/guide.md`.

**Original request:** “Fix the broken link to the setup guide in
`docs/guide.md`. Do not change other documentation.”

**HAWP intake shape:**

- **input:** the original request above.
- **context:** synthetic report says the setup-guide link in `docs/guide.md`
  returns a not-found response; proposed destination is
  `docs/setup.md#install`.
- **mission:** correct only that one link and verify its destination.
- **constraints:** do not edit other documentation, rename files, or follow
  redirects by changing unrelated links.
- **output:** one corrected link plus a recorded focused check.
- **checkpoint (optional):** proposed link correction reviewed; implementation
  is authorized only for the single link described below.

**Authoritative record and responsibilities:**

- **Work:** HAWP owns the fictional authoritative record
  `hawp-work:synthetic-doc-link-001`.
- **Context:** an optional HAWP Search reference is
  `hawp-search:synthetic-result-01`; it is background only.
- **Release:** none selected.
- **Execution:** a coding agent may make the specifically approved one-link
  edit. No external provider is required. References do not synchronize state
  or grant write authority.

**Activities so far:**

1. **Investigation — complete, work item still open.** In this fictional
   scenario, the agent reports that the link target is missing and identifies
   `docs/setup.md#install` as the proposed destination. The finding and
   proposal are recorded in the existing plan. The activity is complete; the
   overall work item is not.
2. **Review — complete.** In this fictional scenario, a human reviewer checks
   the proposed destination and records approval to change only the setup-guide
   link in `docs/guide.md`. This approval does not cover other edits.

**Current synthetic status:** lifecycle stage is **Activities**; the
investigation and review activities are complete; the work item remains
**open**. Implementation and final verification have not happened.

**Verified within this fictional scenario:** the reported link is broken; the
proposed destination was reviewed; the one-link correction was authorized.
These are simulated facts, not findings about this repository.

**Unresolved:** the authorized edit has not been made; its final destination
check has not been run; the work item has not been closed.

**Unverified:** no claim is made that `docs/guide.md` or
`docs/setup.md#install` exists in the real repository, or that any real link
check passed.

#### Compact continuation handoff

> **Synthetic handoff — do not treat as a real task or authorization.**
>
> Work: `hawp-work:synthetic-doc-link-001` (fictional HAWP-owned record).
> Stage: Activities. Status: open.
> Mission: fix the one broken setup-guide link in `docs/guide.md` and verify
> its destination. Constraint: make no other documentation changes.
> Completed: investigation identified `docs/setup.md#install`; a human reviewer
> approved changing only that link.
> Unresolved: implement the link change and run a focused destination check.
> Next authorized action: edit only the setup-guide link in `docs/guide.md`,
> then report the diff and check result. Stop if that destination is missing or
> the edit requires any broader change; ask for approval before expanding scope.
> No release provider is selected or required.

A new agent can continue from this handoff without the prior messages: it has
the work reference, mission, constraint, completed activities, simulated
evidence, approval scope, and next action. It must not assume the synthetic
reference resolves or that the fictional evidence is true in a real checkout.

#### Synthetic work-item closure example

After the authorized one-link edit and a successful focused destination check,
the executor records the exact file change and check result in the existing
plan/evidence, then requests any required final approval. Once approved, close
the **work item** with the verified outcome and any unresolved concerns. This
closure is a hypothetical example; closing the investigation or review
activities above did not close the parent work item.

### Future multi-agent use

The same work item may have a manager coordinate bounded investigation,
implementation, and review activities performed by workers. These are
participant roles, not new responsibilities or lifecycle stages. One agent
may perform multiple roles where independence is not required; independent
review uses a separate agent/session or a human. A manager cannot grant human
approval authority by coordinating the work. Use existing file-ownership and
approval rules to prevent conflicting parallel edits. This example does not
add delegation automation or require multiple agents.

Do not add mandatory activity IDs or create a new work item for each message,
session, or activity. Use the existing plan, iteration log, status handoff, and
evidence paths above. Optional structured metadata such as YAML is a separate
compatibility proposal; Markdown alone remains sufficient.

---

## Participants (Interchangeable)

Any stage can be carried out by a **human** or an **agent**. Assign roles in the prompt, not in code.

| Role | Responsibility |
| ---- | -------------- |
| **Executor** | Implements changes per the active plan and current iteration brief |
| **Reviewer** | Reviews work against plan constraints; produces pass/issues (no implementation) |
| **Approver** | Decides transition: success, retry, park, or escalate |

**Agent-as-reviewer:** Use a **separate session** or explicit reviewer prompt so the reviewer does not continue implementing. Paste the iteration handoff and ask for review only.

**Human-as-reviewer:** Read the iteration status report and diff; reply with approve, reject, or park.

Risk levels from intake Step 4 still apply: low may auto-advance; medium/high require explicit approver sign-off at each transition **unless** `loop-mode: autonomous` with `auto-approve: true` in the plan.

---

## Autonomous vs Gated Mode

| Mode | Human "loop again" between iterations? | When to use |
| ---- | -------------------------------------- | ----------- |
| **autonomous** | **No** — agent continues 1→N in one session (or chained sessions) using the same Continue contract | Low risk, or `auto-approve: true`; doc improvements; bounded slices with clear verification |
| **gated** | **Yes** — agent stops after each handoff; human approver must reply before iteration N+1 | Medium/high risk (default); production code; ambiguous scope |

### Auto-advance rules (`loop-mode: autonomous`)

Proceed to iteration N+1 **without waiting** for human `approve` when **all** of:

1. Review outcome is `pass` (or issues are non-blocking and documented)
2. Transition is `retry` or `auto-advance` — not `park`, `escalate`, or `blocked`
3. `Current iteration` < **Iteration budget**
4. Risk is **low**, **or** plan sets **`auto-approve: true`**

Do **not** auto-advance when:

- Risk is medium/high **and** `auto-approve` is not `true`
- Review finds blockers or transition is `park` / `escalate`
- Budget is exhausted → default **park** or **escalate** with final summary handoff
- Early **success** → stop loop, run final human gate, then intake close

Gated mode is unchanged: executor stops after each handoff; approver must explicitly say `approve`, `retry`, `park`, or `escalate` before the next iteration.


### Bounded autonomy and short debug loops

Before the first execution, record the approved target revision or exact input
manifest, acceptance boundary, owner or named resume authority, iteration and
resource limits, prohibited actions, and stop conditions in the existing active
plan. No new required HAWP shape fields are introduced. Treat later scope
changes as new decisions with their own checkpoint; retain the frozen baseline
when reporting results.

- Explicit pause, park, revoked approval, resource limit, uncertain execution
  receipt, or a protection failure is a hard stop for that action. Do not lower
  a guard merely to qualify a retry. Resume only after the authority and
  limits of the original plan have been checked again and the authorized
  resume decision recorded. An automatic wake or new session is not approval.
- Auto-approve permits only in-scope iteration transitions. It does not
  authorize external publication, deployment, payment, destructive action,
  permission changes, or any broader scope. For a scheduled or otherwise
  consequential action, bind the existing approval to the exact artifact,
  destination, action and permitted time range; recheck before dispatch.
  Changed inputs, expired/revoked approval, or ambiguous results stay held
  until resolved. Never blindly retry a potentially completed action.
- Reuse a component only when its source revision/content digest, relevant
  dependency/input digests, configuration, target and toolchain identity
  match its independently accepted provenance. A changed relevant input or
  unknown identity invalidates reuse. A narrow reproduction or disposable
  overlay can isolate a failure without repeating unrelated expensive work;
  retain failure evidence, correct the smallest cause, and verify the changed
  boundary. Complete the separately required clean reproduction and target
  entry-point proof before final release acceptance.
- Record independent review against the exact result, not a claim that a
  worker finished. Distinguish source/record acceptance, built artifact
  integrity, bounded runtime acceptance, and final release clearance. These
  are distinct evidence categories, not additive product counts. A passing
  unit test, synthetic direct boot or artifact hash does not prove a complete
  installed product or authorized release. Preserve explicit partial and held
  results and unresolved acceptance cells.
- Keep measured times/resources, estimates, unknowns and their units/source
  separate. Record retries, attempted escalations and required owner blocker
  interventions separately from voluntary owner design/scope input. Do not
  count an intervention merely because the owner offered feedback. Compare
  like-for-like fixed windows and acceptance criteria; local payload estimates
  are not provider billing or evidence that HAWP caused a productivity change.

The authoritative work record remains the stable work item, its plan,
acceptance and evidence. A board or provider may project that record through
an explicit ID/status mapping. External-created work enters through existing
intake; do not duplicate an item or let a stale board overwrite canonical
state. Record conflicting revisions for review, and require independently
granted authority for external writes. This is an authoring pattern, not a
scheduler, orchestration engine, authorization service, or new Librarian
validator contract.

---

## One Execution Loop (Single Iteration)

```
1. CONTINUE   Load BACKLOG row, active plan, prior iteration artifacts
2. EXECUTE    Implement the smallest correct slice for this iteration
3. REVIEW     Reviewer checks against constraints and verification bar
4. TRANSITION Approver decides: success | retry | park | escalate
5. REFLECT    (retry only) Record what failed and what changes next iteration
6. RETRY/CLOSE Retry → next iteration; success → verify and close per intake
```

---

## Artifacts (Reuse Existing Paths)

Do **not** create new runtime folders (`loop-runs/`, per-field shape folders, etc.).

| Artifact | Location | Purpose |
| -------- | -------- | ------- |
| Coordination index | `.hawp/work/BACKLOG.md` | Status: `in-progress`, `plan-ready`, `parked`, etc. |
| Source of truth | `.hawp/work/active/<ID>/plan.md` | Plan + **Iteration Log** section (append each pass) |
| Iteration handoff | `.hawp/work/status/YYYY/MM/DD/<ID>/status.md` | Append one compact iteration entry per pass |
| Reflection on retry | Same status file or plan Iteration Log | What failed, what to try next |
| Evidence | `.hawp/work/evidence/YYYY/MM/DD/<ID>/evidence.md` | Large verification output |
| Pause marker | HAWP shape `checkpoint` field (optional string) | Short anchor in prompts only — not a log |

Template: [../templates/workflow-loop-handoff.md](../templates/workflow-loop-handoff.md)

---

## Starting a Loop

Prerequisites (from intake workflow):

1. Backlog row exists with plan file in `work/active/<ID>/plan.md`
2. Investigation and plan are complete; risk level set
3. Plan approved (or low-risk auto-approved)

Add to the plan file (full snippet: [../templates/workflow-loop-plan-section.md](../templates/workflow-loop-plan-section.md)):

```markdown
### Workflow Loop

**Loop status:** active
**Loop mode:** autonomous | gated
**Iteration budget:** 5
**Current iteration:** 0
**Executor:** agent | human
**Reviewer:** human | agent (separate session)
**Approver:** human | agent per risk gate
**Auto-approve:** false
```

**Plan file path:** Prefer `.hawp/work/active/<ID>/plan.md` so `hawp backlog validate` and loop Continue steps resolve the plan by ID without filename drift.

Set BACKLOG status to `in-progress`.

### Quick Start (first iteration)

1. Confirm plan at `.hawp/work/active/<ID>/plan.md` and BACKLOG row `in-progress`
2. Add **Workflow Loop** block + empty **Iteration Log** table to the plan (see above)
3. Set **Current iteration** to `0`; open a new executor session
4. **Continue:** increment to `1`, read BACKLOG → plan → latest handoff
5. **Execute** one scoped slice → append the handoff to `work/status/YYYY/MM/DD/<ID>/status.md`
6. **Review** (separate hat/session) → **Transition** (`approve` | `retry` | `park`) before iteration 2

---

## Stage Instructions

### 1. Continue

**Executor or new session** reads in order:

1. `.hawp/work/BACKLOG.md` — confirm item is active
2. `.hawp/work/active/<ID>/plan.md` — mission, constraints, **Loop Contract** fields, Iteration Log
3. `.hawp/work/status/YYYY/MM/DD/<ID>/status.md` if any
4. Linked evidence files

Increment **Current iteration** in the plan before executing (0 → 1 on the first pass; handoff filenames use this number).

#### Standardized Continue prompt (same input every iteration)

Use this block unchanged across iterations — only substitute `<ID>`, `<N>`, and the one-line objective from **Next try** or plan scope:

```text
input: |
  Continue Workflow Loop iteration <N> for <ID>.
  Read plan Loop Contract (mode, budget, current iteration).
  Read latest handoff and Iteration Log reflection if any.
  Execute only this pass scope: <one-line objective>

context: |
  Plan: .hawp/work/active/<ID>/plan.md
  Prior handoff: .hawp/work/status/YYYY/MM/DD/<ID>/status.md (latest entry, if exists)
  Loop mode: (from plan — autonomous | gated)
  Iteration budget: (from plan — 3 | 5 | 8)

mission: |
  Execute iteration <N> — implement the scoped slice; run review; record transition.
  If loop-mode is autonomous and auto-advance rules pass, immediately continue iteration <N+1> without waiting for human "loop again".

checkpoint: |
  Gated mode: stop after handoff — await human approve/retry/park.
  Autonomous mode: if budget remains and transition is retry/auto-advance, proceed to next iteration in same session.

constraints: |
  - Smallest correct diff; no scope creep
  - Path discipline per intake-workflow.md
  - Same output path every iteration: .hawp/work/status/YYYY/MM/DD/<ID>/status.md
  - Do not close the backlog item until final human gate after success or budget end

output: |
  Working changes + filled workflow-loop handoff template at fixed path above.
  Update plan Iteration Log row. If autonomous and budget remains, re-enter Continue for N+1.
```

#### Mandatory output (same every iteration)

Every execution pass **must** append a handoff to:

`.hawp/work/status/YYYY/MM/DD/<ID>/status.md`

Use [../templates/workflow-loop-handoff.md](../templates/workflow-loop-handoff.md). Append a row to the plan **Iteration Log**. Do not substitute ad-hoc paths or skip the handoff between autonomous iterations.

### 2. Execute

- Implement the iteration scope only (from plan Recommended Fix or last reflection **Next try**)
- Update plan **Implementation status** if needed
- Record repo-relative paths and verification attempts inline or in evidence

Stop when the iteration scope is done — do not auto-start review implementation fixes.

### 3. Review

**Reviewer** (human or agent in review-only mode) checks:

- Matches plan constraints and iteration scope
- Path discipline satisfied
- Verification claims separated: proven vs unproven
- No obvious scope creep or parallel-lane violations

Output a short review block:

```markdown
### Review (iteration N)

**Outcome:** pass | issues
**Findings:** (bulleted; evidence-backed)
**Blockers:** (if any)
```

Save in the iteration handoff under **Review** or inline in the plan Iteration Log.

### 4. Transition (Approve / Reject)

**Approver** decides:

| Decision | Action |
| -------- | ------ |
| **Success** | Item complete — run intake Step 6–7 (verify, close) |
| **Retry** | Go to Reflect; schedule iteration N+1 |
| **Park** | Move plan to `work/parked/`, BACKLOG → `parked` |
| **Escalate** | Status report to `work/status/`; hold for human decision |

**Gated mode:** Medium/high risk — approver must **explicitly** say `approve`, `retry`, `park`, or `escalate`. Low risk: executor may document auto-advance in the handoff if review passed.

**Autonomous mode:** Document transition as `auto-advance` when proceeding to N+1 per auto-advance rules. One human review at loop end (final handoff) unless early success triggers close checklist.

### 5. Reflect (Retry Only)

Append to plan **Iteration Log** and the status handoff:

```markdown
#### Iteration N — retry

**What failed:** (review findings or verification gaps)
**Root cause hypothesis:** (proven vs inferred)
**Next try:** (concrete scope for iteration N+1)
**Do not repeat:** (anti-patterns to avoid)
```

Set `checkpoint` in the next session prompt to the **Next try** one-liner.

### 6. Retry or Close

- **Retry:** New session reads handoff + reflection; increment iteration; return to Continue
- **Close:** Follow [intake-workflow.md](intake-workflow.md) Step 7; set Loop status **closed** in plan before move to `closed/`

After **max iterations** without success: default to **park** or **escalate** — do not unbounded retry.

---

## Iteration Log (in Plan File)

Add this section to the active plan when starting a loop:

```markdown
### Iteration Log

| Iter | Date | Outcome | Handoff |
| ---- | ---- | ------- | ------- |
| 1 | YYYY-MM-DD | retry | [status](../status/YYYY/MM/DD/<ID>/status.md) |
| 2 | YYYY-MM-DD | success | [status](../status/YYYY/MM/DD/<ID>/status.md) |
```

Keep rows compact. Detail lives in status files.

---

## Copy-Paste Prompts

**Start autonomous loop (executor — runs N iterations without mid-loop prompts):**

> Run Workflow Loop for `<ID>` in **autonomous** mode. Iteration budget: `<3|5|8>`. Read plan Loop Contract. For each iteration 1→N: use the standardized Continue prompt, execute scoped slice, review, append the handoff to `work/status/YYYY/MM/DD/<ID>/status.md`, update Iteration Log. Auto-advance per plan rules. Stop at success, park, blocked, or budget exhausted. Produce final summary handoff for human review.

**Start next iteration (executor — gated mode):**

> Continue Workflow Loop for `<ID>` iteration `<N>`. Read the active plan, latest status entry, and reflection. Execute only the **Next try** scope. Append the handoff to `work/status/YYYY/MM/DD/<ID>/status.md`. Stop before transition — I will approve or reject.

**Review-only (agent reviewer):**

> You are the **reviewer only** for `<ID>` iteration `<N>`. Read the plan, diff, and handoff. Do not implement. Output pass/issues with evidence. No transition decision unless I am the approver and risk is low.

**Human approver (short):**

> Review iteration `<N>` for `<ID>`. Handoff: `<path>`. Reply: `approve` | `retry: <reason>` | `park` | `escalate`.

---

## Parallel Safety

- One plan file per backlog ID — never two executors on the same ID
- Respect **Overlapping files** and **Can implement now** in the plan
- Unrelated working-tree changes are lane boundaries — do not touch

See [../standards/patterns/parallel-work-guardrails.md](../standards/patterns/parallel-work-guardrails.md).

---

## What This Is Not

- Not a CLI or librarian runtime (future optional tooling — see TASK-079 plan Phase 1+)
- Not a state machine, memory store, or validator
- Not a replacement for intake workflow or status reports

---

## Quick Reference

| Question | Answer |
| -------- | ------ |
| Where is state? | Plan file + BACKLOG + status handoffs |
| Must user say "loop again"? | **No** in `autonomous` mode; **yes** in `gated` mode between iterations |
| How to set 3/5/8 runs? | Plan field **Iteration budget:** `3` \| `5` \| `8` |
| Same input each pass? | Standardized Continue prompt block (plan + last handoff + log) |
| Same output each pass? | Append the handoff at `.hawp/work/status/YYYY/MM/DD/<ID>/status.md` |
| How to pause? | Park per intake; optional `checkpoint` string in prompts |
| Who approves? | Per-iteration in gated mode; final human gate after autonomous run |
| Failed iteration? | Reflect → append Iteration Log → retry or auto-advance |
| Done? | Intake close checklist + loop marked closed |

Related: [intake-workflow.md](intake-workflow.md), [status-report.md](status-report.md), [start-here.md](../start-here.md)
