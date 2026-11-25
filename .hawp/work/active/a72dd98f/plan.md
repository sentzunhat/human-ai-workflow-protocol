# Evaluate HAWP for non-coding everyday work

**Backlog ID (Legacy):** — (UUID-native item)
**UUID:** `a72dd98f-91f3-43d6-aa65-0116f2f10324`
**Type:** improvement
**Reported:** 2026-11-25

---

## Input (verbatim)

> After sharing HAWP's latest public version, I received feedback relayed by an AI assistant that it may not be useful to someone who does not code. Research and improve the first-use experience for non-coding users without weakening HAWP's usefulness for technical work. Keep the study small, consent-based, privacy-safe, and evidence-led. Do not treat one person's feedback as representative.

## Intake Summary

Assess whether HAWP's public first-use path helps non-coders turn ordinary requests into clear, useful work plans. The reported reaction is a useful signal to investigate, not representative user evidence. Start with a small, consent-based usability study and improve only the documented friction points after reviewing the findings.

## Current Context

- The public repository's README opens with an API-authentication example. Its installation and setup path assumes repository and command-line familiarity.
- `.hawp/kit/start-here.md` offers a plain copy/paste template and says to keep it simple. The next usage guidance introduces exact repo-relative paths, CLI commands, providers, repository state and publish flows.
- The initial template may still feel like process overhead to a person who wants help with a non-technical task. This is a plausible usability gap, not proof that HAWP is not useful to non-coders.
- Existing work `1baa2747` measures opt-in HAWP-observable usage and workflow benefit, mostly around repeatable tool tasks. `b921093c` compares client capability use and fallback. Neither directly tests whether non-coders can start and finish an everyday planning task with HAWP.
- Do not use private personal, recruiting, or company content as test material. Do not treat one person's reaction or a small convenience sample as general evidence.

## Initial Analysis

**Directly verified:**

- The README's initial example is API authentication and the setup section requires repository/CLI familiarity.
- The HAWP start guide contains a copy/paste template, followed by technical operating guidance.
- Related work items `1baa2747` and `b921093c` exist, but their stated scopes are usage/benefit measurement and MCP client preference/fallback respectively.
- No dedicated non-coder first-use evaluation was found in the inspected active backlog.

**Inferred (not yet proven):**

- Claude's assessment as relayed by the owner may point to onboarding friction. It has not been tested with additional non-coding users.

**Likely scope:**

- Run a small exploratory study with 3–5 consenting non-coders using only synthetic everyday tasks. Compare a plain request with HAWP's current copy/paste template. Observe whether users can identify the goal, constraints, output and done condition; record completion, time, missing details, confusing terms and requests for help.
- Interview participants briefly about where they would use HAWP and what felt useful or burdensome. Keep findings de-identified and local/private; do not collect unrelated personal stories.
- Recommend a documentation or first-use change only when findings point to a specific repeated obstacle. Keep HAWP's locked v0.1 shape and technical path intact unless a separately reviewed decision changes them.
- Keep the study descriptive. A small convenience sample cannot establish general demand or broad usability.

## Risk + Review Gate

**Risk:** Medium — user research and public onboarding guidance may shape the protocol's first-use path.
**Gate:** Plan-ready for owner review. No participant outreach, product changes, public claims, or publication without a later explicit go-ahead.

## Backlog + Plan Link

**Status now:** plan-ready
**Plan file:** work/active/a72dd98f/plan.md

## Next Step

- [x] Investigation recorded above (required before planning)
- [x] Write an exploratory study plan with privacy and evidence limits
- [x] Move backlog status to plan-ready for owner review

## Options and sequence

1. Improve the template immediately from the single reaction. Rejected because the feedback is not yet diagnosed and may not generalize.
2. Run the bounded synthetic-task study, then make a narrow documentation change if multiple participants encounter the same friction. Recommended because it keeps the core protocol stable and bases edits on observed need.
3. Defer non-coder onboarding entirely. Not recommended yet because the public docs invite first use but the initial path may be needlessly technical.

## Next Step

- [ ] Owner reviews the study scope and chooses participants
- [ ] With consent, run the small synthetic-task study and record de-identified findings
- [ ] Propose a specific documentation change only if evidence supports one
- [ ] Keep broader usage/benefit measurement in `1baa2747` and client capability/fallback comparison in `b921093c`
