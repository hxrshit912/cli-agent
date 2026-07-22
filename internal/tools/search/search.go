package search

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"nova/internal/tools"
)

// Tool searches for a text pattern across files in a directory tree.
type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Name() string { return "search_files" }

func (t *Tool) Description() string {
	return "Search for a text pattern across files in a directory. Returns matching lines with file paths and line numbers. Similar to grep -rn."
}

func (t *Tool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "pattern", Type: "string", Description: "The text pattern to search for (case-insensitive substring match)", Required: true},
		{Name: "path", Type: "string", Description: "Directory to search in. Defaults to current directory.", Required: false},
		{Name: "include", Type: "string", Description: "File extension filter (e.g., '.go', '.py'). Empty means all files.", Required: false},
	}
}

func (t *Tool) Execute(args map[string]any) (string, error) {
	patternRaw, ok := args["pattern"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: pattern")
	}
	pattern, ok := patternRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'pattern' must be a string")
	}

	searchPath := "."
	if p, ok := args["path"]; ok {
		if s, ok := p.(string); ok && s != "" {
			searchPath = s
		}
	}

	includeExt := ""
	if inc, ok := args["include"]; ok {
		if s, ok := inc.(string); ok {
			includeExt = s
		}
	}

	patternLower := strings.ToLower(pattern)
	var results []string
	maxResults := 50

	err := filepath.WalkDir(searchPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if d.IsDir() {
			// Skip hidden directories and common noise
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		if len(results) >= maxResults {
			return filepath.SkipAll
		}

		// Extension filter
		if includeExt != "" && !strings.HasSuffix(d.Name(), includeExt) {
			return nil
		}

		// Skip binary/large files
		info, err := d.Info()
		if err != nil || info.Size() > 1_000_000 {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if strings.Contains(strings.ToLower(line), patternLower) {
				results = append(results, fmt.Sprintf("%s:%d: %s", path, i+1, strings.TrimSpace(line)))
				if len(results) >= maxResults {
					break
				}
			}
		}
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("search failed: %w", err)
	}

	if len(results) == 0 {
		return fmt.Sprintf("No matches found for %q in %s", pattern, searchPath), nil
	}

	header := fmt.Sprintf("Found %d match(es) for %q:\n\n", len(results), pattern)
	return header + strings.Join(results, "\n"), nil
}
