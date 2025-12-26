// Package main provides the main entry point for the enterprise agent framework
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/agents"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	ctx_pkg "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/context"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/search"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/spec"
)

// EnterpriseAgent is the main application struct
type EnterpriseAgent struct {
	config          *common.Config
	llm             common.LLMProvider
	searchEngine    common.FederatedSearchEngine
	classifier      common.Classifier
	router          common.Router
	orchestrator    common.Orchestrator
	specManager     common.SpecManager
	contextManager  common.ContextManager
}

// NewEnterpriseAgent creates a new enterprise agent instance
func NewEnterpriseAgent(config *common.Config) (*EnterpriseAgent, error) {
	// Initialize LLM provider (using mock for this example)
	// In production, this would be OpenAI, Anthropic, etc.
	llm := common.NewMockLLMProvider()

	// Initialize federated search
	fedSearch := search.NewFederatedSearch()

	// Add configured search engines
	for _, engineConfig := range config.SearchEngines {
		if !engineConfig.Enabled {
			continue
		}

		var engine common.SearchEngine
		var err error

		switch engineConfig.Type {
		case "confluence":
			engine, err = search.NewConfluenceEngine(engineConfig)
		case "jira":
			engine, err = search.NewJiraEngine(engineConfig)
		case "mock":
			// For testing
			mockEngine := search.NewMockEngine(engineConfig.Name, true)
			engine = mockEngine
		default:
			log.Printf("Unknown search engine type: %s", engineConfig.Type)
			continue
		}

		if err != nil {
			log.Printf("Failed to create %s engine: %v", engineConfig.Type, err)
			continue
		}

		if err := fedSearch.AddEngine(engine); err != nil {
			log.Printf("Failed to add %s engine: %v", engineConfig.Type, err)
			continue
		}

		log.Printf("Added search engine: %s (%s)", engine.Name(), engine.Type())
	}

	// Initialize agents
	classifier := agents.NewLLMClassifier(llm)
	router := agents.NewAgentRouter(classifier)

	// Register configured agents
	for _, agentConfig := range config.Agents {
		if !agentConfig.Enabled {
			continue
		}

		var agent common.Agent

		switch agentConfig.Type {
		case "searcher":
			agent = agents.NewSearchAgent(agentConfig.Name, llm, fedSearch)
		case "coder":
			agent = agents.NewCoderAgent(agentConfig.Name, llm)
		case "planner":
			agent = agents.NewPlannerAgent(agentConfig.Name, llm)
		case "clarifier":
			agent = agents.NewClarificationAgent(agentConfig.Name, llm)
		default:
			log.Printf("Unknown agent type: %s", agentConfig.Type)
			continue
		}

		if err := router.RegisterAgent(agent); err != nil {
			log.Printf("Failed to register agent %s: %v", agentConfig.Name, err)
			continue
		}

		log.Printf("Registered agent: %s (%s)", agent.ID(), agent.Type())
	}

	orchestrator := agents.NewSimpleOrchestrator(router)

	// Initialize spec manager
	specManager := spec.NewSpecManager(llm)

	// Initialize context manager
	var stateStore common.StateStore
	var err error
	stateStore, err = ctx_pkg.NewFileStateStore(".enterprise-agent-state")
	if err != nil {
		log.Printf("Failed to create file store, using in-memory: %v", err)
		stateStore = ctx_pkg.NewInMemoryStateStore()
	}

	contextManager := ctx_pkg.NewContextManager(stateStore, llm, config.MaxContextTokens)

	return &EnterpriseAgent{
		config:         config,
		llm:            llm,
		searchEngine:   fedSearch,
		classifier:     classifier,
		router:         router,
		orchestrator:   orchestrator,
		specManager:    specManager,
		contextManager: contextManager,
	}, nil
}

// ProcessRequest processes a user request through the enterprise agent system
func (ea *EnterpriseAgent) ProcessRequest(ctx context.Context, sessionID string, query string) (*common.AgentResponse, error) {
	start := time.Now()

	log.Printf("[%s] Processing request: %s", sessionID, query)

	// Load or create session state
	sessionState, err := ea.contextManager.LoadState(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load session state: %w", err)
	}

	// Add user message to history
	userMsg := common.Message{
		ID:        fmt.Sprintf("msg-%d", len(sessionState.Messages)),
		Role:      "user",
		Content:   query,
		Timestamp: time.Now(),
	}
	sessionState.Messages = append(sessionState.Messages, userMsg)

	// Create agent request
	request := common.AgentRequest{
		ID:      fmt.Sprintf("req-%d", time.Now().Unix()),
		Query:   query,
		Context: sessionState,
	}

	// Execute through orchestrator
	response, err := ea.orchestrator.Execute(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("orchestrator failed: %w", err)
	}

	// Add assistant message to history
	assistantMsg := common.Message{
		ID:        fmt.Sprintf("msg-%d", len(sessionState.Messages)),
		Role:      "assistant",
		Content:   response.Content,
		Metadata:  response.Metadata,
		Timestamp: time.Now(),
	}
	sessionState.Messages = append(sessionState.Messages, assistantMsg)

	// Update session state
	sessionState.LastUpdated = time.Now()
	if err := ea.contextManager.SaveState(ctx, sessionState); err != nil {
		log.Printf("Warning: Failed to save session state: %v", err)
	}

	duration := time.Since(start)
	log.Printf("[%s] Request completed in %v", sessionID, duration)

	return response, nil
}

// CreateSpecification creates a new specification from a request
func (ea *EnterpriseAgent) CreateSpecification(ctx context.Context, sessionID string, request string) (*common.Specification, error) {
	log.Printf("[%s] Creating specification for: %s", sessionID, request)

	// Create spec
	specification, err := ea.specManager.CreateSpec(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to create spec: %w", err)
	}

	// Get clarifying questions
	questions, err := ea.specManager.Clarify(ctx, specification)
	if err != nil {
		log.Printf("Warning: Failed to generate clarifications: %v", err)
	} else {
		log.Printf("Generated %d clarifying questions", len(questions))
	}

	// Update session with spec
	sessionState, err := ea.contextManager.LoadState(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	sessionState.CurrentSpec = specification
	sessionState.Phase = common.PhaseSpecification
	sessionState.LastUpdated = time.Now()

	if err := ea.contextManager.SaveState(ctx, sessionState); err != nil {
		log.Printf("Warning: Failed to save session state: %v", err)
	}

	return specification, nil
}

// LoadDefaultConfig loads a default configuration
func LoadDefaultConfig() *common.Config {
	return &common.Config{
		SearchEngines: []common.SearchEngineConfig{
			{
				Type:    "mock",
				Name:    "test-search",
				Enabled: true,
			},
		},
		Agents: []common.AgentConfig{
			{
				Type:        "searcher",
				Name:        "search-agent",
				Description: "Searches enterprise knowledge bases",
				Enabled:     true,
			},
			{
				Type:        "coder",
				Name:        "code-agent",
				Description: "Generates and modifies code",
				Enabled:     true,
			},
			{
				Type:        "planner",
				Name:        "plan-agent",
				Description: "Creates implementation plans",
				Enabled:     true,
			},
			{
				Type:        "clarifier",
				Name:        "clarify-agent",
				Description: "Asks clarifying questions",
				Enabled:     true,
			},
		},
		LLMProvider:          "mock",
		LLMModel:             "mock-model",
		EnableSpecWorkflow:   true,
		EnableMultiAgent:     true,
		EnableSemanticSearch: false,
		MaxContextTokens:     8000,
		LogLevel:             "info",
	}
}

// LoadConfigFromFile loads configuration from a JSON file
func LoadConfigFromFile(path string) (*common.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config common.Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func main() {
	// Parse command line flags
	configPath := flag.String("config", "", "Path to configuration file")
	sessionID := flag.String("session", "default", "Session ID")
	query := flag.String("query", "", "Query to process")
	createSpec := flag.String("create-spec", "", "Create specification for request")
	flag.Parse()

	// Load configuration
	var config *common.Config
	var err error

	if *configPath != "" {
		config, err = LoadConfigFromFile(*configPath)
		if err != nil {
			log.Fatalf("Failed to load config from %s: %v", *configPath, err)
		}
	} else {
		config = LoadDefaultConfig()
	}

	// Create enterprise agent
	agent, err := NewEnterpriseAgent(config)
	if err != nil {
		log.Fatalf("Failed to create enterprise agent: %v", err)
	}

	ctx := context.Background()

	// Process request
	if *createSpec != "" {
		// Create specification
		specification, err := agent.CreateSpecification(ctx, *sessionID, *createSpec)
		if err != nil {
			log.Fatalf("Failed to create specification: %v", err)
		}

		// Output spec as JSON
		specJSON, _ := json.MarshalIndent(specification, "", "  ")
		fmt.Println("Created Specification:")
		fmt.Println(string(specJSON))

	} else if *query != "" {
		// Process query
		response, err := agent.ProcessRequest(ctx, *sessionID, *query)
		if err != nil {
			log.Fatalf("Failed to process request: %v", err)
		}

		// Output response
		fmt.Println("\n=== Response ===")
		fmt.Println(response.Content)

		if len(response.Sources) > 0 {
			fmt.Println("\n=== Sources ===")
			for i, source := range response.Sources {
				fmt.Printf("[%d] %s (%s)\n    %s\n    URL: %s\n",
					i+1, source.Title, source.Type, source.Snippet, source.URL)
			}
		}

	} else {
		// Interactive mode
		fmt.Println("Enterprise Agent Framework")
		fmt.Println("==========================")
		fmt.Println("Commands:")
		fmt.Println("  query <text>     - Process a query")
		fmt.Println("  spec <text>      - Create a specification")
		fmt.Println("  exit            - Exit")
		fmt.Println()

		// Simple interactive loop (in production, use a proper CLI framework)
		for {
			fmt.Print("> ")
			var cmd, text string
			fmt.Scan(&cmd)

			switch cmd {
			case "query":
				fmt.Scanln(&text)
				response, err := agent.ProcessRequest(ctx, *sessionID, text)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
				fmt.Println(response.Content)

			case "spec":
				fmt.Scanln(&text)
				spec, err := agent.CreateSpecification(ctx, *sessionID, text)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
				fmt.Printf("Created spec: %s\n", spec.Title)

			case "exit":
				return

			default:
				fmt.Println("Unknown command")
			}
		}
	}
}
