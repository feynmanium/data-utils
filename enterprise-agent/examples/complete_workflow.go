// Package examples demonstrates the complete enterprise agent workflow
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/agents"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	ctx_pkg "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/context"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/search"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/spec"
)

func main() {
	fmt.Println("=== Enterprise Agent Framework - Complete Workflow Demo ===")
	fmt.Println()

	ctx := context.Background()

	// Step 1: Initialize Components
	fmt.Println("Step 1: Initializing components...")
	llm := common.NewMockLLMProvider()

	// Configure federated search with sample enterprise data
	fedSearch := setupFederatedSearch()

	// Setup multi-agent system
	classifier := agents.NewLLMClassifier(llm)
	router := agents.NewAgentRouter(classifier)

	// Register all agents
	searchAgent := agents.NewSearchAgent("search-agent", llm, fedSearch)
	coderAgent := agents.NewCoderAgent("coder-agent", llm)
	plannerAgent := agents.NewPlannerAgent("planner-agent", llm)
	clarificationAgent := agents.NewClarificationAgent("clarification-agent", llm)

	router.RegisterAgent(searchAgent)
	router.RegisterAgent(coderAgent)
	router.RegisterAgent(plannerAgent)
	router.RegisterAgent(clarificationAgent)

	orchestrator := agents.NewSimpleOrchestrator(router)

	// Setup spec manager
	specManager := spec.NewSpecManager(llm)

	// Setup context manager
	stateStore := ctx_pkg.NewInMemoryStateStore()
	contextManager := ctx_pkg.NewContextManager(stateStore, llm, 8000)

	fmt.Println("✓ Components initialized")
	fmt.Println()

	// Step 2: Research Phase - Search Enterprise Knowledge
	fmt.Println("Step 2: Research Phase - Searching enterprise knowledge...")
	researchRequest := common.AgentRequest{
		ID:    "research-1",
		Query: "How does our current authentication system work?",
	}

	researchResponse, err := orchestrator.Execute(ctx, researchRequest)
	if err != nil {
		log.Fatalf("Research failed: %v", err)
	}

	fmt.Printf("✓ Found %d sources\n", len(researchResponse.Sources))
	for i, source := range researchResponse.Sources {
		fmt.Printf("  [%d] %s (%s)\n", i+1, source.Title, source.Type)
	}
	fmt.Printf("\nAnswer: %s\n\n", truncate(researchResponse.Content, 200))

	// Step 3: Specification Phase - Create & Clarify
	fmt.Println("Step 3: Specification Phase - Creating specification...")
	userRequest := "Add OAuth2 support with Google and GitHub providers"

	specification, err := specManager.CreateSpec(ctx, userRequest)
	if err != nil {
		log.Fatalf("Spec creation failed: %v", err)
	}

	fmt.Printf("✓ Created spec: %s\n", specification.Title)
	fmt.Printf("  Description: %s\n", truncate(specification.Description, 150))
	fmt.Printf("  Acceptance Criteria: %d items\n", len(specification.AcceptanceCriteria))
	fmt.Printf("  Functional Requirements: %d items\n\n", len(specification.FunctionalReqs))

	// Get clarifying questions
	fmt.Println("Step 4: Clarification Phase - Generating questions...")
	questions, err := specManager.Clarify(ctx, specification)
	if err != nil {
		log.Fatalf("Clarification failed: %v", err)
	}

	fmt.Printf("✓ Generated %d clarifying questions:\n", len(questions))
	for i, q := range questions {
		fmt.Printf("  [%s] %s\n", q.Category, q.Question)
		if i >= 4 {
			fmt.Printf("  ... and %d more\n", len(questions)-5)
			break
		}
	}

	// Simulate user answering questions
	fmt.Println("\nStep 5: Answering clarification questions...")
	answers := make([]common.QAPair, 0)
	for i, q := range questions {
		if i >= 3 {
			break // Answer first 3 for demo
		}
		q.Answer = fmt.Sprintf("Sample answer for %s: We will use industry best practices", q.Category)
		now := time.Now()
		q.AnsweredAt = &now
		answers = append(answers, q)
	}

	err = specManager.UpdateSpecWithAnswers(ctx, specification, answers)
	if err != nil {
		log.Fatalf("Spec update failed: %v", err)
	}

	fmt.Printf("✓ Updated spec with %d answers\n\n", len(answers))

	// Validate spec
	isValid, issues, err := specManager.ValidateSpec(ctx, specification)
	if err != nil {
		log.Fatalf("Validation failed: %v", err)
	}

	fmt.Printf("Spec validation: %v\n", isValid)
	if !isValid {
		fmt.Printf("Issues found: %v\n", issues)
	}
	fmt.Println()

	// Step 6: Planning Phase - Create Implementation Plan
	fmt.Println("Step 6: Planning Phase - Creating implementation plan...")

	// Save spec to session
	sessionState := &common.SessionState{
		SessionID:   "demo-session",
		Messages:    []common.Message{},
		CurrentSpec: specification,
		Context: map[string]interface{}{
			"project": "auth-system",
		},
		Phase:       common.PhaseSpecification,
		LastUpdated: time.Now(),
	}
	contextManager.SaveState(ctx, sessionState)

	planRequest := common.AgentRequest{
		ID:      "plan-1",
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
		log.Fatalf("Planning failed: %v", err)
	}

	fmt.Printf("✓ Created implementation plan:\n%s\n\n", truncate(planResponse.Content, 400))

	// Step 7: Implementation Phase - Generate Code
	fmt.Println("Step 7: Implementation Phase - Generating code...")
	codeRequest := common.AgentRequest{
		ID:      "code-1",
		Query:   "Implement OAuth2 authorization code flow for Google provider",
		Context: sessionState,
		Classification: &common.Classification{
			Intent:     common.IntentCoding,
			Complexity: common.ComplexityMedium,
			Confidence: 0.95,
		},
	}

	codeResponse, err := orchestrator.Execute(ctx, codeRequest)
	if err != nil {
		log.Fatalf("Code generation failed: %v", err)
	}

	fmt.Printf("✓ Generated code:\n%s\n\n", truncate(codeResponse.Content, 500))

	// Step 8: Context Management - Demonstrate Session Persistence
	fmt.Println("Step 8: Context Management - Session persistence...")

	// Update session
	sessionState.Phase = common.PhaseImplementation
	sessionState.Messages = append(sessionState.Messages,
		common.Message{
			ID:        "msg-plan",
			Role:      "assistant",
			Content:   planResponse.Content,
			Timestamp: time.Now(),
		},
		common.Message{
			ID:        "msg-code",
			Role:      "assistant",
			Content:   codeResponse.Content,
			Timestamp: time.Now(),
		},
	)
	contextManager.SaveState(ctx, sessionState)

	// Get optimized context window
	window, err := contextManager.GetContextWindow(ctx, "demo-session", 8000)
	if err != nil {
		log.Fatalf("Context window failed: %v", err)
	}

	fmt.Printf("✓ Session saved: %d messages\n", len(sessionState.Messages))
	fmt.Printf("  Context window: %d messages, system prompt: %d chars\n",
		len(window.Messages), len(window.SystemPrompt))
	fmt.Printf("  Current phase: %s\n\n", sessionState.Phase)

	// Step 9: Demonstrate Agent Routing
	fmt.Println("Step 9: Agent Routing - Testing different intents...")

	testQueries := []struct {
		query         string
		expectedAgent string
	}{
		{"What are our security best practices?", "searcher"},
		{"Write a function to validate JWT tokens", "coder"},
		{"Plan the database schema migration", "planner"},
	}

	for _, test := range testQueries {
		req := common.AgentRequest{
			ID:    "route-test",
			Query: test.query,
		}

		classification, _ := classifier.Classify(ctx, req)
		agent, _ := router.Route(ctx, classification, req)

		fmt.Printf("  Query: %s\n", truncate(test.query, 50))
		fmt.Printf("  → Routed to: %s (%s intent, %s complexity)\n",
			agent.Type(), classification.Intent, classification.Complexity)
	}

	fmt.Println("\n=== Workflow Complete ===")
	fmt.Println("\nKey Takeaways:")
	fmt.Println("✓ Federated search aggregated results from multiple sources")
	fmt.Println("✓ Spec workflow ensured requirements clarity before coding")
	fmt.Println("✓ Multi-agent system routed tasks to specialized agents")
	fmt.Println("✓ Context management maintained state across workflow phases")
	fmt.Println("✓ All patterns work together seamlessly for enterprise development")
}

func setupFederatedSearch() common.FederatedSearchEngine {
	fedSearch := search.NewFederatedSearch()

	// Mock Confluence with sample data
	confluenceEngine := search.NewMockEngine("confluence", true)
	confluenceEngine.SetResults([]*common.Source{
		{
			Type:    "confluence",
			URL:     "https://wiki.company.com/auth-architecture",
			Title:   "Authentication System Architecture",
			Snippet: "Our authentication system uses JWT tokens with RS256 signing. Tokens expire after 1 hour with refresh tokens valid for 30 days...",
			Score:   95.0,
			Date:    time.Now().Add(-30 * 24 * time.Hour),
			Metadata: map[string]interface{}{
				"space":  "Engineering",
				"labels": []string{"security", "architecture"},
			},
		},
		{
			Type:    "confluence",
			URL:     "https://wiki.company.com/oauth-integration",
			Title:   "OAuth2 Integration Guide",
			Snippet: "Guidelines for integrating OAuth2 providers. We support authorization code flow with PKCE for enhanced security...",
			Score:   90.0,
			Date:    time.Now().Add(-15 * 24 * time.Hour),
			Metadata: map[string]interface{}{
				"space":  "Engineering",
				"labels": []string{"oauth", "security"},
			},
		},
	})

	// Mock Jira with sample issues
	jiraEngine := search.NewMockEngine("jira", true)
	jiraEngine.SetResults([]*common.Source{
		{
			Type:    "jira",
			URL:     "https://jira.company.com/browse/AUTH-456",
			Title:   "[AUTH-456] Add OAuth2 Google Provider",
			Snippet: "As a user, I want to log in with my Google account so that I can quickly access the system without creating a new password",
			Score:   88.0,
			Date:    time.Now().Add(-7 * 24 * time.Hour),
			Metadata: map[string]interface{}{
				"status":   "In Progress",
				"priority": "High",
				"assignee": "eng-team",
			},
		},
	})

	fedSearch.AddEngine(confluenceEngine)
	fedSearch.AddEngine(jiraEngine)

	return fedSearch
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
