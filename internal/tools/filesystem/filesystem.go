package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"nova/internal/tools"
)

// --- ReadFile Tool ---

// ReadFileTool reads the contents of a file.
type ReadFileTool struct{}

func NewReadFile() *ReadFileTool { return &ReadFileTool{} }

func (t *ReadFileTool) Name() string { return "read_file" }

func (t *ReadFileTool) Description() string {
	return "Read the contents of a file at the given path. Returns the full file content as a string."
}

func (t *ReadFileTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "path", Type: "string", Description: "Absolute or relative path to the file to read", Required: true},
	}
}

func (t *ReadFileTool) Execute(args map[string]any) (string, error) {
	pathRaw, ok := args["path"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: path")
	}
	path, ok := pathRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'path' must be a string")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %q: %w", path, err)
	}

	content := string(data)
	if len(content) > 100000 {
		content = content[:100000] + "\n... (truncated, file exceeds 100KB)"
	}

	return content, nil
}

// --- WriteFile Tool ---

// WriteFileTool writes content to a file, creating directories as needed.
type WriteFileTool struct{}

func NewWriteFile() *WriteFileTool { return &WriteFileTool{} }

func (t *WriteFileTool) Name() string { return "write_file" }

func (t *WriteFileTool) Description() string {
	return "Write content to a file. Creates the file and any parent directories if they don't exist. Overwrites existing content."
}

func (t *WriteFileTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "path", Type: "string", Description: "Absolute or relative path to the file to write", Required: true},
		{Name: "content", Type: "string", Description: "The content to write to the file", Required: true},
	}
}

func (t *WriteFileTool) Execute(args map[string]any) (string, error) {
	pathRaw, ok := args["path"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: path")
	}
	path, ok := pathRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'path' must be a string")
	}

	contentRaw, ok := args["content"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: content")
	}
	content, ok := contentRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'content' must be a string")
	}

	// Create parent directories
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directories for %q: %w", path, err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write file %q: %w", path, err)
	}

	return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), nil
}

// --- ListDirectory Tool ---

// ListDirectoryTool lists the contents of a directory.
type ListDirectoryTool struct{}

func NewListDirectory() *ListDirectoryTool { return &ListDirectoryTool{} }

func (t *ListDirectoryTool) Name() string { return "list_directory" }

func (t *ListDirectoryTool) Description() string {
	return "List the contents of a directory. Returns file names, types (file/dir), and sizes."
}

func (t *ListDirectoryTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "path", Type: "string", Description: "Path to the directory to list. Defaults to current directory if empty.", Required: false},
	}
}

func (t *ListDirectoryTool) Execute(args map[string]any) (string, error) {
	path := "."
	if pathRaw, ok := args["path"]; ok {
		if p, ok := pathRaw.(string); ok && p != "" {
			path = p
		}
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return "", fmt.Errorf("failed to read directory %q: %w", path, err)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Contents of %s:\n\n", path))

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			sb.WriteString(fmt.Sprintf("  %s (error reading info)\n", entry.Name()))
			continue
		}

		if entry.IsDir() {
			sb.WriteString(fmt.Sprintf("  [dir]  %s/\n", entry.Name()))
		} else {
			sb.WriteString(fmt.Sprintf("  [file] %s (%d bytes)\n", entry.Name(), info.Size()))
		}
	}

	if len(entries) == 0 {
		sb.WriteString("  (empty directory)")
	}

	return sb.String(), nil
}
