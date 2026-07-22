package tools

import "encoding/json"

// Tool is the generic interface that every Nova tool must implement.
// Tools are self-describing and self-contained units of capability.
type Tool interface {
	// Name returns the unique identifier for this tool (e.g., "bash", "read_file").
	Name() string

	// Description returns a human-readable explanation of what the tool does.
	// This is injected into the LLM system prompt so the model knows when to use it.
	Description() string

	// Parameters returns the JSON Schema-style parameter definitions for this tool.
	Parameters() []ParameterDef

	// Execute runs the tool with the given arguments and returns the output string.
	// Errors are returned to the LLM so it can retry or adjust — they never crash the agent.
	Execute(args map[string]any) (string, error)
}

// ParameterDef describes a single parameter accepted by a tool.
type ParameterDef struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // "string", "integer", "boolean"
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// ToolDefinition is the OpenAI-compatible tool definition sent to the LLM.
type ToolDefinition struct {
	Type     string             `json:"type"` // always "function"
	Function FunctionDefinition `json:"function"`
}

// FunctionDefinition describes a function for LLM tool calling.
type FunctionDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// Registry holds all registered tools, keyed by name.
type Registry struct {
	tools map[string]Tool
	order []string // preserves insertion order for deterministic iteration
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry.
func (r *Registry) Register(t Tool) {
	name := t.Name()
	if _, exists := r.tools[name]; !exists {
		r.order = append(r.order, name)
	}
	r.tools[name] = t
}

// Get retrieves a tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// All returns all registered tools in insertion order.
func (r *Registry) All() []Tool {
	result := make([]Tool, 0, len(r.order))
	for _, name := range r.order {
		result = append(result, r.tools[name])
	}
	return result
}

// GenerateToolDefs builds the OpenAI-compatible tool definitions array for LLM requests.
func (r *Registry) GenerateToolDefs() []ToolDefinition {
	defs := make([]ToolDefinition, 0, len(r.order))

	for _, name := range r.order {
		t := r.tools[name]
		params := t.Parameters()

		// Build JSON Schema "object" for the parameters
		properties := make(map[string]map[string]string)
		required := make([]string, 0)

		for _, p := range params {
			properties[p.Name] = map[string]string{
				"type":        p.Type,
				"description": p.Description,
			}
			if p.Required {
				required = append(required, p.Name)
			}
		}

		schema := map[string]any{
			"type":       "object",
			"properties": properties,
			"required":   required,
		}

		schemaBytes, _ := json.Marshal(schema)

		defs = append(defs, ToolDefinition{
			Type: "function",
			Function: FunctionDefinition{
				Name:        name,
				Description: t.Description(),
				Parameters:  schemaBytes,
			},
		})
	}

	return defs
}
