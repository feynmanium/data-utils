package unit

import (
	"context"
	"strings"
	"testing"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/agents"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/search"
)

func TestLLMClassifier(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	classifier := agents.NewLLMClassifier(mockLLM)

	t.Run("ClassifyQuestionIntent", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-1",
			Query: "What is the authentication system architecture?",
		}

		classification, err := classifier.Classify(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if classification.Intent != common.IntentQuestion {
			t.Errorf("Expected intent 'question', got '%s'", classification.Intent)
		}
	})

	t.Run("ClassifyCodingIntent", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-2",
			Query: "Implement a user authentication function",
		}

		classification, err := classifier.Classify(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if classification.Intent != common.IntentCoding {
			t.Errorf("Expected intent 'coding', got '%s'", classification.Intent)
		}
	})

	t.Run("ClassifyPlanningIntent", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-3",
			Query: "Create a plan for implementing the new feature",
		}

		classification, err := classifier.Classify(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if classification.Intent != common.IntentPlanning {
			t.Errorf("Expected intent 'planning', got '%s'", classification.Intent)
		}
	})

	t.Run("ClassifyComplexity", func(t *testing.T) {
		// Simple request
		simpleReq := common.AgentRequest{
			ID:    "test-4",
			Query: "What is X?",
		}

		simpleClass, _ := classifier.Classify(ctx, simpleReq)
		if simpleClass.Complexity != common.ComplexitySimple {
			t.Errorf("Expected complexity 'simple', got '%s'", simpleClass.Complexity)
		}

		// Complex request
		complexReq := common.AgentRequest{
			ID:    "test-5",
			Query: "Design and implement a comprehensive authentication system with OAuth2, social login, two-factor authentication, and session management, then write tests and documentation",
		}

		complexClass, _ := classifier.Classify(ctx, complexReq)
		if complexClass.Complexity != common.ComplexityComplex {
			t.Errorf("Expected complexity 'complex', got '%s'", complexClass.Complexity)
		}
	})
}

func TestAgentRouter(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	classifier := agents.NewLLMClassifier(mockLLM)
	router := agents.NewAgentRouter(classifier)

	t.Run("RegisterAgent", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()
		searchAgent := agents.NewSearchAgent("search-1", mockLLM, fedSearch)

		err := router.RegisterAgent(searchAgent)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		agentsList := router.GetAgents()
		if len(agentsList) != 1 {
			t.Errorf("Expected 1 agent, got %d", len(agentsList))
		}
	})

	t.Run("RouteToSearchAgent", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()
		searchAgent := agents.NewSearchAgent("search-1", mockLLM, fedSearch)
		_ = router.RegisterAgent(searchAgent)

		classification := &common.Classification{
			Intent:     common.IntentQuestion,
			Complexity: common.ComplexitySimple,
			Confidence: 0.9,
		}

		request := common.AgentRequest{
			ID:    "test-1",
			Query: "What is the system architecture?",
		}

		agent, err := router.Route(ctx, classification, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if agent.Type() != "searcher" {
			t.Errorf("Expected searcher agent, got '%s'", agent.Type())
		}
	})

	t.Run("RouteToCoderAgent", func(t *testing.T) {
		coderAgent := agents.NewCoderAgent("coder-1", mockLLM)
		_ = router.RegisterAgent(coderAgent)

		classification := &common.Classification{
			Intent:     common.IntentCoding,
			Complexity: common.ComplexityMedium,
			Confidence: 0.95,
		}

		request := common.AgentRequest{
			ID:    "test-2",
			Query: "Write a function to hash passwords",
		}

		agent, err := router.Route(ctx, classification, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if agent.Type() != "coder" {
			t.Errorf("Expected coder agent, got '%s'", agent.Type())
		}
	})

	t.Run("RouteToPlannerAgent", func(t *testing.T) {
		plannerAgent := agents.NewPlannerAgent("planner-1", mockLLM)
		_ = router.RegisterAgent(plannerAgent)

		classification := &common.Classification{
			Intent:     common.IntentPlanning,
			Complexity: common.ComplexityComplex,
			Confidence: 0.95,
		}

		request := common.AgentRequest{
			ID:    "test-3",
			Query: "Create a detailed plan for the authentication system",
		}

		agent, err := router.Route(ctx, classification, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if agent.Type() != "planner" {
			t.Errorf("Expected planner agent, got '%s'", agent.Type())
		}
	})
}

func TestSearchAgent(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()

	fedSearch := search.NewFederatedSearch()
	mockEngine := search.NewMockEngine("test-engine", true)
	mockEngine.SetResults([]*common.Source{
		{
			Type:    "confluence",
			URL:     "https://example.com/docs",
			Title:   "Authentication Documentation",
			Snippet: "Our system uses JWT tokens for authentication...",
			Score:   95.0,
		},
	})
	_ = fedSearch.AddEngine(mockEngine)

	searchAgent := agents.NewSearchAgent("search-1", mockLLM, fedSearch)

	t.Run("Process", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-1",
			Query: "How does authentication work?",
		}

		response, err := searchAgent.Process(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if response.AgentID != "search-1" {
			t.Errorf("Expected agent ID 'search-1', got '%s'", response.AgentID)
		}

		if len(response.Sources) == 0 {
			t.Error("Expected sources in response")
		}

		if response.Content == "" {
			t.Error("Expected content in response")
		}
	})

	t.Run("CanHandle", func(t *testing.T) {
		questionReq := common.AgentRequest{
			ID:    "test-2",
			Query: "What is X?",
			Classification: &common.Classification{
				Intent: common.IntentQuestion,
			},
		}

		canHandle, confidence, err := searchAgent.CanHandle(ctx, questionReq)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if !canHandle {
			t.Error("Expected search agent to handle question intent")
		}

		if confidence < 0.8 {
			t.Errorf("Expected high confidence, got %f", confidence)
		}
	})
}

func TestCoderAgent(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	coderAgent := agents.NewCoderAgent("coder-1", mockLLM)

	t.Run("Process", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-1",
			Query: "Write a function to validate email addresses",
		}

		response, err := coderAgent.Process(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if response.Content == "" {
			t.Error("Expected code in response")
		}

		// Check if response looks like code
		if !strings.Contains(response.Content, "func") && !strings.Contains(response.Content, "package") {
			t.Error("Response doesn't appear to contain code")
		}
	})

	t.Run("CanHandle", func(t *testing.T) {
		codingReq := common.AgentRequest{
			ID:    "test-2",
			Query: "Implement authentication",
			Classification: &common.Classification{
				Intent: common.IntentCoding,
			},
		}

		canHandle, confidence, err := coderAgent.CanHandle(ctx, codingReq)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if !canHandle {
			t.Error("Expected coder agent to handle coding intent")
		}

		if confidence < 0.9 {
			t.Errorf("Expected very high confidence, got %f", confidence)
		}
	})
}

func TestPlannerAgent(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	plannerAgent := agents.NewPlannerAgent("planner-1", mockLLM)

	t.Run("Process", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-1",
			Query: "Plan the implementation of a user management system",
		}

		response, err := plannerAgent.Process(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if response.Content == "" {
			t.Error("Expected plan in response")
		}

		// Check if response looks like a plan
		content := strings.ToLower(response.Content)
		if !strings.Contains(content, "step") && !strings.Contains(content, "plan") {
			t.Error("Response doesn't appear to contain a plan")
		}
	})

	t.Run("CanHandleComplexTask", func(t *testing.T) {
		complexReq := common.AgentRequest{
			ID:    "test-2",
			Query: "Design comprehensive system",
			Classification: &common.Classification{
				Complexity: common.ComplexityComplex,
			},
		}

		canHandle, confidence, err := plannerAgent.CanHandle(ctx, complexReq)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if !canHandle {
			t.Error("Expected planner to handle complex tasks")
		}

		if confidence < 0.9 {
			t.Errorf("Expected high confidence for complex task, got %f", confidence)
		}
	})
}

func TestSimpleOrchestrator(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	classifier := agents.NewLLMClassifier(mockLLM)
	router := agents.NewAgentRouter(classifier)

	// Register agents
	fedSearch := search.NewFederatedSearch()
	searchAgent := agents.NewSearchAgent("search-1", mockLLM, fedSearch)
	coderAgent := agents.NewCoderAgent("coder-1", mockLLM)
	plannerAgent := agents.NewPlannerAgent("planner-1", mockLLM)

	_ = router.RegisterAgent(searchAgent)
	_ = router.RegisterAgent(coderAgent)
	_ = router.RegisterAgent(plannerAgent)

	orchestrator := agents.NewSimpleOrchestrator(router)

	t.Run("ExecuteQuestionRequest", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-1",
			Query: "What is the system architecture?",
		}

		response, err := orchestrator.Execute(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if response == nil {
			t.Error("Expected response, got nil")
		}

		if response.Content == "" {
			t.Error("Expected content in response")
		}
	})

	t.Run("ExecuteCodingRequest", func(t *testing.T) {
		request := common.AgentRequest{
			ID:    "test-2",
			Query: "Write a function to validate passwords",
		}

		response, err := orchestrator.Execute(ctx, request)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if response == nil {
			t.Error("Expected response, got nil")
		}
	})
}

func BenchmarkClassifier(b *testing.B) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	classifier := agents.NewLLMClassifier(mockLLM)

	request := common.AgentRequest{
		ID:    "bench-1",
		Query: "Implement a comprehensive authentication system",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = classifier.Classify(ctx, request)
	}
}
