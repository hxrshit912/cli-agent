package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// GHError represents a structured error from a GitHub CLI execution
type GHError struct {
	Command string
	Stdout  string
	Stderr  string
	Err     error
}

func (e *GHError) Error() string {
	return fmt.Sprintf("gh command '%s' failed: %v\nStdout: %s\nStderr: %s", e.Command, e.Err, e.Stdout, e.Stderr)
}

// Repo represents a GitHub repository
type Repo struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
}

// PR represents a GitHub Pull Request
type PR struct {
	Number int    `json:"number,omitempty"`
	Title  string `json:"title,omitempty"`
	State  string `json:"state,omitempty"`
	URL    string `json:"url,omitempty"`
}

// Issue represents a GitHub Issue
type Issue struct {
	Number int    `json:"number,omitempty"`
	Title  string `json:"title,omitempty"`
	State  string `json:"state,omitempty"`
	URL    string `json:"url,omitempty"`
}

// Service provides an interface to interact with the GitHub CLI (gh).
type Service struct {
	Dir string
}

// NewService creates a new GitHub service
func NewService() *Service {
	return &Service{}
}

// run executes a gh command and returns the stdout or a structured error
func (s *Service) run(args ...string) (string, error) {
	cmd := exec.Command("gh", args...)
	if s.Dir != "" {
		cmd.Dir = s.Dir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return stdout.String(), &GHError{
			Command: fmt.Sprintf("gh %v", args),
			Stdout:  stdout.String(),
			Stderr:  stderr.String(),
			Err:     err,
		}
	}
	return strings.TrimSpace(stdout.String()), nil
}

// CreateRepo creates a new GitHub repository
func (s *Service) CreateRepo(name string, isPrivate bool) (*Repo, error) {
	visibility := "--public"
	if isPrivate {
		visibility = "--private"
	}
	out, err := s.run("repo", "create", name, visibility)
	if err != nil {
		return nil, err
	}
	// gh repo create outputs the URL to stdout
	return &Repo{Name: name, URL: out}, nil
}

// CloneRepo clones a GitHub repository
func (s *Service) CloneRepo(url string) (*Repo, error) {
	_, err := s.run("repo", "clone", url)
	if err != nil {
		return nil, err
	}
	return &Repo{URL: url}, nil
}

// DeleteRepo deletes a GitHub repository
func (s *Service) DeleteRepo(name string) error {
	_, err := s.run("repo", "delete", name, "--yes")
	return err
}

// CreatePR creates a new Pull Request
func (s *Service) CreatePR(title, body string) (*PR, error) {
	out, err := s.run("pr", "create", "--title", title, "--body", body)
	if err != nil {
		return nil, err
	}
	// gh pr create outputs the URL to stdout
	return &PR{Title: title, URL: out}, nil
}

// ListPR lists pull requests for the repository
func (s *Service) ListPR() ([]PR, error) {
	out, err := s.run("pr", "list", "--json", "number,title,state,url")
	if err != nil {
		return nil, err
	}

	var prs []PR
	if err := json.Unmarshal([]byte(out), &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR list JSON: %w", err)
	}
	return prs, nil
}

// MergePR merges a pull request
func (s *Service) MergePR(number string) error {
	_, err := s.run("pr", "merge", number, "--merge")
	return err
}

// CreateIssue creates a new issue
func (s *Service) CreateIssue(title, body string) (*Issue, error) {
	out, err := s.run("issue", "create", "--title", title, "--body", body)
	if err != nil {
		return nil, err
	}
	// gh issue create outputs the URL to stdout
	return &Issue{Title: title, URL: out}, nil
}

// ListIssues lists issues for the repository
func (s *Service) ListIssues() ([]Issue, error) {
	out, err := s.run("issue", "list", "--json", "number,title,state,url")
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := json.Unmarshal([]byte(out), &issues); err != nil {
		return nil, fmt.Errorf("failed to parse issue list JSON: %w", err)
	}
	return issues, nil
}

// ViewRepo retrieves information about a repository
func (s *Service) ViewRepo(name string) (*Repo, error) {
	out, err := s.run("repo", "view", name, "--json", "name,description,url")
	if err != nil {
		return nil, err
	}

	var repo Repo
	if err := json.Unmarshal([]byte(out), &repo); err != nil {
		return nil, fmt.Errorf("failed to parse repo view JSON: %w", err)
	}
	return &repo, nil
}

// ForkRepo forks a repository
func (s *Service) ForkRepo(name string) error {
	_, err := s.run("repo", "fork", name, "--clone=false")
	return err
}

// ClosePR closes a pull request
func (s *Service) ClosePR(number string) error {
	_, err := s.run("pr", "close", number)
	return err
}

// CloseIssue closes an issue
func (s *Service) CloseIssue(number string) error {
	_, err := s.run("issue", "close", number)
	return err
}

// OpenRepo opens the repository in the web browser
func (s *Service) OpenRepo(name string) error {
	_, err := s.run("repo", "view", name, "--web")
	return err
}

// ListReleases lists releases in the repository
func (s *Service) ListReleases() (string, error) {
	return s.run("release", "list")
}

// CreateRelease creates a new release
func (s *Service) CreateRelease(tag, title, notes string) (string, error) {
	return s.run("release", "create", tag, "--title", title, "--notes", notes)
}
