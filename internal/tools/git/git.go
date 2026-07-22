package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"nova/internal/tools"
)

// run executes a git command and returns combined output.
func run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		output := strings.TrimSpace(stdout.String() + "\n" + stderr.String())
		return "", fmt.Errorf("git %s failed: %s", strings.Join(args, " "), output)
	}

	return strings.TrimSpace(stdout.String()), nil
}

// --- GitStatus Tool ---

type StatusTool struct{}

func NewStatus() *StatusTool { return &StatusTool{} }

func (t *StatusTool) Name() string        { return "git_status" }
func (t *StatusTool) Description() string  { return "Show the current git repository status (modified, staged, untracked files)." }
func (t *StatusTool) Parameters() []tools.ParameterDef { return nil }

func (t *StatusTool) Execute(args map[string]any) (string, error) {
	return run("status")
}

// --- GitDiff Tool ---

type DiffTool struct{}

func NewDiff() *DiffTool { return &DiffTool{} }

func (t *DiffTool) Name() string        { return "git_diff" }
func (t *DiffTool) Description() string  { return "Show the git diff of uncommitted changes. Use staged=true to show staged changes only." }
func (t *DiffTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "staged", Type: "boolean", Description: "If true, show only staged changes (--staged)", Required: false},
	}
}

func (t *DiffTool) Execute(args map[string]any) (string, error) {
	cmdArgs := []string{"diff"}

	if staged, ok := args["staged"]; ok {
		if b, ok := staged.(bool); ok && b {
			cmdArgs = append(cmdArgs, "--staged")
		}
	}

	output, err := run(cmdArgs...)
	if err != nil {
		return "", err
	}
	if output == "" {
		return "(no changes)", nil
	}
	return output, nil
}

// --- GitAdd Tool ---

type AddTool struct{}

func NewAdd() *AddTool { return &AddTool{} }

func (t *AddTool) Name() string        { return "git_add" }
func (t *AddTool) Description() string  { return "Stage files for the next commit. Use path='.' to stage all changes." }
func (t *AddTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "path", Type: "string", Description: "File or directory path to stage. Use '.' for all files.", Required: true},
	}
}

func (t *AddTool) Execute(args map[string]any) (string, error) {
	pathRaw, ok := args["path"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: path")
	}
	path, ok := pathRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'path' must be a string")
	}

	_, err := run("add", path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Staged: %s", path), nil
}

// --- GitCommit Tool ---

type CommitTool struct{}

func NewCommit() *CommitTool { return &CommitTool{} }

func (t *CommitTool) Name() string        { return "git_commit" }
func (t *CommitTool) Description() string  { return "Create a git commit with the given message. Files must be staged first using git_add." }
func (t *CommitTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "message", Type: "string", Description: "The commit message", Required: true},
	}
}

func (t *CommitTool) Execute(args map[string]any) (string, error) {
	msgRaw, ok := args["message"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: message")
	}
	msg, ok := msgRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'message' must be a string")
	}

	return run("commit", "-m", msg)
}

// --- GitLog Tool ---

type LogTool struct{}

func NewLog() *LogTool { return &LogTool{} }

func (t *LogTool) Name() string        { return "git_log" }
func (t *LogTool) Description() string  { return "Show recent git commit history." }
func (t *LogTool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{Name: "count", Type: "string", Description: "Number of commits to show (default: 10)", Required: false},
	}
}

func (t *LogTool) Execute(args map[string]any) (string, error) {
	count := "10"
	if countRaw, ok := args["count"]; ok {
		if c, ok := countRaw.(string); ok && c != "" {
			count = c
		}
	}

	return run("log", "--oneline", "-n", count)
}
