package bash

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"nova/internal/tools"
)

// dangerousPatterns are shell patterns that are blocked by default.
var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile(`rm\s+-[^\s]*r[^\s]*f[^\s]*\s+/\s*$`), // rm -rf /
	regexp.MustCompile(`rm\s+-[^\s]*f[^\s]*r[^\s]*\s+/\s*$`), // rm -fr /
	regexp.MustCompile(`mkfs\.`),                               // mkfs.ext4 etc
	regexp.MustCompile(`dd\s+if=`),                             // dd if=
	regexp.MustCompile(`:\(\)\s*\{\s*:\|:\s*&\s*\}\s*;`),      // fork bomb
	regexp.MustCompile(`>\s*/dev/sd`),                          // overwrite disk
	regexp.MustCompile(`shutdown`),
	regexp.MustCompile(`reboot`),
	regexp.MustCompile(`init\s+0`),
	regexp.MustCompile(`chmod\s+-R\s+777\s+/\s*$`),
}

// Tool implements a bash command executor.
type Tool struct {
	workDir string
	timeout time.Duration
}

// New creates a new bash tool with the given working directory and timeout.
func New(workDir string, timeout time.Duration) *Tool {
	return &Tool{
		workDir: workDir,
		timeout: timeout,
	}
}

func (t *Tool) Name() string {
	return "bash"
}

func (t *Tool) Description() string {
	return "Execute a bash command on the local system. Returns stdout, stderr, and the exit code. Use this for any shell operation not covered by a dedicated tool."
}

func (t *Tool) Parameters() []tools.ParameterDef {
	return []tools.ParameterDef{
		{
			Name:        "command",
			Type:        "string",
			Description: "The bash command to execute",
			Required:    true,
		},
	}
}

func (t *Tool) Execute(args map[string]any) (string, error) {
	commandRaw, ok := args["command"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: command")
	}

	command, ok := commandRaw.(string)
	if !ok {
		return "", fmt.Errorf("parameter 'command' must be a string")
	}

	command = strings.TrimSpace(command)
	if command == "" {
		return "", fmt.Errorf("command cannot be empty")
	}

	// Safety check
	if isDangerous(command) {
		return "", fmt.Errorf("command blocked for safety: %q — this pattern is on the dangerous command blocklist", command)
	}

	ctx, cancel := context.WithTimeout(context.Background(), t.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", "-c", command)
	if t.workDir != "" {
		cmd.Dir = t.workDir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else if ctx.Err() == context.DeadlineExceeded {
			return fmt.Sprintf("error: command timed out after %s", t.timeout), nil
		} else {
			return "", fmt.Errorf("failed to execute command: %w", err)
		}
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("exit_code: %d\n", exitCode))

	if stdout.Len() > 0 {
		result.WriteString("stdout:\n")
		result.WriteString(stdout.String())
	}

	if stderr.Len() > 0 {
		if stdout.Len() > 0 {
			result.WriteString("\n")
		}
		result.WriteString("stderr:\n")
		result.WriteString(stderr.String())
	}

	if stdout.Len() == 0 && stderr.Len() == 0 {
		result.WriteString("(no output)")
	}

	return result.String(), nil
}

// isDangerous checks if a command matches any dangerous pattern.
func isDangerous(command string) bool {
	for _, pattern := range dangerousPatterns {
		if pattern.MatchString(command) {
			return true
		}
	}
	return false
}
