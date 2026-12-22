# GitHub Copilot In VS Code

Follow the [shared setup and worker instructions](README.md) first.
This guide covers a local VS Code workspace, not GitHub-hosted coding agents,
Copilot CLI, or remote containers. Those require host-specific setup.

## Setup

`hawp init --provider github` syncs the GitHub instruction overlay and writes
the repo-local MCP configuration plus a HAWP custom agent. Use
`hawp mcp configure --provider github` when you want MCP configuration without
provisioning or kit sync. It writes `.vscode/mcp.json` with workspace-relative
paths and generates `.github/agents/hawp.agent.md`. The agent lists VS Code
`read` and `search` plus `hawp/hawp_search`, `hawp/hawp_usage` and
`hawp/hawp_work_intake`. It omits edits, execution and record creation.
Use a separately authorized session for validation or writes. Setup refuses
to replace a differing agent file. Review any existing customization first.

Merge this entry into `.vscode/mcp.json`; retain other servers and settings:

```json
{
  "servers": {
    "hawp": {
      "type": "stdio",
      "command": "${workspaceFolder}/.hawp/bin/hawp",
      "args": ["mcp", "--repo-root", "${workspaceFolder}"]
    }
  }
}
```

Use `hawp.exe` on Windows. In a multi-root workspace, configure the intended
folder explicitly. A remote extension host needs a compatible binary and paths
on that host, not your local computer.

## Verify

Run `MCP: List Servers` and inspect HAWP. Select the HAWP agent and verify
the enabled tools and client confirmation prompts. After `hawp search index`,
try this read-only test with an indexed phrase from the workspace.

```text
Use only HAWP MCP. Search for "backlog alignment" and report the source.
Call hawp_work_intake with input "Review backlog alignment without editing"
and query "backlog alignment". Report state and retrieval.query.
If a tool is unavailable or blocked, report that and stop. Do not write files.
```

Intake also needs a local model. Check the draft against the original request.
A running server alone does not establish successful tool calls.

VS Code uses `servers`, unlike Claude's `mcpServers`. Its Agent Host does
not read `.vscode/mcp.json` directly; VS Code forwards supported configurations.
See the [official configuration reference](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)
and [custom-agent tool configuration](https://code.visualstudio.com/docs/agent-customization/custom-agents).
This guide describes setup; see [connection verification](verification.md)
for current client test evidence.
