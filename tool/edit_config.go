package tool

import (
	"context"
	"fmt"
	"local-mcp-assistant/config"
	"local-mcp-assistant/schema"
	"log/slog"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/viper"
)

func EditYaml(ctx context.Context, req *mcp.CallToolRequest, input schema.EditYamlInput) (
	*mcp.CallToolResult, schema.EditYamlOutput, error,
) {
	cfg := config.Get()
	if cfg == nil {
		return nil, schema.EditYamlOutput{}, fmt.Errorf("config not loaded")
	}

	absPath, err := filepath.Abs(input.Path)
	if err != nil {
		return nil, schema.EditYamlOutput{}, fmt.Errorf("invalid path: %w", err)
	}

	allowed := false
	for _, p := range cfg.EditableYaml {
		ap, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if ap == absPath {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, schema.EditYamlOutput{}, fmt.Errorf("path not allowed: %s (must be registered in editable_yaml)", absPath)
	}

	v := viper.New()
	v.SetConfigFile(absPath)
	if err := v.ReadInConfig(); err != nil {
		return nil, schema.EditYamlOutput{}, fmt.Errorf("failed to read yaml: %w", err)
	}

	v.Set(input.Key, input.Value)

	if err := v.WriteConfig(); err != nil {
		return nil, schema.EditYamlOutput{}, fmt.Errorf("failed to write yaml: %w", err)
	}

	slog.Info("yaml updated", "path", absPath, "key", input.Key, "value", input.Value)

	return nil, schema.EditYamlOutput{
		Message: fmt.Sprintf("updated %s in %s", input.Key, absPath),
	}, nil
}
