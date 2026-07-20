package models

import "strings"

type AIConfig struct {
	Provider string `mapstructure:"provider"`
	Model    string `mapstructure:"model"`
}

// Config represents the application configuration structure
type Config struct {
	Environment string   `mapstructure:"environment"`
	LogLevel    string   `mapstructure:"log_level"`
	AI          AIConfig `mapstructure:"ai"`
}

// ActionType defines the type of action to be executed.
type ActionType string

const (
	ActionTypeCreateRepo   ActionType = "CreateRepo"
	ActionTypeCloneRepo    ActionType = "CloneRepo"
	ActionTypeCommit       ActionType = "Commit"
	ActionTypePush         ActionType = "Push"
	ActionTypePull         ActionType = "Pull"
	ActionTypeCreateBranch ActionType = "CreateBranch"
	ActionTypeDeleteBranch ActionType = "DeleteBranch"
	ActionTypeSwitchBranch ActionType = "SwitchBranch"
	ActionTypeListBranches ActionType = "ListBranches"
	ActionTypeStatus       ActionType = "Status"
	ActionTypeHistory      ActionType = "History"
	ActionTypeDiff         ActionType = "Diff"
	ActionTypeStash        ActionType = "Stash"
	ActionTypeFetch        ActionType = "Fetch"
	ActionTypeUndoCommit   ActionType = "UndoCommit"
	ActionTypePRCreate     ActionType = "PRCreate"
	ActionTypePRList       ActionType = "PRList"
	ActionTypeIssueCreate  ActionType = "IssueCreate"
	ActionTypeIssueList    ActionType = "IssueList"
	ActionTypeDeleteRepo   ActionType = "DeleteRepo"
	ActionTypeForcePush    ActionType = "ForcePush"
	ActionTypeHardReset    ActionType = "HardReset"
	ActionTypeCleanRepo    ActionType = "CleanRepo"

	// New Git operations
	ActionTypeRemoteAdd      ActionType = "RemoteAdd"
	ActionTypeRemoteRemove   ActionType = "RemoteRemove"
	ActionTypeRemoteShow     ActionType = "RemoteShow"
	ActionTypeAdd            ActionType = "Add"
	ActionTypeAmend          ActionType = "Amend"
	ActionTypeResetSoft      ActionType = "ResetSoft"
	ActionTypeResetMixed     ActionType = "ResetMixed"
	ActionTypeShow           ActionType = "Show"
	ActionTypeStashSave      ActionType = "StashSave"
	ActionTypeStashList      ActionType = "StashList"
	ActionTypeStashPop       ActionType = "StashPop"
	ActionTypeStashApply     ActionType = "StashApply"
	ActionTypeStashDrop      ActionType = "StashDrop"
	ActionTypeRenameBranch   ActionType = "RenameBranch"
	ActionTypeMerge          ActionType = "Merge"
	ActionTypeRebase         ActionType = "Rebase"
	ActionTypeTagCreate      ActionType = "TagCreate"
	ActionTypeTagList        ActionType = "TagList"
	ActionTypeTagDelete      ActionType = "TagDelete"
	ActionTypePushTag        ActionType = "PushTag"
	ActionTypeCherryPick     ActionType = "CherryPick"
	ActionTypeRevert         ActionType = "Revert"

	// New GitHub operations
	ActionTypeForkRepo       ActionType = "ForkRepo"
	ActionTypeClosePR        ActionType = "ClosePR"
	ActionTypeCloseIssue     ActionType = "CloseIssue"
	ActionTypeOpenRepo       ActionType = "OpenRepo"
	ActionTypeViewRepo       ActionType = "ViewRepo"
	ActionTypeReleaseList    ActionType = "ReleaseList"
	ActionTypeReleaseCreate  ActionType = "ReleaseCreate"

	// Meta actions (handled by conversation manager, not executor)
	ActionTypeCancel ActionType = "Cancel"
	ActionTypeExit   ActionType = "Exit"
)

// Action represents a unit of work that Nova can execute.
type Action struct {
	Type         ActionType
	Description  string
	RequiredArgs []string
	Prompts      map[string]string // Maps argument names to natural language prompts
}

// ActionRequest is used by the UI and Executor to track an action to be executed
type ActionRequest struct {
	Action Action
	Args   map[string]string
}

// ActionRegistry stores all supported actions in Nova.
type ActionRegistry struct {
	actions map[ActionType]Action
}

// NewActionRegistry initializes a registry with all core actions.
func NewActionRegistry() *ActionRegistry {
	r := &ActionRegistry{
		actions: make(map[ActionType]Action),
	}

	// Register all core actions with their required arguments and prompts
	r.Register(Action{
		Type:         ActionTypeCreateRepo,
		Description:  "Create a new repository",
		RequiredArgs: []string{"name", "visibility"},
		Prompts: map[string]string{
			"name":       "Repository name?",
			"visibility": "Public or private?",
		},
	})
	r.Register(Action{
		Type:         ActionTypeCloneRepo,
		Description:  "Clone a repository",
		RequiredArgs: []string{"url"},
		Prompts: map[string]string{
			"url": "Repository URL?",
		},
	})
	r.Register(Action{
		Type:         ActionTypeDeleteRepo,
		Description:  "Delete a repository",
		RequiredArgs: []string{"name"},
		Prompts: map[string]string{
			"name": "Repository name to delete?",
		},
	})
	r.Register(Action{
		Type:         ActionTypeCommit,
		Description:  "Commit changes",
		RequiredArgs: []string{"message"},
		Prompts: map[string]string{
			"message": "Commit message?",
		},
	})
	r.Register(Action{Type: ActionTypePush, Description: "Push commits"})
	r.Register(Action{Type: ActionTypeForcePush, Description: "Force push commits"})
	r.Register(Action{Type: ActionTypePull, Description: "Pull changes"})
	r.Register(Action{
		Type:         ActionTypeCreateBranch,
		Description:  "Create a new branch",
		RequiredArgs: []string{"branch"},
		Prompts: map[string]string{
			"branch": "Branch name?",
		},
	})
	r.Register(Action{
		Type:         ActionTypeDeleteBranch,
		Description:  "Delete a branch",
		RequiredArgs: []string{"branch"},
		Prompts: map[string]string{
			"branch": "Branch name to delete?",
		},
	})
	r.Register(Action{
		Type:         ActionTypeSwitchBranch,
		Description:  "Switch branches",
		RequiredArgs: []string{"branch"},
		Prompts: map[string]string{
			"branch": "Branch name to switch to?",
		},
	})
	r.Register(Action{Type: ActionTypeListBranches, Description: "List all branches"})
	r.Register(Action{Type: ActionTypeStatus, Description: "View git status"})
	r.Register(Action{Type: ActionTypeHistory, Description: "View commit history"})
	r.Register(Action{Type: ActionTypeDiff, Description: "View git diff"})
	r.Register(Action{Type: ActionTypeStash, Description: "Stash changes"})
	r.Register(Action{Type: ActionTypeFetch, Description: "Fetch updates"})
	r.Register(Action{Type: ActionTypeUndoCommit, Description: "Undo the last commit"})
	r.Register(Action{Type: ActionTypeHardReset, Description: "Hard reset repository"})
	r.Register(Action{Type: ActionTypeCleanRepo, Description: "Clean repository"})

	r.Register(Action{
		Type:         ActionTypePRCreate,
		Description:  "Create a pull request",
		RequiredArgs: []string{"title", "body"},
		Prompts: map[string]string{
			"title": "PR title?",
			"body":  "PR body?",
		},
	})
	r.Register(Action{Type: ActionTypePRList, Description: "List pull requests"})
	r.Register(Action{
		Type:         ActionTypeIssueCreate,
		Description:  "Create an issue",
		RequiredArgs: []string{"title", "body"},
		Prompts: map[string]string{
			"title": "Issue title?",
			"body":  "Issue body?",
		},
	})
	r.Register(Action{Type: ActionTypeIssueList, Description: "List issues"})

	// Register new Git actions
	r.Register(Action{
		Type:         ActionTypeRemoteAdd,
		Description:  "Add a remote",
		RequiredArgs: []string{"name", "url"},
		Prompts:      map[string]string{"name": "Remote name?", "url": "Remote URL?"},
	})
	r.Register(Action{
		Type:         ActionTypeRemoteRemove,
		Description:  "Remove a remote",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Remote name to remove?"},
	})
	r.Register(Action{Type: ActionTypeRemoteShow, Description: "Show remotes"})
	r.Register(Action{
		Type:         ActionTypeAdd,
		Description:  "Add files to staging",
		RequiredArgs: []string{"path"},
		Prompts:      map[string]string{"path": "File path to add?"},
	})
	r.Register(Action{Type: ActionTypeAmend, Description: "Amend the last commit"})
	r.Register(Action{
		Type:         ActionTypeResetSoft,
		Description:  "Soft reset",
		RequiredArgs: []string{"target"},
		Prompts:      map[string]string{"target": "Commit/branch to reset to?"},
	})
	r.Register(Action{
		Type:         ActionTypeResetMixed,
		Description:  "Mixed reset",
		RequiredArgs: []string{"target"},
		Prompts:      map[string]string{"target": "Commit/branch to reset to?"},
	})
	r.Register(Action{
		Type:         ActionTypeShow,
		Description:  "Show object",
		RequiredArgs: []string{"object"},
		Prompts:      map[string]string{"object": "Object (commit/tag) to show?"},
	})
	r.Register(Action{
		Type:         ActionTypeStashSave,
		Description:  "Save stash",
		RequiredArgs: []string{"message"},
		Prompts:      map[string]string{"message": "Stash message?"},
	})
	r.Register(Action{Type: ActionTypeStashList, Description: "List stashes"})
	r.Register(Action{Type: ActionTypeStashPop, Description: "Pop stash"})
	r.Register(Action{Type: ActionTypeStashApply, Description: "Apply stash"})
	r.Register(Action{Type: ActionTypeStashDrop, Description: "Drop stash"})
	r.Register(Action{
		Type:         ActionTypeRenameBranch,
		Description:  "Rename branch",
		RequiredArgs: []string{"old", "new"},
		Prompts:      map[string]string{"old": "Old branch name?", "new": "New branch name?"},
	})
	r.Register(Action{
		Type:         ActionTypeMerge,
		Description:  "Merge branch",
		RequiredArgs: []string{"branch"},
		Prompts:      map[string]string{"branch": "Branch to merge into current?"},
	})
	r.Register(Action{
		Type:         ActionTypeRebase,
		Description:  "Rebase branch",
		RequiredArgs: []string{"branch"},
		Prompts:      map[string]string{"branch": "Branch to rebase onto?"},
	})
	r.Register(Action{
		Type:         ActionTypeTagCreate,
		Description:  "Create tag",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Tag name?"},
	})
	r.Register(Action{Type: ActionTypeTagList, Description: "List tags"})
	r.Register(Action{
		Type:         ActionTypeTagDelete,
		Description:  "Delete tag",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Tag to delete?"},
	})
	r.Register(Action{
		Type:         ActionTypePushTag,
		Description:  "Push tag",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Tag to push?"},
	})
	r.Register(Action{
		Type:         ActionTypeCherryPick,
		Description:  "Cherry pick commit",
		RequiredArgs: []string{"commit"},
		Prompts:      map[string]string{"commit": "Commit to cherry-pick?"},
	})
	r.Register(Action{
		Type:         ActionTypeRevert,
		Description:  "Revert commit",
		RequiredArgs: []string{"commit"},
		Prompts:      map[string]string{"commit": "Commit to revert?"},
	})

	// Register new GitHub actions
	r.Register(Action{
		Type:         ActionTypeForkRepo,
		Description:  "Fork repository",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Repository to fork?"},
	})
	r.Register(Action{
		Type:         ActionTypeClosePR,
		Description:  "Close PR",
		RequiredArgs: []string{"number"},
		Prompts:      map[string]string{"number": "PR number to close?"},
	})
	r.Register(Action{
		Type:         ActionTypeCloseIssue,
		Description:  "Close issue",
		RequiredArgs: []string{"number"},
		Prompts:      map[string]string{"number": "Issue number to close?"},
	})
	r.Register(Action{
		Type:         ActionTypeOpenRepo,
		Description:  "Open repository in web",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Repository to open?"},
	})
	r.Register(Action{
		Type:         ActionTypeViewRepo,
		Description:  "View repository info",
		RequiredArgs: []string{"name"},
		Prompts:      map[string]string{"name": "Repository to view?"},
	})
	r.Register(Action{Type: ActionTypeReleaseList, Description: "List releases"})
	r.Register(Action{
		Type:         ActionTypeReleaseCreate,
		Description:  "Create release",
		RequiredArgs: []string{"tag", "title", "notes"},
		Prompts:      map[string]string{"tag": "Release tag?", "title": "Release title?", "notes": "Release notes?"},
	})

	// Meta actions — handled directly by the conversation manager, never reach the executor
	r.Register(Action{
		Type:        ActionTypeCancel,
		Description: "Cancel the current pending action",
	})
	r.Register(Action{
		Type:        ActionTypeExit,
		Description: "Exit Nova",
	})

	return r
}

// Register adds an action to the registry.
func (r *ActionRegistry) Register(a Action) {
	r.actions[a.Type] = a
}

// Get retrieves an action from the registry by its type (case-insensitive).
func (r *ActionRegistry) Get(t ActionType) (Action, bool) {
	a, ok := r.actions[t]
	if ok {
		return a, true
	}
	
	// Case-insensitive fallback
	for key, action := range r.actions {
		if strings.EqualFold(string(key), string(t)) {
			return action, true
		}
	}
	
	return Action{}, false
}

// All returns a map of all registered actions
func (r *ActionRegistry) All() map[ActionType]Action {
	return r.actions
}
