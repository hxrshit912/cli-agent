package github

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"nova/internal/tools"
)

// Tool wraps the GitHub CLI (gh) for repository, PR, and issue operations.
type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Name() string { return "github" }

func (t *Tool) Description() string {
	return `Execute GitHub CLI (gh) commands. Examples:
- gh repo create my-project --private
- gh pr create --title "Fix bug" --body "Description"
- gh pr list
- gh issue create --title "Bug" --body "Details"
- gh issue list
- gh repo view owner/repo
- gh release list
Provide the full gh subcommand and arguments as a single string.`
}

func (t *Tool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{
			Name:        "command",
			Type:        "string",
			Description: "The gh subcommand and arguments (e.g., 'repo create my-project --private'). Do NOT include 'gh' prefix.",
			Required:    true,
		},
	}
}

func (t *Tool) Execute(args map[string]any) (string, error) {
	cmdRaw, ok := args["command"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: command")
	}
	cmdStr, ok := cmdRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'command' must be a string")
	}

	cmdStr = strings.TrimSpace(cmdStr)
	// Strip leading "gh " if the model accidentally includes it
	cmdStr = strings.TrimPrefix(cmdStr, "gh ")

	if cmdStr == "" {
		return "", fmt.Errorf("command cannot be empty")
	}

	parts := strings.Fields(cmdStr)
	cmd := exec.Command("gh", parts...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		output := strings.TrimSpace(stderr.String())
		if output == "" {
			output = err.Error()
		}
		return "", fmt.Errorf("gh %s failed: %s", cmdStr, output)
	}

	result := strings.TrimSpace(stdout.String())
	if result == "" {
		return "(command completed successfully with no output)", nil
	}
	return result, nil
}
