# Adding AI Providers to Nova

Nova is designed with a provider-independent AI architecture, allowing easy integration with multiple large language models such as Claude, OpenAI, and Ollama.

## Architecture Guidelines

The AI module is located in the `internal/ai/` directory and follows an interface-driven approach:

1. **`AIProvider` Interface**: Defined in `internal/ai/provider.go`. Any new AI backend must implement this generic interface:
   ```go
   type AIProvider interface {
       Plan(ctx context.Context, request string) (aimodels.ActionPlan, error)
   }
   ```
2. **Configuration Driven**: Provider selection is determined by `configs/config.yaml` using the `ai_provider` key.
3. **Secret Management**: API keys **must** always be read dynamically from environment variables (e.g., `OPENAI_API_KEY`). Never hardcode secrets or place them in configuration files.
4. **Structured Output**: AI providers must return a strongly-typed `ActionPlan` Go struct, not raw JSON strings. Prompt engineering or tool calling should be leveraged to force the LLM to adhere to this format.

## Step-by-Step Guide (e.g., Adding OpenAI)

1. Create a new sub-package: `internal/ai/openai/`
2. Create `openai.go` and define your provider struct:
   ```go
   package openai
   
   type Provider struct {
       // internal client or HTTP details
   }
   
   func NewProvider() (*Provider, error) {
       // Validate API keys here
   }
   
   func (p *Provider) Plan(ctx context.Context, request string) (aimodels.ActionPlan, error) {
       // Implementation logic
   }
   ```
3. Use the centralized system prompt defined in `internal/ai/prompt/prompt.go` to maintain consistent behavior across models.
4. Gracefully handle errors returned from the specific SDK, wrapping them properly.
5. In `internal/ai/provider.go`, add your new provider to the `NewProvider` factory method switch statement.
