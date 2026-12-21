package mcp

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestCodexMigrationPreservesCustomSettingsAndComments(t *testing.T) {
	root := t.TempDir()
	input := "# keep header\r\nmodel = 'custom'\r\n[ mcp_servers . \"hawp\" ] # keep table note\r\n" +
		"command = 'old' # keep command note\r\nargs = [\r\n 'mcp', '--no-update-check',\r\n]\r\n" +
		"enabled = false # never enable silently\r\nstartup_timeout_sec = 123\r\n" +
		"enabled_tools = ['hawp_work_validate']\r\ncustom = '''line one\r\n[mcp_servers.fake]\r\nline three'''\r\n" +
		"[mcp_servers.hawp.env]\r\nLOCAL_ONLY = 'keep'\r\n[mcp_servers.other]\r\ncommand = 'untouched'\r\n"
	out, err := mergeCodexTOML([]byte(input), root)
	if err != nil {
		t.Fatal(err)
	}
	for _, exact := range []string{"# keep header\r\nmodel = 'custom'", "[ mcp_servers . \"hawp\" ] # keep table note\r\n", "# keep command note\r\n", "enabled = false # never enable silently\r\n", "startup_timeout_sec = 123\r\n", "custom = '''line one\r\n[mcp_servers.fake]\r\nline three'''\r\n", "[mcp_servers.hawp.env]\r\nLOCAL_ONLY = 'keep'\r\n[mcp_servers.other]\r\ncommand = 'untouched'\r\n"} {
		if !strings.Contains(string(out), exact) {
			t.Fatalf("lost bytes %q in %s", exact, out)
		}
	}
	var doc map[string]any
	if err := toml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	server := doc["mcp_servers"].(map[string]any)["hawp"].(map[string]any)
	if server["enabled"] != false || !validLaunch(server, root) {
		t.Fatalf("bad migration: %s", out)
	}
	if !reflect.DeepEqual(server["enabled_tools"], []any{"hawp_search", "hawp_usage", "hawp_work_intake", "hawp_work_new", "hawp_work_validate", "hawp_work_doc", "hawp_work_reshape"}) {
		t.Fatalf("Codex tool allowlist was not upgraded: %s", out)
	}
	if args := server["args"].([]any); len(args) != 4 || args[3] != "--no-update-check" {
		t.Fatalf("lost args: %s", out)
	}
	again, err := mergeCodexTOML(out, root)
	if err != nil || !bytes.Equal(out, again) {
		t.Fatalf("not idempotent: %v", err)
	}
}

func TestCodexMigrationRefusesWithoutWrites(t *testing.T) {
	for _, input := range []string{
		"[broken", "[mcp_servers.hawp]\nx=1\nx=2\n",
		"[mcp_servers.hawp]\nurl='https://example.invalid'\n",
		"mcp_servers.hawp.command='old'\n",
		"mcp_servers = { hawp = { command = 'old' } }\n",
		"[mcp_servers.hawp]\ncommand=5\n",
		"[mcp_servers.hawp]\nargs=['other']\n",
		"[mcp_servers.hawp]\nargs=['mcp', 'configure']\n",
		"[mcp_servers.hawp]\nargs=['mcp', '--repo-root']\n",
		"[mcp_servers.hawp]\nargs=['mcp', # preserve this\n]\n",
	} {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := writeCodexTOML(path, t.TempDir()); err == nil {
			t.Fatalf("accepted %q", input)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != input {
			t.Fatalf("changed rejected file: %v", err)
		}
	}
}

func TestCodexMigrationExistingRootAndEmptyTable(t *testing.T) {
	for _, input := range []string{"[mcp_servers.hawp]", "[mcp_servers.hawp]\nargs=['mcp','--repo-root=old']\n", "[mcp_servers.hawp]\nargs=['mcp','--repo-root','old']\n"} {
		out, err := mergeCodexTOML([]byte(input), "new root")
		if err != nil {
			t.Fatal(err)
		}
		again, err := mergeCodexTOML(out, "new root")
		if err != nil || !bytes.Equal(out, again) {
			t.Fatalf("not idempotent: %s, %v", out, err)
		}
	}
}

func validLaunch(server map[string]any, root string) bool {
	if runtime.GOOS == "windows" {
		return server["command"] == hawpBinaryPath(root) && server["cwd"] == root
	}
	args, ok := server["args"].([]any)
	return server["command"] == "sh" && server["cwd"] == nil && ok && len(args) >= 3 && args[0] == "-c" && args[1] == codexScript && args[2] == "hawp"
}

func TestCodexMigrationAfterMove(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("native Windows launcher")
	}
	input := "[mcp_servers.hawp]\ncwd='/old' # keep me\ncommand='/old/.hawp/bin/hawp'\nargs=['mcp','--no-update-check','--repo-root=/old']\n"
	out, err := mergeCodexTOML([]byte(input), "/new")
	if err != nil || strings.Contains(string(out), "/old") || strings.Contains(string(out), "/new") || !strings.Contains(string(out), "# keep me") || !strings.Contains(string(out), "--no-update-check") {
		t.Fatal(string(out), err)
	}
	again, err := mergeCodexTOML(out, "/moved")
	if err != nil || !bytes.Equal(again, out) {
		t.Fatal(string(again), err)
	}
}

func TestCodexMigratesSingleDashRoot(t *testing.T) {
	for _, args := range []string{"'-repo-root=stale'", "'-repo-root','stale'"} {
		input := "[mcp_servers.hawp]\nargs=['mcp'," + args + ",'--no-update-check']\n"
		out, err := mergeCodexTOML([]byte(input), "current")
		if err != nil || bytes.Contains(out, []byte("stale")) || !bytes.Contains(out, []byte("--no-update-check")) {
			t.Fatalf("migration: %s, %v", out, err)
		}
	}
}
