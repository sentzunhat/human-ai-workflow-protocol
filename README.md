# HAWP — Human-AI Workflow Protocol

> The open workflow layer for humans and AI agents.
> Shape intent once. Carry it across agents, sessions, and handoffs.

**Your model can change. Your intent shouldn't.**

[![Validate Distribution Generated](https://github.com/sentzunhat/human-ai-workflow-protocol/actions/workflows/sync-distribution-generated.yml/badge.svg)](https://github.com/sentzunhat/human-ai-workflow-protocol/actions/workflows/sync-distribution-generated.yml)

---

HAWP keeps the shape of the work inside your project instead of leaving it
trapped inside an AI conversation.

Define what you are building, the context that matters, the constraints that
cannot drift, and what done looks like. Then hand that same intent to Claude
Code, Codex, Cursor, GitHub Copilot, Continue, or the next agent you decide to
use.

No hosted platform. No proprietary memory layer. No workflow lock-in. Just a
small open protocol, your repository, and optional local tooling when you want
more.

---

## Why HAWP?

Every AI session starts from zero. You re-explain the goal, the constraints, what done looks like. Midway through, the agent drifts. At handoff, context evaporates and the next session re-derives everything again.

The root cause: **intent is never locked before execution begins.**

AI agents are getting faster. The hard part is no longer getting an agent to
write code. The hard part is keeping the work aligned.

```text
human intent
     |
HAWP shape
     |
repo context + constraints
     |
Claude / Codex / Cursor / Copilot / Continue
     |
work + evidence + handoff
```

The agent can change. The shape stays.

---

## The protocol

At the center of HAWP is a deliberately small shape:

```text
input: |
  Build authentication for the API.

context: |
  Fastify service using PostgreSQL.
  Existing services use JWT access tokens.

mission: |
  Implement the authentication flow.

constraints: |
  Preserve the existing service architecture.
  Do not introduce a second authentication framework.
  Include tests.

output: |
  Working implementation with tests and a concise handoff.
```

The canonical v0.1 shape has five required fields and one optional checkpoint:

| Field | What goes here |
|-------|---------------|
| `input` | The request as received |
| `context` | Minimal background the agent needs |
| `mission` | The concrete objective — one sentence |
| `checkpoint` | Optional pause point or handoff marker |
| `constraints` | Hard limits and quality bars |
| `output` | What done looks like |

That is the protocol. Everything else in HAWP exists to make that shape easier
to create, retrieve, carry, validate, and reuse.

**HAWP is not** an agent runtime, an orchestration engine, a proprietary memory
system, a hosted AI platform, or another abstraction around your model. It
answers a smaller question: what does an AI agent need to understand before it
starts doing the work?

---

## One protocol. Three layers.

Use as much or as little as you need.

### 1. Shape

Plain text. Human-readable. Agent-readable. Portable.

Use HAWP with nothing more than Markdown when that is enough.

### 2. Kit + Work

```
.hawp/
  kit/     reusable guidance, templates, standards, and patterns
  work/    plans, backlog, evidence, decisions, and handoffs
```

The knowledge stays close to the code and evolves with the project.

### 3. Librarian

The `hawp` Go CLI turns repository knowledge into searchable agent context.

The `hawp` CLI ships with:

- **`hawp search <query>`** — hybrid lexical+vector search over kit and work docs
- **`hawp search --context`** — packs results into a single LLM-ready block with token cap and dedup
- **`hawp mcp`** — stdio MCP server; wire it into Claude Code, Cursor, or Continue in one command
- **`hawp init --provider <name>|all`** — provisions `~/.hawp/`, syncs the kit, and configures Claude, Cursor, Codex, GitHub/Copilot, plus Continue guidance
- **`hawp update`** — self-updates the binary and kit from the latest release (48h auto-update notifier built in; Windows uses manual binary replacement)
- **`hawp work new`** — scaffolds a new work item with UUID, plan file, and BACKLOG row

Maintainer and workflow-repair commands run from [`librarian/src`](./librarian/src/README.md),
including `work validate`, `work normalize`, `kit validate`, `distribution sync`,
and `providers sync`.

---

## Start in five minutes

**No install:** Open a text editor and save the five fields from the
[world-clock work item](core/.hawp/kit/examples/world-clock-handoff.md) as
`task.md`. Give it to a teammate or a fresh chat. Can they name the next
action and the result they need before touching any code? That's your first
HAWP handoff. You don't need Git, an account, a CLI or a model provider to
write or read it.

**Optional tooling:** Install a provider when you want editor integration.
The CLI can validate your repository's work records or search a larger kit;
it doesn't verify that a learner's app works.

Each guide is a single copy-paste block. Safe to re-run. Never overwrites `.hawp/work/`.

| Provider | Install | Update |
|----------|---------|--------|
| Claude Code | [claude/install/main.md](distribution/generated/claude/install/main.md) | [claude/update/main.md](distribution/generated/claude/update/main.md) |
| GitHub Copilot | [github/install/main.md](distribution/generated/github/install/main.md) | [github/update/main.md](distribution/generated/github/update/main.md) |
| Cursor | [cursor/install/main.md](distribution/generated/cursor/install/main.md) | [cursor/update/main.md](distribution/generated/cursor/update/main.md) |
| Codex | [codex/install/main.md](distribution/generated/codex/install/main.md) | [codex/update/main.md](distribution/generated/codex/update/main.md) |
| Continue | [continue/install/main.md](distribution/generated/continue/install/main.md) | [continue/update/main.md](distribution/generated/continue/update/main.md) |

Development channel guides: [distribution/generated/README.md](distribution/generated/README.md)

The install and update guides download the published binary for the host
platform, verify its release checksum, and place it at `.hawp/bin/hawp`
(`hawp.exe` on Windows). The source checkout keeps this binary local.

For a specific version or a manual download, open
[GitHub Releases](https://github.com/sentzunhat/human-ai-workflow-protocol/releases),
select the release you want (including any prerelease), and expand **Assets**.
Never pair a binary with checksums from a different release. See the
[release verification example](RELEASE.md#verify) for a checksum and version check.

```bash
# Build the local search index
hawp search index

# Optional semantic search
hawp search embed --backend ollama

# Or completely local
hawp search embed --backend onnx

# Connect all supported providers through MCP
hawp init --provider all

# Or configure only one provider without downloads or kit sync
hawp mcp configure --provider continue --repo-root .

# Shape the first task
open .hawp/kit/start-here.md
```

After that: use `hawp_search` from your agent instead of reading kit files directly. Ranked chunks at the token budget you set — no skimming.

If you use Codex in this repository, run
`hawp mcp configure --provider codex --repo-root .` from the repository root.
The CLI merges supported existing settings into the local `.codex/config.toml`;
it refuses unsupported configurations instead of replacing them. That file stays
gitignored because the local server configuration contains machine-specific paths.

---

## Built for the multi-agent world

HAWP does not try to become another AI IDE. It does not require your team to
choose one model vendor. It gives different agents a common contract for the
work.

```text
                     Claude Code
                     Codex
human -> HAWP -> repo -> Cursor
                     GitHub Copilot
                     Continue
```

Today those are provider adapters. Tomorrow there will be different models,
agents, editors, and runtimes. The protocol should survive all of them.

---

## Local by design

Your workflow should not require sending your entire project history to another
platform just to remember what you are building.

HAWP keeps protocol and work artifacts in the repository. Its tooling supports
local indexing, local retrieval, SQLite-backed usage data, Ollama, and
ONNX-based models. Cloud integrations can exist; they are not the foundation.

---

## Proof, not vibes

HAWP includes benchmarks because workflow infrastructure should be measurable.

Current search benchmarks against the kit include:

| Search mode | Latency | Quality |
|-------------|---------|---------|
| Lexical | <1 ms | 10 / 10 |
| Hybrid (lexical + vector) | 72 ms | 10 / 10 |
| Semantic (vector-only) | 479 ms | 9 / 10 |

Context shaping removes near-duplicate retrieval results before they reach the
model. In the 10-query benchmark, shaping reduced **estimated retrieved-context
tokens by 23%** overall (weighted by raw token count; the unweighted mean of
per-query reductions was **19%**). The densest query was reduced by **40%**.
See the [full context-shaping
results](benchmark/runs/2026-09-11-search-token-savings.md). In the downstream
Ollama run, the estimated payload reduction was **95% across 9 completed
queries**; one of 10 queries did not complete
([results](benchmark/runs/2026-09-12-downstream-token-savings-ollama.md)).
These are byte-derived estimates of selected payloads, not metered provider
tokens, end-to-end savings, or evidence of equivalent answer quality. The
downstream comparison excludes the model call that generated the shaped draft
and any retry costs. See [retrieval-quality evaluation](benchmark/README.md#retrieval-quality-evaluation)
for a paired check that separates evidence quality from payload size.

Full benchmark details: [benchmark/README.md](benchmark/README.md). Release
evidence lives under [`.hawp/work/evidence/`](.hawp/work/evidence/).

---

## Open source vision

Builders will not work with one AI agent. Different models will plan, research,
implement, review, test, and hand work to one another.

The missing primitive is not another chatbot. It is a durable way to express
intent.

HAWP is an experiment in making that primitive open: a workflow contract that
belongs to the builder, is readable by humans and agents, stays with the
project, and remains simple enough to use without the tooling.

The goal is not to make humans adapt to agents. The goal is to give humans a
durable way to tell agents what matters.

---

## Project structure

```text
.hawp/         HAWP running against this repository
core/          canonical protocol, kit, and provider sources
librarian/     Go CLI and local intelligence tooling
distribution/  generated install and update packages
benchmark/     evaluation and benchmark tooling
```

---

## Roadmap

Active development lives in [`.hawp/work/BACKLOG.md`](.hawp/work/BACKLOG.md).
The roadmap is deliberately incremental: prove each layer before making the
protocol itself more complicated.

---

## Contributing

Shared agent behaviors: `core/providers/shared/behaviors/` → materialize into provider packs with:

```bash
cd librarian/src && go run ./cmd/hawp distribution sync
```

See [librarian/README.md](librarian/README.md) for tooling details and validation commands.

Try it. Break it. Benchmark it. Bring an agent HAWP does not support yet.
Challenge the protocol.

---

## License

Apache 2.0 — see [LICENSE](./LICENSE).
