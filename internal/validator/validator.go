package validator

import (
	"fmt"
	"nova/internal/models"
)

// Validator ensures steps or inputs are safe and correct before execution.
type Validator struct {
	registry *models.ActionRegistry
}

// NewValidator creates a new Validator with the given action registry.
func NewValidator(registry *models.ActionRegistry) *Validator {
	return &Validator{
		registry: registry,
	}
}

// NeedsConfirmation determines if an action is destructive and requires user confirmation.
func (v *Validator) NeedsConfirmation(actionType models.ActionType, args map[string]string) (bool, string) {
	switch actionType {
	case models.ActionTypeDeleteBranch:
		return true, fmt.Sprintf("Delete branch %s?", args["branch"])
	case models.ActionTypeDeleteRepo:
		return true, fmt.Sprintf("Delete repository %s?", args["name"])
	case models.ActionTypeForcePush:
		return true, "Force push changes?"
	case models.ActionTypeHardReset:
		return true, "Perform a hard reset? This will discard all uncommitted changes."
	case models.ActionTypeCleanRepo:
		return true, "Clean repository? This will delete untracked files."
	case models.ActionTypeTagDelete:
		return true, fmt.Sprintf("Delete tag %s?", args["name"])
	case models.ActionTypeRemoteRemove:
		return true, fmt.Sprintf("Remove remote %s?", args["name"])
	case models.ActionTypeRevert:
		return true, fmt.Sprintf("Revert commit %s?", args["commit"])
	case models.ActionTypeClosePR:
		return true, fmt.Sprintf("Close PR #%s?", args["number"])
	case models.ActionTypeCloseIssue:
		return true, fmt.Sprintf("Close issue #%s?", args["number"])
	}
	return false, ""
}
