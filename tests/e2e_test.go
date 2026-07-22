package tests

import (
	"testing"

	"nova/internal/tools"
	"nova/internal/tools/filesystem"
	"nova/internal/tools/search"
	"nova/internal/memory"
	"nova/internal/llm"
)

func TestToolRegistry(t *testing.T) {
	registry := tools.NewRegistry()
	registry.Register(filesystem.NewReadFile())
	registry.Register(filesystem.NewListDirectory())
	registry.Register(search.New())

	if len(registry.All()) != 3 {
		t.Errorf("expected 3 tools, got %d", len(registry.All()))
	}

	tool, ok := registry.Get("read_file")
	if !ok {
		t.Fatal("expected to find read_file tool")
	}
	if tool.Name() != "read_file" {
		t.Errorf("expected name 'read_file', got %q", tool.Name())
	}

	_, ok = registry.Get("nonexistent")
	if ok {
		t.Error("expected not to find nonexistent tool")
	}
}

func TestToolDefinitionGeneration(t *testing.T) {
	registry := tools.NewRegistry()
	registry.Register(filesystem.NewReadFile())

	defs := registry.GenerateToolDefs()
	if len(defs) != 1 {
		t.Fatalf("expected 1 tool definition, got %d", len(defs))
	}

	if defs[0].Type != "function" {
		t.Errorf("expected type 'function', got %q", defs[0].Type)
	}
	if defs[0].Function.Name != "read_file" {
		t.Errorf("expected function name 'read_file', got %q", defs[0].Function.Name)
	}
}

func TestListDirectory(t *testing.T) {
	tool := filesystem.NewListDirectory()
	result, err := tool.Execute(map[string]any{"path": "."})
	if err != nil {
		t.Fatalf("list_directory failed: %v", err)
	}
	if result == "" {
		t.Error("expected non-empty directory listing")
	}
}

func TestMemoryStore(t *testing.T) {
	store := memory.New()

	store.AddSystemPrompt("You are a test agent.")
	store.AddUserMessage("Hello")
	store.AddAssistantMessage(&llm.Message{
		Role:    llm.RoleAssistant,
		Content: "Hi there!",
	})

	msgs := store.Messages()
	if len(msgs) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(msgs))
	}

	if msgs[0].Role != llm.RoleSystem {
		t.Errorf("expected first message to be system, got %s", msgs[0].Role)
	}
	if msgs[1].Role != llm.RoleUser {
		t.Errorf("expected second message to be user, got %s", msgs[1].Role)
	}
	if msgs[2].Role != llm.RoleAssistant {
		t.Errorf("expected third message to be assistant, got %s", msgs[2].Role)
	}

	// Test clear preserves system prompt
	store.Clear()
	msgs = store.Messages()
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message after clear, got %d", len(msgs))
	}
	if msgs[0].Role != llm.RoleSystem {
		t.Error("expected system prompt to be preserved after clear")
	}
}

func TestSearchFiles(t *testing.T) {
	tool := search.New()
	result, err := tool.Execute(map[string]any{
		"pattern": "package",
		"path":    "..",
		"include": ".go",
	})
	if err != nil {
		t.Fatalf("search_files failed: %v", err)
	}
	if result == "" {
		t.Error("expected search results for 'package' in .go files")
	}
}
