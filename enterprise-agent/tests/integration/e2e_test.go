package integration

import (
	"context"
	"testing"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/agents"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	ctx_pkg "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/context"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/search"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/spec"
)

// TestEndToEndWorkflow tests the complete enterprise agent workflow
func TestEndToEndWorkflow(t *testing.T) {
	ctx := context.Background()

	// Setup: Create all components
	mockLLM := common.NewMockLLMProvider()

	// 1. Setup Search System
	fedSearch := search.NewFederatedSearch()

	// Add mock search engines with enterprise data
	confluenceEngine := search.NewMockEngine("confluence", true)
	confluenceEngine.SetResults([]*common.Source{
		{
			Type:    "confluence",
			URL:     "https://wiki.company.com/auth-design",
			Title:   "Authentication System Design",
			Snippet: "Our authentication uses JWT tokens with refresh token rotation...",
			Score:   95.0,
			Date:    time.Now(),
			Metadata: map[string]interface{}{
				"space": "Engineering",
			},
		},
	})

	jiraEngine := search.NewMockEngine("jira", true)
	jiraEngine.SetResults([]*common.Source{
		{
			Type:    "jira",
			URL:     "https://jira.company.com/browse/AUTH-123",
			Title:   "[AUTH-123] Implement JWT Authentication",
			Snippet: "As a user, I want to securely authenticate so that I can access the system",
			Score:   90.0,
			Date:    time.Now(),
			Metadata: map[string]interface{}{
				"status": "In Progress",
			},
		},
	})

	_ = fedSearch.AddEngine(confluenceEngine)
	_ = fedSearch.AddEngine(jiraEngine)

	// 2. Setup Agent System
	classifier := agents.NewLLMClassifier(mockLLM)
	router := agents.NewAgentRouter(classifier)

	searchAgent := agents.NewSearchAgent("search-agent", mockLLM, fedSearch)
	coderAgent := agents.NewCoderAgent("coder-agent", mockLLM)
	plannerAgent := agents.NewPlannerAgent("planner-agent", mockLLM)
	clarificationAgent := agents.NewClarificationAgent("clarification-agent", mockLLM)

	_ = router.RegisterAgent(searchAgent)
	_ = router.RegisterAgent(coderAgent)
	_ = router.RegisterAgent(plannerAgent)
	_ = router.RegisterAgent(clarificationAgent)

	orchestrator := agents.NewSimpleOrchestrator(router)

	// 3. Setup Spec System
	specManager := spec.NewSpecManager(mockLLM)

	// 4. Setup Context System
	stateStore := ctx_pkg.NewInMemoryStateStore()
	contextManager := ctx_pkg.NewContextManager(stateStore, mockLLM, 8000)

	// --- Test Workflow ---

	t.Run("Phase1_ResearchQuestion", func(t *testing.T) {
		// User asks a research question
		request := common.AgentRequest{
			ID:    "req-1",
			Query: "How does our authentication system work?",
		}

		response, err := orchestrator.Execute(ctx, request)
		if err != nil {
			t.Fatalf("Failed to execute research question: %v", err)
		}

		if response == nil {
			t.Fatal("Expected response, got nil")
		}

		// Should have found sources from Confluence/Jira
		if len(response.Sources) == 0 {
			t.Error("Expected sources from enterprise search")
		}

		// Should contain answer synthesized from sources
		if response.Content == "" {
			t.Error("Expected answer content")
		}

		t.Logf("Research Response: %s", response.Content)
		t.Logf("Found %d sources", len(response.Sources))
	})

	t.Run("Phase2_SpecificationCreation", func(t *testing.T) {
		// User requests a new feature
		userRequest := "I want to add OAuth2 support to our authentication system"

		// Create initial specification
		specification, err := specManager.CreateSpec(ctx, userRequest)
		if err != nil {
			t.Fatalf("Failed to create spec: %v", err)
		}

		if specification.ID == "" {
			t.Error("Spec should have ID")
		}

		t.Logf("Created Spec: %s", specification.Title)
		t.Logf("Description: %s", specification.Description)

		// Get clarifying questions
		questions, err := specManager.Clarify(ctx, specification)
		if err != nil {
			t.Fatalf("Failed to get clarifications: %v", err)
		}

		if len(questions) == 0 {
			t.Error("Expected clarifying questions")
		}

		t.Logf("Got %d clarifying questions", len(questions))
		for i, q := range questions {
			t.Logf("  Q%d [%s]: %s", i+1, q.Category, q.Question)
		}

		// Simulate user answering questions
		answers := make([]common.QAPair, 0)
		for _, q := range questions {
			q.Answer = "Test answer for category: " + q.Category
			now := time.Now()
			q.AnsweredAt = &now
			answers = append(answers, q)
		}

		// Update spec with answers
		err = specManager.UpdateSpecWithAnswers(ctx, specification, answers)
		if err != nil {
			t.Fatalf("Failed to update spec with answers: %v", err)
		}

		// Validate spec
		isValid, issues, err := specManager.ValidateSpec(ctx, specification)
		if err != nil {
			t.Fatalf("Failed to validate spec: %v", err)
		}

		t.Logf("Spec validation: valid=%v, issues=%v", isValid, issues)

		// Save to context
		sessionState := &common.SessionState{
			SessionID:   "test-session-1",
			Messages:    []common.Message{},
			CurrentSpec: specification,
			Context: map[string]interface{}{
				"project": "auth-system",
			},
			Phase:       common.PhaseSpecification,
			LastUpdated: time.Now(),
		}

		err = contextManager.SaveState(ctx, sessionState)
		if err != nil {
			t.Fatalf("Failed to save session state: %v", err)
		}
	})

	t.Run("Phase3_PlanningAndImplementation", func(t *testing.T) {
		// Load session state
		sessionState, err := contextManager.LoadState(ctx, "test-session-1")
		if err != nil {
			t.Fatalf("Failed to load session state: %v", err)
		}

		// Request planning
		planRequest := common.AgentRequest{
			ID:      "req-2",
			Query:   "Create a detailed implementation plan for OAuth2 support",
			Context: sessionState,
			Classification: &common.Classification{
				Intent:     common.IntentPlanning,
				Complexity: common.ComplexityComplex,
				Confidence: 0.95,
			},
		}

		planResponse, err := orchestrator.Execute(ctx, planRequest)
		if err != nil {
			t.Fatalf("Failed to execute planning: %v", err)
		}

		t.Logf("Plan: %s", planResponse.Content)

		// Update session with planning phase
		sessionState.Phase = common.PhasePlanning
		sessionState.Messages = append(sessionState.Messages, common.Message{
			ID:        "msg-plan",
			Role:      "assistant",
			Content:   planResponse.Content,
			Timestamp: time.Now(),
		})
		_ = contextManager.SaveState(ctx, sessionState)

		// Request code implementation
		codeRequest := common.AgentRequest{
			ID:      "req-3",
			Query:   "Implement OAuth2 authorization code flow",
			Context: sessionState,
			Classification: &common.Classification{
				Intent:     common.IntentCoding,
				Complexity: common.ComplexityMedium,
				Confidence: 0.95,
			},
		}

		codeResponse, err := orchestrator.Execute(ctx, codeRequest)
		if err != nil {
			t.Fatalf("Failed to execute coding: %v", err)
		}

		if codeResponse.Content == "" {
			t.Error("Expected code in response")
		}

		t.Logf("Generated code preview: %s...", codeResponse.Content[:min(200, len(codeResponse.Content))])
	})

	t.Run("Phase4_ContextManagementAndRecovery", func(t *testing.T) {
		// Test context window management
		sessionState, _ := contextManager.LoadState(ctx, "test-session-1")

		// Add many messages to test context summarization
		for i := 0; i < 20; i++ {
			sessionState.Messages = append(sessionState.Messages, common.Message{
				ID:        string(rune('a' + i)),
				Role:      "user",
				Content:   "Test message " + string(rune('a'+i)),
				Timestamp: time.Now(),
			})
		}
		_ = contextManager.SaveState(ctx, sessionState)

		// Get optimized context window
		window, err := contextManager.GetContextWindow(ctx, "test-session-1", 8000)
		if err != nil {
			t.Fatalf("Failed to get context window: %v", err)
		}

		if window == nil {
			t.Fatal("Expected context window, got nil")
		}

		// Should have system prompt with spec info
		if window.SystemPrompt == "" {
			t.Error("Expected system prompt")
		}

		t.Logf("Context window: %d messages, system prompt length: %d",
			len(window.Messages), len(window.SystemPrompt))

		// Should fit within token limits
		if window.MaxTokens != 8000 {
			t.Errorf("Expected max tokens 8000, got %d", window.MaxTokens)
		}
	})

	t.Run("Phase5_MultiAgentCoordination", func(t *testing.T) {
		// Test that different requests route to correct agents
		testCases := []struct {
			query          string
			expectedAgent  string
			expectedIntent common.IntentCategory
		}{
			{
				query:          "What is our coding standard for Go?",
				expectedAgent:  "searcher",
				expectedIntent: common.IntentQuestion,
			},
			{
				query:          "Write a function to validate OAuth tokens",
				expectedAgent:  "coder",
				expectedIntent: common.IntentCoding,
			},
			{
				query:          "Design the complete OAuth2 integration architecture",
				expectedAgent:  "planner",
				expectedIntent: common.IntentPlanning,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.query, func(t *testing.T) {
				request := common.AgentRequest{
					ID:    "route-test",
					Query: tc.query,
				}

				// Classify
				classification, err := classifier.Classify(ctx, request)
				if err != nil {
					t.Fatalf("Classification failed: %v", err)
				}

				if classification.Intent != tc.expectedIntent {
					t.Errorf("Expected intent %s, got %s", tc.expectedIntent, classification.Intent)
				}

				// Route
				agent, err := router.Route(ctx, classification, request)
				if err != nil {
					t.Fatalf("Routing failed: %v", err)
				}

				if agent.Type() != tc.expectedAgent {
					t.Errorf("Expected agent type %s, got %s", tc.expectedAgent, agent.Type())
				}
			})
		}
	})
}

// TestConcurrentSessions tests handling multiple concurrent sessions
func TestConcurrentSessions(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	stateStore := ctx_pkg.NewInMemoryStateStore()
	contextManager := ctx_pkg.NewContextManager(stateStore, mockLLM, 8000)

	// Create multiple sessions concurrently
	numSessions := 10
	done := make(chan bool, numSessions)

	for i := 0; i < numSessions; i++ {
		go func(sessionNum int) {
			sessionID := string(rune('a' + sessionNum))

			state := &common.SessionState{
				SessionID: sessionID,
				Messages: []common.Message{
					{
						ID:      "msg-1",
						Role:    "user",
						Content: "Test message",
					},
				},
				Context:     map[string]interface{}{"session": sessionNum},
				Phase:       common.PhaseInitial,
				LastUpdated: time.Now(),
			}

			// Save
			if err := contextManager.SaveState(ctx, state); err != nil {
				t.Errorf("Failed to save state for session %s: %v", sessionID, err)
			}

			// Load
			loaded, err := contextManager.LoadState(ctx, sessionID)
			if err != nil {
				t.Errorf("Failed to load state for session %s: %v", sessionID, err)
			}

			if loaded.SessionID != sessionID {
				t.Errorf("Session ID mismatch: expected %s, got %s", sessionID, loaded.SessionID)
			}

			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < numSessions; i++ {
		<-done
	}

	// Verify all sessions exist
	sessions, err := stateStore.List(ctx)
	if err != nil {
		t.Fatalf("Failed to list sessions: %v", err)
	}

	if len(sessions) < numSessions {
		t.Errorf("Expected at least %d sessions, got %d", numSessions, len(sessions))
	}
}

// TestErrorHandlingAndRecovery tests error scenarios
func TestErrorHandlingAndRecovery(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()

	t.Run("EmptySearchResults", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()
		emptyEngine := search.NewMockEngine("empty", true)
		emptyEngine.SetResults([]*common.Source{}) // No results

		_ = fedSearch.AddEngine(emptyEngine)

		result, err := fedSearch.Search(ctx, "query", common.SearchOptions{})
		if err != nil {
			t.Errorf("Expected no error for empty results, got %v", err)
		}

		if len(result.Sources) != 0 {
			t.Error("Expected empty results")
		}
	})

	t.Run("NoAgentsRegistered", func(t *testing.T) {
		classifier := agents.NewLLMClassifier(mockLLM)
		router := agents.NewAgentRouter(classifier)
		// Don't register any agents

		request := common.AgentRequest{
			ID:    "test",
			Query: "Test query",
		}

		_, err := router.Route(ctx, nil, request)
		if err == nil {
			t.Error("Expected error when no agents registered")
		}
	})

	t.Run("InvalidSpecID", func(t *testing.T) {
		specManager := spec.NewSpecManager(mockLLM)

		_, err := specManager.GetSpec(ctx, "non-existent-id")
		if err == nil {
			t.Error("Expected error for non-existent spec")
		}
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
