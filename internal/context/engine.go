package context

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type GitContext struct {
	Cwd            string `json:"cwd"`
	IsRepository   bool   `json:"is_repository"`
	RepositoryRoot string `json:"repository_root"`
	Branch         string `json:"branch"`
	Remotes        string `json:"remotes"`
	Modified       []string `json:"modified"`
	Staged         []string `json:"staged"`
	Untracked      []string `json:"untracked"`
}

type SystemContext struct {
	OS           string `json:"os"`
	Shell        string `json:"shell"`
	GitInstalled bool   `json:"git_installed"`
	GHInstalled  bool   `json:"gh_installed"`
}

type EngineContext struct {
	System SystemContext `json:"system"`
	Git    GitContext    `json:"git"`
}

// Engine is responsible for gathering system and environment context.
type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) BuildContext() EngineContext {
	ctx := EngineContext{
		System: e.buildSystemContext(),
		Git:    e.buildGitContext(),
	}
	return ctx
}

func (e *Engine) buildSystemContext() SystemContext {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "unknown"
	}
	
	return SystemContext{
		OS:           runtime.GOOS,
		Shell:        shell,
		GitInstalled: commandExists("git"),
		GHInstalled:  commandExists("gh"),
	}
}

func (e *Engine) buildGitContext() GitContext {
	cwd, _ := os.Getwd()
	gitCtx := GitContext{Cwd: cwd}

	if !commandExists("git") {
		return gitCtx
	}

	// Check if in git repo
	out, err := execCommand("git", "rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(out) != "true" {
		gitCtx.IsRepository = false
		return gitCtx
	}
	gitCtx.IsRepository = true

	// Get repository root
	out, _ = execCommand("git", "rev-parse", "--show-toplevel")
	gitCtx.RepositoryRoot = strings.TrimSpace(out)
	if gitCtx.RepositoryRoot == "" {
		gitCtx.RepositoryRoot = filepath.Base(cwd)
	} else {
		gitCtx.RepositoryRoot = filepath.Base(gitCtx.RepositoryRoot)
	}

	// Get current branch
	out, _ = execCommand("git", "rev-parse", "--abbrev-ref", "HEAD")
	gitCtx.Branch = strings.TrimSpace(out)

	// Get remotes
	out, _ = execCommand("git", "remote")
	remotes := strings.Split(strings.TrimSpace(out), "\n")
	if len(remotes) > 0 && remotes[0] != "" {
		gitCtx.Remotes = strings.Join(remotes, ", ")
	}

	// Get status files
	out, _ = execCommand("git", "status", "--porcelain")
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		if len(line) < 3 {
			continue
		}
		x := line[0] // Staging area
		y := line[1] // Working tree
		file := strings.TrimSpace(line[2:])

		if x == '?' && y == '?' {
			gitCtx.Untracked = append(gitCtx.Untracked, file)
		} else {
			if x != ' ' && x != '?' {
				gitCtx.Staged = append(gitCtx.Staged, file)
			}
			if y != ' ' && y != '?' {
				gitCtx.Modified = append(gitCtx.Modified, file)
			}
		}
	}

	return gitCtx
}

func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func execCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	return out.String(), err
}
