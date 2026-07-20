package ai

import (
	"context"
	"fmt"

	aimodels "nova/internal/ai/models"
	"nova/internal/ai/groq"
	"nova/internal/models"
)

// AIProvider is the generic interface that all AI providers must implement.
type AIProvider interface {
	UpdateState(ctx context.Context, state string, history string, request string) (*aimodels.StateUpdate, error)
}

// NewProvider instantiates the correct AI provider based on configuration.
func NewProvider(cfg *models.Config, registry *models.ActionRegistry) (AIProvider, error) {
	switch cfg.AI.Provider {
	case "groq":
		return groq.NewProvider(cfg.AI.Model, registry)
	// Future providers like Claude, OpenAI, Ollama can be added here
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s", cfg.AI.Provider)
	}
}
