# Publication Safety Guidelines

Use this review when deciding whether HAWP content belongs in the public core.

## Keep in Public Core

- protocol definitions
- reusable templates
- fictional or clearly generic examples
- neutral prompts and review aids
- guidance that applies across many repositories

## Keep Out of Public Core

- real product audits
- internal roadmap or strategy details
- client or employer-specific workflows
- personal notes or status artifacts from private work
- secrets, credentials, logs, or local environment details

## Rewrite Rule

If an example is useful but anchored to a real project, rewrite it into a generic scenario instead of deleting it.

Examples:

- private launch audit -> generic SaaS readiness audit
- private repo migration -> documentation migration example
- personal workflow note -> project planning workflow example

## Review Questions

- Could a stranger understand this without knowing the original author or projects?
- Does any example imply a private business plan, client relationship, or internal launch?
- Does this file contain names, paths, or artifacts that should stay private?
- Is the example still practical after generic rewriting?

## Output Rule

When a file is not clearly public-safe, classify it as one of:

- keep
- rewrite
- move to private overlay
- remove

## Public Distribution Metadata

Public repo owner names, package names, install URLs, and license references may remain when they are necessary for installation or attribution. They should not be treated as private leakage by default.

Preserve an already-public GitHub username in an existing GitHub noreply commit
identity such as `<numeric-id>+<username>@users.noreply.github.com` when
reviewing public attribution. Do not treat that pattern as a private personal
email address solely because it contains a username. This is not permission
to expose an arbitrary email address, other identity details, or unrelated
personal data, and it does not authorize rewriting commit history. Use generic
examples and apply the publication review separately to each other field.

If the repository is forked or mirrored internally, install and update snippets should explain how to replace the upstream `OWNER`, `REPO`, and `REF` values with the appropriate fork or mirror coordinates.
