# HAWP GitHub discoverability audit

Captured 2026-12-12. Read-only audit of the public repository and primary platform/search documentation. This note is a draft on `research/github-visibility-hawp`, created from committed `feature/marketing` tip `cbc759f69f890fa07d10021f01971f1ae3e14ef2`; it is not a claim that marketing changes have shipped.

## Public repository state observed

Repository: <https://github.com/sentzunhat/human-ai-workflow-protocol>

GitHub repository API readback at capture:

- Default branch: `main`; public main tip: `846233d2e92b77cc7de1e81c73b103aa5bad4ecc` (`docs(work): plan cross-agent context handoff evaluation spike`, 2026-11-25).
- Description: unset. Homepage: unset. Topics: none.
- Issues are enabled; Discussions are enabled. The public REST issues listing showed two open pull requests (#47 website/Pages, #46 MCP/provider setup), not user issues. The discussions categories endpoint was not available from the REST route used, so no claim is made about discussion activity.
- Latest published GitHub release observed: `0.0.24`, “HAWP librarian v0.0.24”, published 2026-10-01. Releases `0.0.23` and `0.0.22` precede it. The Go module declares `github.com/sentzunhat/hawp/librarian/src` and Go 1.26. The current root README has no package-registry or pkg.go.dev install link surfaced in its opening/get-started section; it links to repository-hosted generated provider install/update guides. The latest release API readback showed 10 assets (`checksums.txt`, platform binaries, and archives), with download counts ranging from 0 to 39 at capture.
- Public README calls HAWP “The open workflow layer for humans and AI agents,” describes a portable protocol, names Claude Code, Codex, Cursor, GitHub Copilot and Continue, explains the six-field task shape, shows setup paths and benchmark evidence, and links to generated install guides, librarian docs, benchmark docs, and project structure. It has a conceptual protocol example but no separate `examples/` directory surfaced in this audit.
- Root README is GitHub’s displayed entry point. `distribution/generated/README.md` is the provider install index; `librarian/README.md` and `librarian/src/README.md` are CLI/developer references; `benchmark/README.md` is supporting evidence. These source files are present in public `main`. The root README has a short Contributing section linking `librarian/README.md`; this audit found no dedicated `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, issue-template or discussion-template path in the public-main tree.
- Existing library binaries are published through GitHub Releases; this is tangible software distribution and should be linked more directly from install documentation when current release instructions are accurate. Do not imply a package ecosystem that does not exist.

## What is discoverable where

**GitHub repository search:** GitHub's repository search supports name, description, topics, and README content (`in:name`, `in:description`, `in:topics`, `in:readme`). Without `in:`, repository-name/description/topics are searched; README phrases can be queried explicitly. This makes the currently blank About fields an easy, truthful metadata gap. GitHub topics also provide topic browsing/search pages. GitHub states code search is limited to default branches; GitHub Pages websites themselves are not searchable on GitHub, while source that exists on the default branch can be searched. Thus moving website/source metadata into a feature branch alone does not improve public-main code or README search until merged.

**GitHub repository visit:** GitHub says README is often the first thing a visitor sees. The opening already communicates the promise and broad product idea. Sharpen the first two lines around what the protocol actually does and who benefits; then put a working first action and proof early. Preserve the critical boundary: HAWP shapes/carries work; it is not a runtime/orchestrator/memory platform. Explicitly link installation to tested release instructions and the current latest release, with platform support and version caveats.

**External web search:** Search engine crawling/indexing is independent from GitHub's internal repository search and does not guarantee placement. Sampled public web queries for `"Human-AI Workflow Protocol"`, `"HAWP" "AI agents" workflow protocol GitHub`, `"ai workflow protocol" agent context handoff`, and `"human ai workflow protocol"` surfaced the GitHub repo for the exact project name; broader phrases returned adjacent projects and unrelated meanings. Search result snippets appeared stale relative to current API state, illustrating crawl/index lag. Treat these as a reproducible query set, not ranking evidence.

The existing website work is not public on `main` at this capture; the public API still reports main at the 2026-11-25 SHA. Website host/domain, canonical URL, Pages configuration, and post-merge SEO must be verified separately. A separate product website can support external search, but it does not replace GitHub's About fields, README, release links, or default-branch visibility. No website changes are proposed in this note.

## Suggested About metadata

**Description (draft):**

> Open-source, Markdown-first protocol and Go CLI for shaping AI-agent work, preserving project context, and carrying portable handoffs across tools.

This wording names the category, format, tool, and job without claiming orchestration, hosted memory, or guaranteed outcomes.

**Topics (up to eight; retain only those that match the maintained project):**

- `ai-agents`
- `ai-workflow`
- `context-engineering`
- `developer-tools`
- `human-ai-collaboration`
- `markdown`
- `mcp`
- `workflow`

GitHub's guidance recommends lowercase letters, numbers, and hyphens, and allows up to 20 topics. Eight focused terms are ample; review existing topic usage and choose recognized topic pages where possible instead of creating near-duplicates.

**Homepage:** set only to the owner-verified, live canonical product site after DNS/HTTPS is confirmed. At capture the repo's homepage is blank; do not set a proposed hostname as though it were live.

## Ordered actions

1. **Close the public-main content gap.** Review whether the queued website/MCP work should be merged and ensure the root README on `main` accurately explains HAWP's current scope. Retain the concise identity, field-shape example, provider coverage, and beginner path. Add a short section distinguishing task shaping from agent runtime/orchestration and link a minimal end-to-end example.
2. **Improve first-run and distribution linkage.** Link prominently to `distribution/generated/README.md`, current stable provider guides, and [the latest GitHub Release](https://github.com/sentzunhat/human-ai-workflow-protocol/releases/latest). Explain prebuilt binaries versus source builds, supported platforms, and verified installation. Keep the short contribution link visible; consider a dedicated contributing guide and issue/discussion routing if maintainers want to lower that barrier. Consider a small root `examples/` directory only if it contains canonical, maintained examples; do not add boilerplate keyword pages.
3. **Set About metadata after reviewing current wording.** Apply the description above, choose up to eight accurate topics, and set the homepage only after a live canonical URL is owner-verified. These are GitHub repository settings, not edits made by this branch.
4. **Connect contribution and discussion paths.** From the README, link to the actual contribution guide and enabled Discussions entry point. Keep support questions, feature proposals, and bug reports routed to the corresponding place. Confirm a useful welcome/category structure before promoting Discussions; do not manufacture activity.
5. **Measure consistently.** Capture a date-stamped baseline after merged README and metadata are live, then compare at +7 and +28 days: GitHub Insights views/unique visitors, clones/unique cloners, referring sites, popular paths, stars/forks, release asset download counts, and Search Console impressions/clicks/indexing for verified site URLs (if available). Repeat a fixed query sheet in GitHub repository search (`"Human-AI Workflow Protocol" in:readme`, `ai workflow in:description`, `ai-agents in:topics`, plus the exact repo name) and external search engines with date, locale, and logged-in state recorded. Interpret search samples qualitatively; do not claim rank gains from a handful of manual queries.

## Branch edits vs external/repository actions

A local branch can revise README wording, improve links/examples, and preserve this research note for review. Such edits become discoverable on GitHub only once the relevant branch is merged to the default branch. Repository description, homepage, and topics are settings and require a later authorized repository settings change. Enabling or shaping Discussions, publishing releases, changing the default branch, configuring Pages/DNS, Search Console verification/submission, and changing web analytics are external actions outside this draft. No settings, branches on GitHub, releases, issues, discussions, messages, deployment, or default-branch changes were made.

## Sources

Primary/current documentation consulted 2026-12-12:

- GitHub, [Searching for repositories](https://docs.github.com/en/search-github/searching-on-github/searching-for-repositories) — name, description, topics, README qualifiers.
- GitHub, [Classifying your repository with topics](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/classifying-your-repository-with-topics) — purpose, topic search/browsing and topic rules.
- GitHub, [About the repository README file](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes) — first-visit role and file surfacing.
- GitHub, [Using GitHub Code Search](https://docs.github.com/en/search-github/github-code-search/using-github-code-search) and [About searching on GitHub](https://docs.github.com/en/search-github/getting-started-with-searching-on-github/about-searching-on-github) — default-branch code-search limit and GitHub Pages/source distinction.
- GitHub, [Quickstart for GitHub Discussions](https://docs.github.com/en/discussions/quickstart) — purpose and enablement.
- GitHub, [About releases](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases) — release discovery, assets, and download metrics.
- Google Search Central, [How snippets are created](https://developers.google.com/search/docs/appearance/snippet) — page content and query-dependent snippets; no guaranteed manual description.
- Google Search Central, [JavaScript SEO basics](https://developers.google.com/search/docs/crawling-indexing/javascript/javascript-seo-basics) — crawl/render/index phases and pre-rendering's broader compatibility/performance benefits.
- Live public repository readbacks: [repository page](https://github.com/sentzunhat/human-ai-workflow-protocol), [main README](https://github.com/sentzunhat/human-ai-workflow-protocol/blob/main/README.md), [release list](https://github.com/sentzunhat/human-ai-workflow-protocol/releases), [GitHub REST repository endpoint](https://api.github.com/repos/sentzunhat/human-ai-workflow-protocol), and [latest release API](https://api.github.com/repos/sentzunhat/human-ai-workflow-protocol/releases/latest).
