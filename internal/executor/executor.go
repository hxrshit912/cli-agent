package executor

import (
	"fmt"
	"strings"
	"nova/internal/git"
	"nova/internal/github"
	"nova/internal/models"
)

// Executor runs the planned steps against external tools (e.g., Git, GitHub).
type Executor struct {
	gitService *git.Service
	ghService  *github.Service
}

func NewExecutor() *Executor {
	return &Executor{
		gitService: git.NewService(),
		ghService:  github.NewService(),
	}
}

// Execute performs the parsed action using the appropriate service.
func (e *Executor) Execute(action *models.ActionRequest) (string, error) {
	switch action.Action.Type {
	case models.ActionTypeCreateRepo:
		name := action.Args["name"]
		if strings.Contains(name, " ") {
			return "", fmt.Errorf("invalid repository name %q — names cannot contain spaces. Please provide a short identifier like 'my-project'", name)
		}
		isPrivate := action.Args["visibility"] == "private"
		repo, err := e.ghService.CreateRepo(name, isPrivate)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Repository created: %s", repo.URL), nil
	case models.ActionTypeCloneRepo:
		repo, err := e.ghService.CloneRepo(action.Args["url"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Cloned repository: %s", repo.URL), nil
	case models.ActionTypeDeleteRepo:
		err := e.ghService.DeleteRepo(action.Args["name"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Repository deleted: %s", action.Args["name"]), nil
	case models.ActionTypeCommit:
		return e.gitService.Commit(action.Args["message"])
	case models.ActionTypePush:
		return e.gitService.Push()
	case models.ActionTypeForcePush:
		return e.gitService.Push("-f")
	case models.ActionTypePull:
		return e.gitService.Pull()
	case models.ActionTypeCreateBranch:
		return e.gitService.CreateBranch(action.Args["branch"])
	case models.ActionTypeDeleteBranch:
		return e.gitService.DeleteBranch(action.Args["branch"])
	case models.ActionTypeSwitchBranch:
		return e.gitService.Checkout(action.Args["branch"])
	case models.ActionTypeListBranches:
		return e.gitService.Branches()
	case models.ActionTypeStatus:
		return e.gitService.Status()
	case models.ActionTypeHistory:
		return e.gitService.Log()
	case models.ActionTypeDiff:
		return e.gitService.Diff()
	case models.ActionTypeStash:
		return e.gitService.Stash()
	case models.ActionTypeFetch:
		return e.gitService.Fetch()
	case models.ActionTypeUndoCommit:
		return e.gitService.Reset("--soft", "HEAD~1")
	case models.ActionTypeHardReset:
		return e.gitService.Reset("--hard")
	case models.ActionTypeCleanRepo:
		return e.gitService.Clean()
	case models.ActionTypePRCreate:
		pr, err := e.ghService.CreatePR(action.Args["title"], action.Args["body"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Pull Request created: %s", pr.URL), nil
	case models.ActionTypePRList:
		prs, err := e.ghService.ListPR()
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Found %d PRs.", len(prs)), nil
	case models.ActionTypeIssueCreate:
		issue, err := e.ghService.CreateIssue(action.Args["title"], action.Args["body"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Issue created: %s", issue.URL), nil
	case models.ActionTypeIssueList:
		issues, err := e.ghService.ListIssues()
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Found %d issues.", len(issues)), nil
		
	// New Git operations
	case models.ActionTypeRemoteAdd:
		return e.gitService.Remote("add", action.Args["name"], action.Args["url"])
	case models.ActionTypeRemoteRemove:
		return e.gitService.Remote("remove", action.Args["name"])
	case models.ActionTypeRemoteShow:
		return e.gitService.Remote("show", "")
	case models.ActionTypeAdd:
		return e.gitService.Add(action.Args["path"])
	case models.ActionTypeAmend:
		return e.gitService.Amend()
	case models.ActionTypeResetSoft:
		return e.gitService.Reset("--soft", action.Args["target"])
	case models.ActionTypeResetMixed:
		return e.gitService.Reset("--mixed", action.Args["target"])
	case models.ActionTypeShow:
		return e.gitService.Show(action.Args["object"])
	case models.ActionTypeStashSave:
		return e.gitService.Stash("save", action.Args["message"])
	case models.ActionTypeStashList:
		return e.gitService.Stash("list")
	case models.ActionTypeStashPop:
		return e.gitService.Stash("pop")
	case models.ActionTypeStashApply:
		return e.gitService.Stash("apply")
	case models.ActionTypeStashDrop:
		return e.gitService.Stash("drop")
	case models.ActionTypeRenameBranch:
		return e.gitService.RenameBranch(action.Args["old"], action.Args["new"])
	case models.ActionTypeMerge:
		return e.gitService.Merge(action.Args["branch"])
	case models.ActionTypeRebase:
		return e.gitService.Rebase(action.Args["branch"])
	case models.ActionTypeTagCreate:
		return e.gitService.Tag("create", action.Args["name"])
	case models.ActionTypeTagList:
		return e.gitService.Tag("list", "")
	case models.ActionTypeTagDelete:
		return e.gitService.Tag("delete", action.Args["name"])
	case models.ActionTypePushTag:
		return e.gitService.PushTag(action.Args["name"])
	case models.ActionTypeCherryPick:
		return e.gitService.CherryPick(action.Args["commit"])
	case models.ActionTypeRevert:
		return e.gitService.Revert(action.Args["commit"])

	// New GitHub operations
	case models.ActionTypeForkRepo:
		err := e.ghService.ForkRepo(action.Args["name"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Forked repository: %s", action.Args["name"]), nil
	case models.ActionTypeClosePR:
		err := e.ghService.ClosePR(action.Args["number"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Closed PR: %s", action.Args["number"]), nil
	case models.ActionTypeCloseIssue:
		err := e.ghService.CloseIssue(action.Args["number"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Closed Issue: %s", action.Args["number"]), nil
	case models.ActionTypeOpenRepo:
		err := e.ghService.OpenRepo(action.Args["name"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Opened repository in browser: %s", action.Args["name"]), nil
	case models.ActionTypeViewRepo:
		repo, err := e.ghService.ViewRepo(action.Args["name"])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Repository: %s\nURL: %s\nDescription: %s", repo.Name, repo.URL, repo.Description), nil
	case models.ActionTypeReleaseList:
		return e.ghService.ListReleases()
	case models.ActionTypeReleaseCreate:
		return e.ghService.CreateRelease(action.Args["tag"], action.Args["title"], action.Args["notes"])
	default:
		return "", fmt.Errorf("execution for %s is not implemented yet", action.Action.Type)
	}
}
