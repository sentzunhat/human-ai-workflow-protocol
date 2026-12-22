package mcp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/pelletier/go-toml/v2"
	"github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/filesystem"
	"github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/tomlconfig"
)

func mergeCodexTOML(data []byte, root string) ([]byte, error) {
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid Codex TOML; preserved configuration")
	}
	var defaults map[string]any
	if err := toml.Unmarshal([]byte(codexTOMLBlock(root)), &defaults); err != nil {
		return nil, fmt.Errorf("cannot encode repository path for Codex")
	}
	want := defaults["mcp_servers"].(map[string]any)["hawp"].(map[string]any)
	var server map[string]any
	if raw, exists := doc["mcp_servers"]; exists {
		servers, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("mcp_servers must be a table")
		}
		if raw, exists := servers["hawp"]; exists {
			server, ok = raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("HAWP server must be a table")
			}
		}
	}
	if server == nil {
		out := append(append([]byte(nil), data...), []byte(codexTOMLBlock(root))...)
		var check map[string]any
		if err := toml.Unmarshal(out, &check); err != nil {
			return nil, fmt.Errorf("Codex table layout requires manual merge")
		}
		return out, nil
	}
	if _, exists := server["url"]; exists {
		return nil, fmt.Errorf("remote HAWP server requires manual merge")
	}
	if kind, exists := server["type"]; exists && kind != "stdio" {
		return nil, fmt.Errorf("non-stdio HAWP server requires manual merge")
	}
	if command, exists := server["command"]; exists {
		if _, ok := command.(string); !ok {
			return nil, fmt.Errorf("HAWP command must be a string")
		}
	}
	raw := server["args"]
	if a, ok := raw.([]any); ok && len(a) >= 2 && a[0] == "-c" {
		if len(a) == 2 && a[1] == `root=$(git rev-parse --show-toplevel) || exit 1; cd "$root" || exit 1; exec ./.hawp/bin/hawp mcp --repo-root "$root"` {
			raw = nil
		} else if len(a) >= 3 && (a[1] == codexScript || a[1] == previousCodexScript) && a[2] == "hawp" {
			raw = append([]any{"mcp"}, a[3:]...)
		}
	}
	options, err := codexExtraOptions(raw)
	if err != nil {
		return nil, err
	}
	fields := map[string]any{
		"command":       want["command"],
		"args":          append(want["args"].([]any), options...),
		"enabled_tools": want["enabled_tools"],
	}
	var remove []string
	if runtime.GOOS == "windows" {
		fields["cwd"] = root
	} else {
		remove = []string{"cwd"}
	}
	for key, value := range want {
		if _, exists := server[key]; !exists {
			if _, overridden := fields[key]; !overridden {
				fields[key] = value
			}
		}
	}
	return tomlconfig.Rewrite(data, []string{"mcp_servers", "hawp"}, fields, remove...)
}

func writeCodexTOML(path, root string) error {
	perm, err := managedFilePerm(path, 0o644)
	if err != nil {
		return fmt.Errorf("Codex configuration: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	out, err := mergeCodexTOML(data, root)
	if err != nil {
		return err
	}
	if bytes.Equal(data, out) {
		return nil
	}
	destDir := filepath.Dir(path)
	if err := filesystem.RejectSymlinkAncestors(root, destDir); err != nil {
		return fmt.Errorf("refusing symlinked Codex config directory: %w", err)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	return filesystem.AtomicWriteFile(root, path, out, perm)
}
