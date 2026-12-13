package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configureFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, path := range []string{hawpBinaryPath(root), filepath.Join(root, ".hawp", "work", "BACKLOG.md")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestConfigureFreshAndRepeat(t *testing.T) {
	root := configureFixture(t)
	if err := Configure(root, []string{"claude", "codex", "cursor", "github"}); err != nil {
		t.Fatal(err)
	}
	agentPath := filepath.Join(root, ".github/agents/hawp.agent.md")
	firstAgent, err := os.ReadFile(agentPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"claude", "codex", "cursor", "github"}); err != nil {
		t.Fatal(err)
	}
	secondAgent, err := os.ReadFile(agentPath)
	if err != nil || string(secondAgent) != string(firstAgent) {
		t.Fatalf("repeated install changed Copilot agent: %v", err)
	}
	for _, name := range []string{".mcp.json", ".codex/config.toml", ".cursor/mcp.json", ".vscode/mcp.json"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || !strings.Contains(string(data), "--repo-root") {
			t.Fatalf("%s: %s %v", name, data, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, ".hawp/work/BACKLOG.md"))
	if err != nil || string(data) != "fixture" {
		t.Fatal("modified backlog", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".hawp/kit")); !os.IsNotExist(err) {
		t.Fatal("created kit")
	}
	agent, err := os.ReadFile(agentPath)
	if err != nil {
		t.Fatal(err)
	}
	agentText := string(agent)
	for _, deniedTool := range []string{"  - edit\n", "  - execute\n", "  - hawp/hawp_work_new\n", "  - hawp/hawp_work_doc\n", "  - hawp/hawp_work_reshape\n"} {
		if strings.Contains(agentText, deniedTool) {
			t.Fatalf("default Copilot agent grants write-capable tool %q:\n%s", strings.TrimSpace(deniedTool), agentText)
		}
	}
	if !strings.Contains(agentText, "does not grant workspace edit/execute or HAWP work-record write tools") {
		t.Fatal("default Copilot agent does not document its limited permissions")
	}
	frontmatterEnd := strings.Index(agentText, "\n---\n")
	toolsStart := strings.Index(agentText, "tools:\n")
	if toolsStart < 0 || frontmatterEnd <= toolsStart {
		t.Fatalf("Copilot agent has no valid tools frontmatter:\n%s", agentText)
	}
	var actualTools []string
	for _, line := range strings.Split(agentText[toolsStart+len("tools:\n"):frontmatterEnd], "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "- ") {
			t.Fatalf("unexpected Copilot tool entry %q", line)
		}
		actualTools = append(actualTools, strings.TrimPrefix(line, "- "))
	}
	expectedTools := append(append([]string{}, hawpCopilotWorkspaceTools...), hawpCopilotTools...)
	if len(actualTools) != len(expectedTools) {
		t.Fatalf("Copilot tools = %v, want exactly %v", actualTools, expectedTools)
	}
	for i := range expectedTools {
		if actualTools[i] != expectedTools[i] {
			t.Fatalf("Copilot tools = %v, want exactly %v", actualTools, expectedTools)
		}
	}
	if strings.Contains(string(agent), "hawp/*") || !strings.Contains(string(agent), "target: github-copilot") {
		t.Fatalf("Copilot agent should enumerate HAWP tools and target GitHub Copilot:\n%s", agent)
	}
	if !strings.Contains(string(agent), "normal confirmation prompts") {
		t.Fatalf("Copilot agent should preserve client approval prompts:\n%s", agent)
	}
	if !strings.Contains(string(agent), "empty results do not prove a file or work record is absent") {
		t.Fatalf("Copilot agent should treat empty search results as inconclusive:\n%s", agent)
	}
	agent, err := os.ReadFile(agentPath)
	if err != nil {
		t.Fatal(err)
	}
	agentText := string(agent)
	for _, deniedTool := range []string{"  - edit\n", "  - execute\n", "  - hawp/hawp_work_new\n", "  - hawp/hawp_work_doc\n", "  - hawp/hawp_work_reshape\n"} {
		if strings.Contains(agentText, deniedTool) {
			t.Fatalf("default Copilot agent grants write-capable tool %q:\n%s", strings.TrimSpace(deniedTool), agentText)
		}
	}
	if !strings.Contains(agentText, "does not grant workspace edit/execute or HAWP work-record write tools") {
		t.Fatal("default Copilot agent does not document its limited permissions")
	}
	frontmatterEnd := strings.Index(agentText, "\n---\n")
	toolsStart := strings.Index(agentText, "tools:\n")
	if toolsStart < 0 || frontmatterEnd <= toolsStart {
		t.Fatalf("Copilot agent has no valid tools frontmatter:\n%s", agentText)
	}
	var actualTools []string
	for _, line := range strings.Split(agentText[toolsStart+len("tools:\n"):frontmatterEnd], "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "- ") {
			t.Fatalf("unexpected Copilot tool entry %q", line)
		}
		actualTools = append(actualTools, strings.TrimPrefix(line, "- "))
	}
	expectedTools := append(append([]string{}, hawpCopilotWorkspaceTools...), hawpCopilotTools...)
	if len(actualTools) != len(expectedTools) {
		t.Fatalf("Copilot tools = %v, want exactly %v", actualTools, expectedTools)
	}
	for i := range expectedTools {
		if actualTools[i] != expectedTools[i] {
			t.Fatalf("Copilot tools = %v, want exactly %v", actualTools, expectedTools)
		}
	}
	if strings.Contains(string(agent), "hawp/*") || !strings.Contains(string(agent), "target: github-copilot") {
		t.Fatalf("Copilot agent should enumerate HAWP tools and target GitHub Copilot:\n%s", agent)
	}
	if !strings.Contains(string(agent), "normal confirmation prompts") {
		t.Fatalf("Copilot agent should preserve client approval prompts:\n%s", agent)
	}
	if !strings.Contains(string(agent), "empty results do not prove a file or work record is absent") {
		t.Fatalf("Copilot agent should treat empty search results as inconclusive:\n%s", agent)
	}
	ignore, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{".mcp.json", ".cursor/mcp.json", ".codex/config.toml", ".vscode/mcp.json"} {
		if strings.Count(string(ignore), entry) != 1 {
			t.Fatalf("gitignore entry %q count = %d, content:\n%s", entry, strings.Count(string(ignore), entry), ignore)
		}
	}
}

func TestConfigureRefusesMarkedCustomCopilotAgentBeforeWrites(t *testing.T) {
	root := configureFixture(t)
	agentPath := filepath.Join(root, ".github", "agents", "hawp.agent.md")
	if err := os.MkdirAll(filepath.Dir(agentPath), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := []byte(hawpAgentMarker + "\ncustomized permissions\n")
	if err := os.WriteFile(agentPath, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"claude", "github"}); err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("expected clear Copilot conflict, got %v", err)
	}
	got, err := os.ReadFile(agentPath)
	if err != nil || string(got) != string(custom) {
		t.Fatalf("custom marked Copilot agent changed: %s, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Claude config was written before Copilot conflict: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".vscode/mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Copilot MCP config was written before agent conflict: %v", err)
	}
}

func TestConfigureRefusesUnmanagedCopilotAgentBeforeWrites(t *testing.T) {
	root := configureFixture(t)
	agentPath := filepath.Join(root, ".github", "agents", "hawp.agent.md")
	if err := os.MkdirAll(filepath.Dir(agentPath), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := []byte("---\nname: My HAWP agent\n---\nKeep this custom agent.\n")
	if err := os.WriteFile(agentPath, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"claude", "github"}); err == nil {
		t.Fatal("overwrote an unmanaged Copilot agent")
	}
	got, err := os.ReadFile(agentPath)
	if err != nil || string(got) != string(custom) {
		t.Fatalf("custom Copilot agent changed: %s, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Claude config was written before Copilot preflight completed: %v", err)
	}
}

func TestConfigureRefusesMarkedCustomCopilotAgentBeforeWrites(t *testing.T) {
	root := configureFixture(t)
	agentPath := filepath.Join(root, ".github", "agents", "hawp.agent.md")
	if err := os.MkdirAll(filepath.Dir(agentPath), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := []byte(hawpAgentMarker + "\ncustomized permissions\n")
	if err := os.WriteFile(agentPath, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"claude", "github"}); err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("expected clear Copilot conflict, got %v", err)
	}
	got, err := os.ReadFile(agentPath)
	if err != nil || string(got) != string(custom) {
		t.Fatalf("custom marked Copilot agent changed: %s, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Claude config was written before Copilot conflict: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".vscode/mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Copilot MCP config was written before agent conflict: %v", err)
	}
}

func TestConfigureRefusesUnmanagedCopilotAgentBeforeWrites(t *testing.T) {
	root := configureFixture(t)
	agentPath := filepath.Join(root, ".github", "agents", "hawp.agent.md")
	if err := os.MkdirAll(filepath.Dir(agentPath), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := []byte("---\nname: My HAWP agent\n---\nKeep this custom agent.\n")
	if err := os.WriteFile(agentPath, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"claude", "github"}); err == nil {
		t.Fatal("overwrote an unmanaged Copilot agent")
	}
	got, err := os.ReadFile(agentPath)
	if err != nil || string(got) != string(custom) {
		t.Fatalf("custom Copilot agent changed: %s, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Claude config was written before Copilot preflight completed: %v", err)
	}
}

func TestConfigurePreservesRemoteCodexBeforeOtherWrites(t *testing.T) {
	root := configureFixture(t)
	path := filepath.Join(root, ".codex/config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	input := "[mcp_servers.hawp]\nurl = \"https://example.invalid/mcp\"\nenabled = false\n"
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"claude", "codex"}); err == nil {
		t.Fatal("replaced custom Codex configuration")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != input {
		t.Fatal("changed custom config", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatal("partial configuration write")
	}
}

func TestConfigurePreflightsGitHubBeforeOtherWrites(t *testing.T) {
	root := configureFixture(t)
	path := filepath.Join(root, ".vscode", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"servers":{"hawp":{"type":"sse"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Configure(root, []string{"claude", "github"}); err == nil {
		t.Fatal("accepted non-stdio GitHub/Copilot configuration")
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("Claude configuration was written before GitHub preflight: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("gitignore was written before GitHub preflight: %v", err)
	}
}

func TestConfigureMissingBinaryAndInvalidSelection(t *testing.T) {
	for _, providers := range [][]string{nil, {"codxe"}, {"claude"}} {
		root := t.TempDir()
		if err := Configure(root, providers); err == nil {
			t.Fatal("accepted missing prerequisites")
		}
		entries, err := os.ReadDir(root)
		if err != nil || len(entries) != 0 {
			t.Fatal("wrote configuration", err)
		}
	}
}

func TestConfigureRejectsSymlinkedPrerequisites(t *testing.T) {
	for _, prerequisite := range []string{"binary", "backlog", "hawp root"} {
		t.Run(prerequisite, func(t *testing.T) {
			root := configureFixture(t)
			path := hawpBinaryPath(root)
			if prerequisite == "backlog" {
				path = filepath.Join(root, ".hawp", "work", "BACKLOG.md")
			}
			external := filepath.Join(t.TempDir(), "external")
			if err := os.WriteFile(external, []byte("external"), 0o755); err != nil {
				t.Fatal(err)
			}
			if prerequisite == "hawp root" {
				externalRoot := t.TempDir()
				for _, rel := range []string{"bin/hawp", "work/BACKLOG.md"} {
					candidate := filepath.Join(externalRoot, rel)
					if err := os.MkdirAll(filepath.Dir(candidate), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(candidate, []byte("external"), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.RemoveAll(filepath.Join(root, ".hawp")); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(externalRoot, filepath.Join(root, ".hawp")); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			} else {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(external, path); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			}

			if err := Configure(root, []string{"claude"}); err == nil {
				t.Fatal("accepted symlinked prerequisite")
			}
			if _, err := os.Lstat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
				t.Fatalf("configuration was written despite rejected prerequisite: %v", err)
			}
		})
	}
}

func TestConfigureMigratesCustomCodexPolicy(t *testing.T) {
	root := configureFixture(t)
	path := filepath.Join(root, ".codex/config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# keep\n[mcp_servers.hawp]\ncommand='old'\nenabled=false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Configure(root, []string{"codex"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "enabled=false\n") || !strings.HasPrefix(string(data), "# keep\n") {
		t.Fatalf("lost policy: %s %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("changed permissions", err)
	}
}

func TestEnsureGitignoreEntryRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	external := filepath.Join(t.TempDir(), "external-gitignore")
	if err := os.WriteFile(external, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(root, ".gitignore")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if err := ensureGitignoreEntry(root, ".mcp.json"); err == nil {
		t.Fatal("expected symlinked .gitignore to be rejected")
	}
	content, err := os.ReadFile(external)
	if err != nil || string(content) != "keep\n" {
		t.Fatalf("external gitignore was modified: %v %q", err, content)
	}
}

func TestManagedWritesReplaceHardLinks(t *testing.T) {
	for _, tt := range []struct {
		name    string
		write   func(root, path string) error
		path    string
		initial []byte
		want    string
	}{
		{
			name: "mcp json",
			write: func(root, path string) error {
				return writeMCPJSON(path, claudeServerEntry(root))
			},
			path:    ".mcp.json",
			initial: []byte("{}\n"),
			want:    `"hawp"`,
		},
		{
			name:    "codex toml",
			write:   func(root, path string) error { return writeCodexTOML(path, root) },
			path:    filepath.Join(".codex", "config.toml"),
			initial: []byte("[model]\nname = \"keep\"\n"),
			want:    "[mcp_servers.hawp]",
		},
		{
			name:    "gitignore",
			write:   func(root, path string) error { return ensureGitignoreEntry(root, ".mcp.json") },
			path:    ".gitignore",
			initial: []byte("keep\n"),
			want:    ".mcp.json",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, tt.path)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			shared := filepath.Join(t.TempDir(), "shared")
			original := tt.initial
			if err := os.WriteFile(shared, original, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(shared, path); err != nil {
				t.Skipf("hard links unavailable: %v", err)
			}

			if err := tt.write(root, path); err != nil {
				t.Fatal(err)
			}
			gotExternal, err := os.ReadFile(shared)
			if err != nil {
				t.Fatal(err)
			}
			if string(gotExternal) != string(original) {
				t.Fatalf("hard-linked source was modified: %q", gotExternal)
			}
			gotManaged, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(gotManaged), tt.want) {
				t.Fatalf("managed destination was not replaced: %q", gotManaged)
			}
		})
	}
}
