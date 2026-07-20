package git

import (
	"bytes"
	"fmt"
	"os/exec"
)

// GitError represents a structured error from a Git command execution
type GitError struct {
	Command string
	Stdout  string
	Stderr  string
	Err     error
}

func (e *GitError) Error() string {
	return fmt.Sprintf("git command '%s' failed: %v\nStdout: %s\nStderr: %s", e.Command, e.Err, e.Stdout, e.Stderr)
}

// Service provides an interface to interact with the local Git CLI.
type Service struct {
	Dir string
}

func NewService() *Service {
	return &Service{}
}

// run executes git commands, captures stdout/stderr, and returns structured errors.
func (s *Service) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if s.Dir != "" {
		cmd.Dir = s.Dir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return stdout.String(), &GitError{
			Command: fmt.Sprintf("git %v", args),
			Stdout:  stdout.String(),
			Stderr:  stderr.String(),
			Err:     err,
		}
	}
	return stdout.String(), nil
}

// Init initializes a new git repository
func (s *Service) Init() (string, error) {
	return s.run("init")
}

// Clone clones a repository from a URL
func (s *Service) Clone(url string, args ...string) (string, error) {
	fullArgs := append([]string{"clone", url}, args...)
	return s.run(fullArgs...)
}

// Status returns the current git status
func (s *Service) Status() (string, error) {
	return s.run("status")
}

// Commit commits staged changes with a message
func (s *Service) Commit(message string) (string, error) {
	return s.run("commit", "-m", message)
}

// Push pushes commits to a remote
func (s *Service) Push(args ...string) (string, error) {
	fullArgs := append([]string{"push"}, args...)
	return s.run(fullArgs...)
}

// Pull pulls latest changes from a remote
func (s *Service) Pull(args ...string) (string, error) {
	fullArgs := append([]string{"pull"}, args...)
	return s.run(fullArgs...)
}

// Fetch fetches updates from all remotes
func (s *Service) Fetch(args ...string) (string, error) {
	fullArgs := append([]string{"fetch"}, args...)
	return s.run(fullArgs...)
}

// Branches lists all branches
func (s *Service) Branches() (string, error) {
	return s.run("branch", "-a")
}

// Checkout checks out a specific branch or commit
func (s *Service) Checkout(branch string, args ...string) (string, error) {
	fullArgs := append([]string{"checkout", branch}, args...)
	return s.run(fullArgs...)
}

// CreateBranch creates a new branch
func (s *Service) CreateBranch(branch string) (string, error) {
	return s.run("branch", branch)
}

// DeleteBranch deletes a branch
func (s *Service) DeleteBranch(branch string) (string, error) {
	return s.run("branch", "-d", branch)
}

// Log returns the git log
func (s *Service) Log(args ...string) (string, error) {
	fullArgs := append([]string{"log"}, args...)
	return s.run(fullArgs...)
}

// Diff returns the git diff
func (s *Service) Diff(args ...string) (string, error) {
	fullArgs := append([]string{"diff"}, args...)
	return s.run(fullArgs...)
}

// Restore restores working tree files
func (s *Service) Restore(args ...string) (string, error) {
	fullArgs := append([]string{"restore"}, args...)
	return s.run(fullArgs...)
}

// Reset resets current HEAD to the specified state
func (s *Service) Reset(args ...string) (string, error) {
	fullArgs := append([]string{"reset"}, args...)
	return s.run(fullArgs...)
}

// Stash stashes the changes in a dirty working directory away
func (s *Service) Stash(args ...string) (string, error) {
	fullArgs := append([]string{"stash"}, args...)
	return s.run(fullArgs...)
}

// Remote manages set of tracked repositories
func (s *Service) Remote(subCmd, name string, args ...string) (string, error) {
	fullArgs := []string{"remote", subCmd}
	if name != "" {
		fullArgs = append(fullArgs, name)
	}
	fullArgs = append(fullArgs, args...)
	return s.run(fullArgs...)
}

// Add adds file contents to the index
func (s *Service) Add(path string) (string, error) {
	return s.run("add", path)
}

// Clean removes untracked files
func (s *Service) Clean() (string, error) {
	return s.run("clean", "-fd")
}

// Amend amends the previous commit
func (s *Service) Amend() (string, error) {
	return s.run("commit", "--amend", "--no-edit")
}

// Show shows various types of objects
func (s *Service) Show(args ...string) (string, error) {
	fullArgs := append([]string{"show"}, args...)
	return s.run(fullArgs...)
}

// RenameBranch renames a branch
func (s *Service) RenameBranch(oldName, newName string) (string, error) {
	return s.run("branch", "-m", oldName, newName)
}

// Merge joins two or more development histories together
func (s *Service) Merge(branch string) (string, error) {
	return s.run("merge", branch)
}

// Rebase reapplies commits on top of another base tip
func (s *Service) Rebase(branch string) (string, error) {
	return s.run("rebase", branch)
}

// Tag creates, lists, deletes or verifies a tag object signed with GPG
func (s *Service) Tag(subCmd, name string) (string, error) {
	if subCmd == "list" {
		return s.run("tag")
	}
	if subCmd == "delete" {
		return s.run("tag", "-d", name)
	}
	return s.run("tag", name)
}

// PushTag pushes a specific tag to remote
func (s *Service) PushTag(name string) (string, error) {
	return s.run("push", "origin", name)
}

// CherryPick applies the changes introduced by some existing commits
func (s *Service) CherryPick(commit string) (string, error) {
	return s.run("cherry-pick", commit)
}

// Revert reverts some existing commits
func (s *Service) Revert(commit string) (string, error) {
	return s.run("revert", commit)
}
