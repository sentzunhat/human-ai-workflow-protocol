package mcp

import (
	"fmt"
	"strings"
)

func codexExtraOptions(raw any) ([]any, error) {
	if raw == nil {
		return nil, nil
	}
	args, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("HAWP args must be a string array")
	}

	for _, arg := range args {
		if _, ok := arg.(string); !ok {
			return nil, fmt.Errorf("HAWP args must be strings")
		}
	}
	if len(args) == 0 {
		return nil, nil
	}
	if args[0] != "mcp" {
		return nil, fmt.Errorf("custom HAWP invocation requires manual merge")
	}
	var options []any
	found := false
	for i := 1; i < len(args); i++ {
		arg := args[i].(string)
		if !strings.HasPrefix(arg, "-") {
			return nil, fmt.Errorf("custom HAWP subcommand requires manual merge")
		}
		if arg == "--" {
			return nil, fmt.Errorf("HAWP argument separator requires manual merge")
		}
		// Go flags accept both spellings. A retained root would override
		// the launcher because user options follow the generated root.
		name, _, inline := strings.Cut(arg, "=")
		if name == "--repo-root" || name == "-repo-root" {
			if found {
				return nil, fmt.Errorf("duplicate HAWP repo-root arguments")
			}
			found = true
			if !inline {
				if i+1 == len(args) || strings.HasPrefix(args[i+1].(string), "--") {
					return nil, fmt.Errorf("missing HAWP repo-root value")
				}
				i++
			}
			continue
		}
		options = append(options, arg)
	}
	return options, nil
}
