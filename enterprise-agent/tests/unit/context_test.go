package unit

import (
	"context"
	"testing"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	ctx_pkg "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/context"
)

func TestContextManager(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	store := ctx_pkg.NewInMemoryStateStore()
	ctxMgr := ctx_pkg.NewContextManager(store, mockLLM, 8000)

	t.Run("SaveAndLoadState", func(t *testing.T) {
		state := &common.SessionState{
			SessionID: "test-session-1",
			Messages: []common.Message{
				{
					ID:      "msg-1",
					Role:    "user",
					Content: "Hello",
				},
			},
			Context: map[string]interface{}{
				"project": "test-project",
			},
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}

		err := ctxMgr.SaveState(ctx, state)
		if err != nil {
			t.Errorf("Expected no error saving state, got %v", err)
		}

		loaded, err := ctxMgr.LoadState(ctx, "test-session-1")
		if err != nil {
			t.Errorf("Expected no error loading state, got %v", err)
		}

		if loaded.SessionID != state.SessionID {
			t.Errorf("Expected session ID '%s', got '%s'", state.SessionID, loaded.SessionID)
		}

		if len(loaded.Messages) != len(state.Messages) {
			t.Errorf("Expected %d messages, got %d", len(state.Messages), len(loaded.Messages))
		}
	})

	t.Run("UpdateContext", func(t *testing.T) {
		// Create initial state
		state := &common.SessionState{
			SessionID:   "test-session-2",
			Messages:    []common.Message{},
			Context:     make(map[string]interface{}),
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}
		_ = ctxMgr.SaveState(ctx, state)

		// Update context
		updates := map[string]interface{}{
			"project":  "new-project",
			"user":     "test-user",
			"priority": "high",
		}

		err := ctxMgr.UpdateContext(ctx, "test-session-2", updates)
		if err != nil {
			t.Errorf("Expected no error updating context, got %v", err)
		}

		// Verify updates
		loaded, _ := ctxMgr.LoadState(ctx, "test-session-2")

		if loaded.Context["project"] != "new-project" {
			t.Error("Context not updated correctly")
		}
		if loaded.Context["user"] != "test-user" {
			t.Error("Context not updated correctly")
		}
	})

	t.Run("GetContextWindow", func(t *testing.T) {
		state := &common.SessionState{
			SessionID: "test-session-3",
			Messages: []common.Message{
				{ID: "1", Role: "user", Content: "First message"},
				{ID: "2", Role: "assistant", Content: "First response"},
				{ID: "3", Role: "user", Content: "Second message"},
			},
			Context: map[string]interface{}{
				"project": "test-project",
			},
			Phase:       common.PhaseClarification,
			LastUpdated: time.Now(),
		}
		_ = ctxMgr.SaveState(ctx, state)

		window, err := ctxMgr.GetContextWindow(ctx, "test-session-3", 8000)
		if err != nil {
			t.Errorf("Expected no error getting context window, got %v", err)
		}

		if window == nil {
			t.Fatal("Expected context window, got nil")
		}

		if window.SystemPrompt == "" {
			t.Error("Expected system prompt")
		}

		if len(window.Messages) == 0 {
			t.Error("Expected messages in context window")
		}

		if window.MaxTokens != 8000 {
			t.Errorf("Expected max tokens 8000, got %d", window.MaxTokens)
		}
	})

	t.Run("GetContextWindowWithSpec", func(t *testing.T) {
		state := &common.SessionState{
			SessionID: "test-session-4",
			Messages:  []common.Message{},
			CurrentSpec: &common.Specification{
				ID:          "spec-1",
				Title:       "Test Feature",
				Description: "Test feature description",
				AcceptanceCriteria: []string{
					"Criterion 1",
					"Criterion 2",
				},
			},
			Context:     map[string]interface{}{},
			Phase:       common.PhaseSpecification,
			LastUpdated: time.Now(),
		}
		_ = ctxMgr.SaveState(ctx, state)

		window, err := ctxMgr.GetContextWindow(ctx, "test-session-4", 8000)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// System prompt should contain spec info
		if window.SystemPrompt == "" {
			t.Error("Expected system prompt with spec info")
		}
	})

	t.Run("SummarizeHistory", func(t *testing.T) {
		messages := []common.Message{
			{ID: "1", Role: "user", Content: "Can you help me implement a comprehensive authentication system with OAuth2, social login providers including Google, Facebook, and GitHub, plus two-factor authentication?"},
			{ID: "2", Role: "assistant", Content: "Sure, I can help with that. We need to design the OAuth2 flow, configure each social provider, and set up TOTP or SMS-based 2FA. Let me start by outlining the architecture."},
			{ID: "3", Role: "user", Content: "JWT based authentication with RS256 signing, refresh token rotation, and proper session management across distributed services"},
			{ID: "4", Role: "assistant", Content: "Great, I'll create a detailed specification covering JWT configuration, refresh token strategy, session storage options, and cross-service authentication patterns."},
		}

		summary, err := ctxMgr.SummarizeHistory(ctx, messages, 200)
		if err != nil {
			t.Fatalf("Expected no error summarizing history, got %v", err)
		}

		if summary == "" {
			t.Fatal("Expected summary, got empty string")
		}

		// Summary should be non-trivial
		if len(summary) < 20 {
			t.Error("Summary is too short to be useful")
		}
	})
}

func TestFileStateStore(t *testing.T) {
	ctx := context.Background()

	// Create temporary directory for test
	store, err := ctx_pkg.NewFileStateStore("./test_state_store")
	if err != nil {
		t.Fatalf("Failed to create file state store: %v", err)
	}

	t.Run("SaveAndLoad", func(t *testing.T) {
		state := &common.SessionState{
			SessionID: "file-test-1",
			Messages: []common.Message{
				{ID: "1", Role: "user", Content: "Test message"},
			},
			Context:     map[string]interface{}{"key": "value"},
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}

		err := store.Save(ctx, state)
		if err != nil {
			t.Errorf("Expected no error saving, got %v", err)
		}

		loaded, err := store.Load(ctx, "file-test-1")
		if err != nil {
			t.Errorf("Expected no error loading, got %v", err)
		}

		if loaded.SessionID != state.SessionID {
			t.Error("Session ID mismatch")
		}
	})

	t.Run("LoadNonExistent", func(t *testing.T) {
		loaded, err := store.Load(ctx, "non-existent")
		if err != nil {
			t.Errorf("Expected no error (should create new state), got %v", err)
		}

		if loaded.SessionID != "non-existent" {
			t.Error("Expected new state with given session ID")
		}
	})

	t.Run("List", func(t *testing.T) {
		// Save a few states
		for i := 0; i < 3; i++ {
			state := &common.SessionState{
				SessionID:   string(rune('a' + i)),
				Messages:    []common.Message{},
				Context:     map[string]interface{}{},
				Phase:       common.PhaseInitial,
				LastUpdated: time.Now(),
			}
			_ = store.Save(ctx, state)
		}

		sessions, err := store.List(ctx)
		if err != nil {
			t.Errorf("Expected no error listing, got %v", err)
		}

		if len(sessions) < 3 {
			t.Errorf("Expected at least 3 sessions, got %d", len(sessions))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		state := &common.SessionState{
			SessionID:   "delete-test",
			Messages:    []common.Message{},
			Context:     map[string]interface{}{},
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}
		_ = store.Save(ctx, state)

		err := store.Delete(ctx, "delete-test")
		if err != nil {
			t.Errorf("Expected no error deleting, got %v", err)
		}
	})
}

func TestInMemoryStateStore(t *testing.T) {
	ctx := context.Background()
	store := ctx_pkg.NewInMemoryStateStore()

	t.Run("SaveAndLoad", func(t *testing.T) {
		state := &common.SessionState{
			SessionID:   "mem-test-1",
			Messages:    []common.Message{},
			Context:     map[string]interface{}{},
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}

		err := store.Save(ctx, state)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		loaded, err := store.Load(ctx, "mem-test-1")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if loaded.SessionID != state.SessionID {
			t.Error("Session ID mismatch")
		}
	})

	t.Run("LoadNonExistent", func(t *testing.T) {
		loaded, err := store.Load(ctx, "non-existent")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if loaded.SessionID != "non-existent" {
			t.Error("Expected new state")
		}
	})

	t.Run("List", func(t *testing.T) {
		// Save multiple states
		for i := 0; i < 5; i++ {
			state := &common.SessionState{
				SessionID:   string(rune('a' + i)),
				Messages:    []common.Message{},
				Context:     map[string]interface{}{},
				Phase:       common.PhaseInitial,
				LastUpdated: time.Now(),
			}
			_ = store.Save(ctx, state)
		}

		sessions, err := store.List(ctx)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(sessions) < 5 {
			t.Errorf("Expected at least 5 sessions, got %d", len(sessions))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		state := &common.SessionState{
			SessionID:   "delete-mem-test",
			Messages:    []common.Message{},
			Context:     map[string]interface{}{},
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}
		_ = store.Save(ctx, state)

		err := store.Delete(ctx, "delete-mem-test")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Try to load deleted state should return new empty state
		loaded, _ := store.Load(ctx, "delete-mem-test")
		if len(loaded.Messages) != 0 {
			t.Error("Expected empty state after delete")
		}
	})
}

func BenchmarkContextManager(b *testing.B) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	store := ctx_pkg.NewInMemoryStateStore()
	ctxMgr := ctx_pkg.NewContextManager(store, mockLLM, 8000)

	state := &common.SessionState{
		SessionID: "bench-session",
		Messages: []common.Message{
			{ID: "1", Role: "user", Content: "Message 1"},
			{ID: "2", Role: "assistant", Content: "Response 1"},
			{ID: "3", Role: "user", Content: "Message 2"},
		},
		Context:     map[string]interface{}{"project": "test"},
		Phase:       common.PhaseInitial,
		LastUpdated: time.Now(),
	}
	_ = ctxMgr.SaveState(ctx, state)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ctxMgr.GetContextWindow(ctx, "bench-session", 8000)
	}
}
