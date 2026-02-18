package tool

import (
	"context"
	"fmt"
	"local-mcp-assistant/schema"
	"local-mcp-assistant/utils"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func WriteFile(ctx context.Context, req *mcp.CallToolRequest, input schema.WriteFileInput) (
	*mcp.CallToolResult, schema.WriteFileOutput, error,
) {
	path := utils.ToWSLPath(input.Path)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, schema.WriteFileOutput{}, fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, []byte(input.Content), 0644); err != nil {
		return nil, schema.WriteFileOutput{}, fmt.Errorf("failed to write file: %w", err)
	}

	slog.Info("file written", "path", path, "size", len(input.Content))

	return nil, schema.WriteFileOutput{
		Message: fmt.Sprintf("written %d bytes to %s", len(input.Content), path),
	}, nil
}
