# Reconcile dependency audit policy and CI coverage for What to Ship

**Backlog ID (Legacy):** — (UUID-native item)

**UUID:** `9db80eb1`

**Type:** improvement

**Reported:** 2026-10-29

**Status:** `plan-ready`

---

## Current Request

> Plan how to address the gap between the security standard's dependency and CI
> audit requirements and this repository's current setup.
>
> Investigate current dependency manifests, lockfile, audit results, repository
> scripts, and available CI evidence. Re-run relevant audits and trace findings
> to direct/transitive dependency paths, distinguishing production from
> development and test tooling. Planning only: do not update dependencies,
> manifests, lockfiles, workflows, or standards; do not run `npm audit fix`.
> Treat unavailable external CI evidence as unknown, not proof CI does not exist.
>
> Add or update one HAWP backlog item and its active plan, including evidence,
> options, recommendation, risks, and acceptance criteria for later work.

## Scope and Guardrails

This is an evidence-led plan for policy and repository-check changes in
`sentzunhat/what-to-ship`. It does not implement the policy or remediate
packages. No manifests, lockfiles, workflows, or standards were changed, and
`npm audit fix` was not run. The audit commands below are read-only and use the
current npm advisory data, which can change over time.

## Investigation Evidence

### HAWP requirement

The canonical HAWP security guide, `.hawp/kit/standards/guidelines/security.md`,
currently says:

- run `npm audit` in CI and fail on high/critical severity;
- pin direct dependencies to exact or narrow ranges and avoid `*` or bare `^`
  in `dependencies`;
- review outdated dependencies at least each sprint.

This repository's package manifests and install path do not fully demonstrate
either the CI audit gate nor compliance with the direct-production range advice.

### What to Ship dependency and script state

Evidence was read from `package.json`, `package-lock.json`, `.npmrc`,
`src/platform/scripts/install-ci.mjs`, and `src/platform/scripts/install-ci.sh`
at HEAD `a9c3a7aa169d06d71bd0b9ac8eb501233b52cae1` on 2026-10-29.

- `package-lock.json` uses lockfile version 3 and records exact resolved
  package versions. `npm ci` therefore installs the committed resolution when
  run against the matching lockfile.
- `package.json` has a mixture of exact versions and semver ranges. Caret
  ranges remain on direct production dependencies including
  `@hookform/resolvers` and `zod`; multiple dev dependencies also use carets.
  Other direct dependencies, including `next`, are already exact.
- `.npmrc` sets `audit=false`. The repository's `install:ci` wrapper invokes
  `npm ci` with `--no-audit`; the shell installer documents the bounded `npm
  ci` flow. These installation paths intentionally do not perform an audit.
- `package.json` defines `test`, `typecheck`, `lint`, and `build`-related
  commands, but no dedicated audit script. The scripts establish available
  project checks; they do not establish which checks an external CI system
  runs.

### Fresh audit results

Using the repository-declared Node 26 runtime (Node 26.10.0 with npm 11.19.1),
`npm audit` and `npm audit --omit=dev` were rerun on 2026-10-29 against the
current registry advisory data. No dependency files were modified.

| Audit scope | Vulnerable package entries | Severity counts |
| --- | ---: | --- |
| Full dependency tree | 26 | 1 low, 9 moderate, 15 high, 1 critical |
| Production graph (`--omit=dev`) | 6 | 2 moderate, 3 high, 1 critical |

These are package entries in npm's audit report, not a count of unique CVEs;
one package can aggregate multiple advisories. The full audit's 20 additional
entries are absent from the production-only audit and belong to development,
build, test, or optional tooling paths. npm audit's dependency path establishes
presence in the graph, not exploitability, use in a deployed bundle, or
runtime reachability. The six production-graph entries need code/deployment
reachability review before making those stronger claims.

| Package and locked version | Severity | Manifest role / graph path | Production audit? |
| --- | --- | --- | --- |
| `@babel/core` 7.29.0 | low | transitive: `eslint-config-next` → `eslint-plugin-react-hooks` → `@babel/core` | no |
| `@cloudflare/vite-plugin` 1.37.1 | high | direct dev dependency | no |
| `@esbuild-kit/core-utils` 3.3.2 | moderate | transitive: `drizzle-kit` → `@esbuild-kit/esm-loader` → core-utils | no |
| `@esbuild-kit/esm-loader` 2.6.5 | moderate | transitive: `drizzle-kit` → esm-loader | no |
| `@vercel/og` 0.8.6 | moderate | transitive: `vinext` → `@vercel/og` | no |
| `baseline-browser-mapping` 2.10.30 | moderate | transitive: `next` → baseline-browser-mapping; also a dev path | yes |
| `brace-expansion` 1.1.14 | high | transitive: `eslint` → `minimatch` → brace-expansion (multiple installed nodes) | no |
| `browserslist` 4.28.2 | high | transitive dev peer path: `react-server-dom-webpack` → `webpack` peer → browserslist | no |
| `drizzle-kit` 0.31.10 | moderate | direct dev dependency | no |
| `esbuild` 0.28.0 | moderate | transitive dev tooling, including `wrangler` → esbuild | no |
| `fast-uri` 3.1.7 | moderate | transitive: `@hookform/resolvers` → optional peer `ajv` → fast-uri | yes |
| `fflate` 0.7.4 | moderate | transitive: `vinext` → `@vercel/og` → `satori` → `@shuding/opentype.js` → fflate | no |
| `image-size` 2.0.2 | high | transitive: `vinext` → image-size | no |
| `js-yaml` 4.1.1 | high | transitive: `eslint` → `@eslint/eslintrc` → js-yaml | no |
| `miniflare` 4.20260515.0 | high | transitive: `wrangler` → miniflare | no |
| `next` 16.3.4 | critical | direct production dependency (also present in dev peer graph) | yes |
| `react-server-dom-webpack` 19.2.6 | high | direct dev dependency | no |
| `satori` 0.16.0 | moderate | transitive: `vinext` → `@vercel/og` → satori | no |
| `sharp` 0.35.4 | high | optional transitive: `next` → sharp; also dev tooling path | yes |
| `source-map-js` 1.2.1 | high | transitive: `next` → `postcss` → source-map-js; also dev path | yes |
| `undici` 7.24.8 | high | transitive: `wrangler` → `miniflare` → undici | no |
| `vinext` 1.0.0-beta.5 | high | direct dev dependency | no |
| `vite` 8.0.13 | high | direct dev dependency | no |
| `wrangler` 4.92.0 | high | direct dev dependency | no |
| `ws` 8.18.0 | high | transitive: `@cloudflare/vite-plugin` → ws | no |
| `zod` 3.25.76 | high | direct production dependency (also transitive dev paths) | yes |

The production audit includes direct production `next` and `zod`, plus
transitive/optional `baseline-browser-mapping`, `fast-uri`, `sharp`, and
`source-map-js`. The audit output includes a critical Next.js advisory group
and a high Zod advisory group. npm's suggested Next.js update remains in the
16.x line; its suggested Zod version is 4.x, which crosses the current 3.x
major and requires compatibility review. Suggested versions are audit hints,
not approved remediation. Verify the individual advisory ranges and patched
versions again when implementation begins.

### CI evidence and limits

**Confirmed locally:** no workflow files were present under the inspected
checkout's `.github/workflows` path; no audit command is declared in the
package scripts; installation explicitly disables audit.

**Confirmed from connected GitHub evidence on 2026-10-29:** the inspected
commit had no combined-status entries; the connected Actions list returned
zero runs; the commit workflow-run lookup returned no workflow runs. A request
to inspect the private repository's workflow definitions was denied by the
connector's access boundary.

**Unknown:** whether GitHub Actions workflows exist on another branch or are
hidden/unavailable to this inspection; whether branch protection requires
checks; whether the repository uses external CI, security scanning, scheduled
updates, or organization-level policy. The available evidence does not prove
that the project has no CI. Before implementation, obtain maintainer-authorized
workflow and required-check evidence and identify the actual merge gate.

## Problem and Goal

The standard asks for a high/critical `npm audit` CI gate and discourages broad
caret ranges for direct production dependencies. The website currently has a
committed exact-resolution lockfile and uses `npm ci`, but its regular install
path disables audit, direct production ranges include carets, and the
available CI evidence does not show where checks run. Meanwhile, the fresh
production audit currently reports one critical and three high package
entries, so a policy-only change cannot substitute for triage and remediation.

The later implementation should establish a reproducible, explicit dependency
policy, ensure the real CI merge gate performs the required audit checks, and
triage current findings by severity, path, environment, and reachable use.

## Affected Files and Systems

- `.hawp/kit/standards/guidelines/security.md` — canonical policy language to
  review later; untouched by this planning task.
- What to Ship `package.json` and `package-lock.json` — direct range and
  resolved-version policy targets; untouched now.
- What to Ship `.npmrc` and `src/platform/scripts/install-ci.mjs` — install
  audit settings; determine later whether install remains quiet and a separate
  audit check is added; untouched now.
- What to Ship `.github/workflows/` and any external CI/branch-protection
  configuration — exact integration target is unknown until verified; no
  workflow edits are authorized by this planning task.
- Potential later security exception/advisory tracking record — only if a
  finding cannot be remediated immediately and an approved exception process
  exists or is established.

## Options

1. **Enforce exact versions for all direct dependencies.** Remove caret ranges
   from both production and dev dependencies and update the standard to require
   exact pins everywhere. This is explicit but increases routine maintenance
   and does not itself fix any vulnerable locked version. A lockfile still
   remains necessary for transitive dependencies.
2. **Require exact or narrow ranges only for direct production dependencies.**
   Permit semver ranges in dev/test tooling, require a committed lockfile and
   lockfile-respecting installs, and make lockfile updates reviewable. This
   follows the intent of the current HAWP wording while recognizing distinct
   production and tooling risk.
3. **Allow semver ranges when a committed lockfile and audit gate exist.**
   Update the standard to distinguish declared ranges from exact locked
   resolution; require `npm ci` and audit checks in the verified CI merge gate.
   This is consistent with the current repo's reproducible install model but
   needs a clear lockfile refresh and advisory-response policy.

## Recommendation

Use option 2 as the default policy: keep exact or deliberately narrow ranges
for direct production dependencies, allow normal semver ranges for dev/test
tooling under the committed lockfile, and require reviewable lockfile updates.
Clarify in the HAWP standard that a lockfile pins an install but does not
neutralize advisories or replace CI auditing. Preserve `--no-audit` for the
bounded install wrapper if needed, but add a separate explicit audit job to the
actual CI merge gate once its location is verified.

Run both a full-tree audit and `npm audit --omit=dev`. The production audit
should fail at high/critical; the full-tree audit should also surface all
findings and fail at high/critical unless a narrowly scoped, documented,
expiring exception is approved. Do not use broad `audit-level` lowering,
force upgrades, or blanket exclusions to make CI green. Triage current findings
by advisory, path, runtime use, and production/development role; remediate
compatible non-major updates separately from breaking major changes such as
Zod 3 to 4. If current high/critical findings require an exception during
rollout, record package, advisory, path, owner, rationale, mitigation, and
expiry/review date.

## Risks

- The full tree currently has high/critical findings in both production and
  build/test tooling; enforcing a gate immediately may block merges until
  remediation or approved exceptions are handled.
- A production dependency graph is not proof that a vulnerable code path is
  reachable in the deployed application. Conversely, dev tooling can affect
  source integrity or build outputs even if absent from runtime bundles.
- Exact-pinning every dependency can raise maintenance cost without improving
  the currently locked vulnerable versions by itself.
- An audit check attached to a non-required or inactive workflow would create
  false confidence. The actual merge gate and CI source must be confirmed.
- Advisory data and npm's recommended patched versions change; rerun audits
  during implementation and record the timestamp/runtime.

## Proposed Acceptance Criteria

- [ ] Current audit output is triaged by advisory and package path, with
  direct/transitive and production/dev/test role identified; production code
  and build reachability are reviewed before impact claims.
- [ ] The standard clearly states the direct production dependency range rule,
  dev/test range expectations, committed lockfile requirement, and the
  separate role of `npm ci` and `npm audit`.
- [ ] The real CI system and required merge checks are identified from
  maintainer-authorized evidence; absence of a local workflow file is not
  treated as proof that CI is absent.
- [ ] Full-tree and production-only audit commands run in the verified required
  CI path, with explicit high/critical behavior and a bounded exception process.
- [ ] Install-time audit suppression, if retained, is documented as separate
  from the required CI audit gate.
- [ ] Any dependency remediation is reviewed for compatibility, reflected in
  the lockfile, and validated with the repository's existing typecheck, lint,
  test, and build checks. No blanket force fix is used.
- [ ] No policy exception is open-ended; each exception has an owner and
  expiry/review date.

## Focused Checks for Later Implementation

- Verify each current advisory, patched range, and npm's available remediation
  against a fresh audit; repeat full and `--omit=dev` audit with the declared
  Node/npm versions.
- Use `npm explain <package>` and audit JSON paths to confirm every direct or
  transitive chain and whether the package is in the production graph. Inspect
  imports/build configuration for reachability; keep graph presence distinct
  from exploitability.
- Inspect authorized GitHub workflow definitions, branch protection/required
  checks, and any external CI configuration; record the exact job that gates
  merges. Do not infer coverage from absent local files or empty recent run
  history.
- After approved implementation, verify the audit gate fails on a controlled
  high-severity fixture or equivalent isolated test and passes only with
  patched dependencies or an approved scoped exception. Do not introduce a
  vulnerable dependency into the real application to test the gate.
- Run the existing project checks (`npm test`, `npm run typecheck`,
  `npm run lint`, and the approved build command) after dependency/config
  changes. Those project checks were not run for this planning-only task.
- Review the standard and package policy wording together so repository-local
  choices do not contradict the portable HAWP rule.

## Backlog and Plan

**Status:** `plan-ready`

**Plan:** `.hawp/work/active/9db80eb1/plan.md`

## Next Step

- [x] Search the HAWP backlog and active plans for an existing owner.
- [x] Inspect current dependency manifests, lockfile, install scripts, audit
  results, and available CI evidence.
- [x] Separate confirmed local/connected evidence from unavailable external
  CI and reachability questions.
- [x] Prepare dependency-policy options, recommendation, risk, acceptance
  criteria, and later checks.
- [ ] Review and approve before implementation.
