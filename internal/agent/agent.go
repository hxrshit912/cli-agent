package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"nova/internal/llm"
	"nova/internal/logger"
	"nova/internal/memory"
	"nova/internal/tools"
)

const systemPrompt = `You are Nova, an autonomous AI developer agent running in a terminal.

You have access to tools to interact with the local filesystem, run bash commands, manage Git repositories, and interact with GitHub. You operate in an iterative loop: you can call tools, observe results, and continue reasoning until the task is complete.

## How to work

1. Analyze the user's request carefully.
2. Break complex tasks into steps.
3. Use tools to gather information, execute commands, and make changes.
4. After each tool execution, analyze the result and decide the next step.
5. When the task is fully complete, respond with a final answer summarizing what you did.

## Important rules

- If a tool fails, analyze the error and try a different approach. Do NOT give up on the first failure.
- Always verify your work (e.g., check git status after staging files, read a file after writing it).
- When writing code, produce complete, working implementations — not stubs or placeholders.
- For git commits, write clear, descriptive commit messages.
- For complex operations, explain your plan before executing.
- If you don't need tools to answer (e.g., a general knowledge question), respond directly without using any tools.

## Environment
- OS: %s
- Shell: %s
- Working Directory: %s
- Project Root: %s
`

// Agent is the core autonomous agent loop.
// It iteratively calls the LLM, executes tool calls, feeds results back,
// and continues until the LLM produces a final answer.
type Agent struct {
	provider llm.Provider
	tools    *tools.Registry
	memory   *memory.Store
	log      *logger.Logger
	maxIter  int
}

// New creates a new Agent.
func New(provider llm.Provider, toolRegistry *tools.Registry, maxIter int) *Agent {
	mem := memory.New()

	// Build system prompt with environment info
	cwd, _ := os.Getwd()
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}
	projectRoot := filepath.Base(cwd)

	prompt := fmt.Sprintf(systemPrompt, runtime.GOOS, shell, cwd, projectRoot)
	mem.AddSystemPrompt(prompt)

	return &Agent{
		provider: provider,
		tools:    toolRegistry,
		memory:   mem,
		log:      logger.NewLogger(),
		maxIter:  maxIter,
	}
}

// Run processes a user request through the agent loop.
// It returns the final answer string or an error.
func (a *Agent) Run(ctx context.Context, userInput string) (string, error) {
	a.memory.AddUserMessage(userInput)

	for i := 0; i < a.maxIter; i++ {
		a.log.Debug("--- Agent iteration %d/%d ---", i+1, a.maxIter)

		// Call LLM with full conversation history + tool definitions
		resp, err := a.provider.Chat(ctx, a.memory.Messages(), a.tools.GenerateToolDefs())
		if err != nil {
			return "", fmt.Errorf("llm error on iteration %d: %w", i+1, err)
		}

		// Store the assistant's response
		a.memory.AddAssistantMessage(resp)

		// If no tool calls → this is the final answer
		if len(resp.ToolCalls) == 0 {
			a.log.Debug("Agent produced final answer (iteration %d)", i+1)
			return resp.Content, nil
		}

		// Execute each tool call
		for _, tc := range resp.ToolCalls {
			a.log.Debug("Tool call: %s (id=%s)", tc.Name, tc.ID)

			tool, ok := a.tools.Get(tc.Name)
			if !ok {
				errMsg := fmt.Sprintf("Unknown tool: %q. Available tools: use one of the registered tools.", tc.Name)
				a.log.Debug("Unknown tool %q", tc.Name)
				a.memory.AddToolResult(tc.ID, tc.Name, errMsg)
				continue
			}

			// Execute the tool — errors are fed back to the LLM, never crash the agent
			result, err := tool.Execute(tc.Arguments)
			if err != nil {
				errResult := fmt.Sprintf("Error: %s", err.Error())
				fmt.Printf("  ✗ %s: %s\n", tc.Name, err.Error())
				a.memory.AddToolResult(tc.ID, tc.Name, errResult)
			} else {
				// Print a concise status line for the user
				preview := result
				if len(preview) > 100 {
					preview = preview[:100] + "..."
				}
				fmt.Printf("  ✓ %s: %s\n", tc.Name, preview)
				a.memory.AddToolResult(tc.ID, tc.Name, result)
			}
		}
	}

	return "", fmt.Errorf("agent reached max iterations (%d) without producing a final answer", a.maxIter)
}

// ClearHistory resets the conversation but preserves the system prompt.
func (a *Agent) ClearHistory() {
	a.memory.Clear()
}
