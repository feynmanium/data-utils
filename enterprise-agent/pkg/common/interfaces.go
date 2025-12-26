// Package common provides core interfaces for the enterprise agent framework
package common

import (
	"context"
)

// SearchEngine defines the interface for all search engine implementations
// Inspired by Duolingo Metasearch pattern
type SearchEngine interface {
	// Name returns the name of this search engine
	Name() string

	// Type returns the type (confluence, jira, github, etc.)
	Type() string

	// Search performs a search and returns results
	Search(ctx context.Context, query string, options SearchOptions) ([]*Source, error)

	// HealthCheck verifies the engine is accessible
	HealthCheck(ctx context.Context) error

	// IsEnabled returns whether this engine is enabled
	IsEnabled() bool
}

// SearchOptions provides options for search queries
type SearchOptions struct {
	MaxResults int                    `json:"max_results"`
	Offset     int                    `json:"offset"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
	SortBy     string                 `json:"sort_by,omitempty"`
	// Context-aware filtering
	ProjectContext string   `json:"project_context,omitempty"`
	SpaceKeys      []string `json:"space_keys,omitempty"` // For Confluence
	UserContext    string   `json:"user_context,omitempty"`
}

// FederatedSearchEngine combines multiple search engines
type FederatedSearchEngine interface {
	// AddEngine registers a new search engine
	AddEngine(engine SearchEngine) error

	// Search queries all enabled engines and aggregates results
	Search(ctx context.Context, query string, options SearchOptions) (*SearchResult, error)

	// GetEngines returns all registered engines
	GetEngines() []SearchEngine
}

// SemanticSearchEngine provides hybrid semantic + keyword search
// Inspired by Gerev pattern
type SemanticSearchEngine interface {
	SearchEngine

	// Index adds documents to the semantic index
	Index(ctx context.Context, documents []Document) error

	// HybridSearch performs BM25 + vector search with reranking
	HybridSearch(ctx context.Context, query string, options SearchOptions) ([]*Source, error)

	// UpdateIndex incrementally updates the index
	UpdateIndex(ctx context.Context, documents []Document) error
}

// Document represents a document to be indexed
type Document struct {
	ID       string                 `json:"id"`
	Title    string                 `json:"title"`
	Content  string                 `json:"content"`
	Type     string                 `json:"type"`
	URL      string                 `json:"url"`
	Metadata map[string]interface{} `json:"metadata"`
}

// Agent defines the core agent interface
// Inspired by AWS Agent Squad pattern
type Agent interface {
	// ID returns the agent's unique identifier
	ID() string

	// Type returns the agent type (searcher, planner, coder, etc.)
	Type() string

	// Description returns what this agent can do
	Description() string

	// CanHandle determines if this agent can handle the given request
	CanHandle(ctx context.Context, request AgentRequest) (bool, float64, error)

	// Process handles a request and returns a response
	Process(ctx context.Context, request AgentRequest) (*AgentResponse, error)

	// IsEnabled returns whether this agent is enabled
	IsEnabled() bool
}

// AgentRequest represents a request to an agent
type AgentRequest struct {
	ID             string                 `json:"id"`
	Query          string                 `json:"query"`
	Context        *SessionState          `json:"context,omitempty"`
	Classification *Classification        `json:"classification,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// Classifier determines which agent should handle a request
type Classifier interface {
	// Classify analyzes a request and determines intent and complexity
	Classify(ctx context.Context, request AgentRequest) (*Classification, error)
}

// Router routes requests to appropriate agents
type Router interface {
	// Route determines which agent(s) should handle a request
	Route(ctx context.Context, classification *Classification, request AgentRequest) (Agent, error)

	// RegisterAgent adds an agent to the routing pool
	RegisterAgent(agent Agent) error

	// GetAgents returns all registered agents
	GetAgents() []Agent
}

// Orchestrator manages multi-agent workflows
type Orchestrator interface {
	// Execute orchestrates a complex multi-agent workflow
	Execute(ctx context.Context, request AgentRequest) (*AgentResponse, error)

	// ExecutePlan executes a decomposed plan with multiple tasks
	ExecutePlan(ctx context.Context, plan *Plan) ([]*AgentResponse, error)
}

// SpecManager handles specification creation and management
// Inspired by GitHub Spec-Kit and OpenSpec patterns
type SpecManager interface {
	// CreateSpec creates a new specification from a request
	CreateSpec(ctx context.Context, request string) (*Specification, error)

	// Clarify generates clarifying questions for a spec
	Clarify(ctx context.Context, spec *Specification) ([]QAPair, error)

	// UpdateSpecWithAnswers updates spec based on clarification answers
	UpdateSpecWithAnswers(ctx context.Context, spec *Specification, answers []QAPair) error

	// ValidateSpec ensures spec meets coverage requirements
	ValidateSpec(ctx context.Context, spec *Specification) (bool, []string, error)

	// GetSpec retrieves a specification by ID
	GetSpec(ctx context.Context, id string) (*Specification, error)

	// SaveSpec persists a specification
	SaveSpec(ctx context.Context, spec *Specification) error
}

// ProposalManager handles change proposals
type ProposalManager interface {
	// CreateProposal creates a new change proposal
	CreateProposal(ctx context.Context, specID string, changes string) (*Proposal, error)

	// ReviewProposal gets AI feedback on a proposal
	ReviewProposal(ctx context.Context, proposal *Proposal) (string, error)

	// ApproveProposal marks a proposal as approved
	ApproveProposal(ctx context.Context, proposalID string) error

	// ApplyProposal applies an approved proposal to the spec
	ApplyProposal(ctx context.Context, proposalID string) error

	// GetProposal retrieves a proposal by ID
	GetProposal(ctx context.Context, id string) (*Proposal, error)
}

// Planner decomposes complex tasks into plans
// Inspired by MindSearch and AgenticSeek patterns
type Planner interface {
	// CreatePlan decomposes a request into a plan with tasks
	CreatePlan(ctx context.Context, request AgentRequest) (*Plan, error)

	// CreateGraphPlan creates a DAG-based plan for parallel execution
	CreateGraphPlan(ctx context.Context, request AgentRequest) (*Plan, error)

	// ValidatePlan checks if a plan is valid
	ValidatePlan(ctx context.Context, plan *Plan) (bool, []string, error)
}

// ContextManager manages conversation context and state
// Inspired by 12-Factor Agents pattern
type ContextManager interface {
	// SaveState persists session state
	SaveState(ctx context.Context, state *SessionState) error

	// LoadState retrieves session state
	LoadState(ctx context.Context, sessionID string) (*SessionState, error)

	// UpdateContext updates context with new information
	UpdateContext(ctx context.Context, sessionID string, updates map[string]interface{}) error

	// GetContextWindow builds an optimized context window for LLM
	GetContextWindow(ctx context.Context, sessionID string, maxTokens int) (*ContextWindow, error)

	// SummarizeHistory condenses older messages to fit in context
	SummarizeHistory(ctx context.Context, messages []Message, targetTokens int) (string, error)
}

// StateStore provides persistence for session state
type StateStore interface {
	// Save stores a session state
	Save(ctx context.Context, state *SessionState) error

	// Load retrieves a session state
	Load(ctx context.Context, sessionID string) (*SessionState, error)

	// Delete removes a session state
	Delete(ctx context.Context, sessionID string) error

	// List returns all session IDs
	List(ctx context.Context) ([]string, error)
}

// LLMProvider abstracts different LLM APIs
type LLMProvider interface {
	// Complete generates a completion for the given prompt
	Complete(ctx context.Context, prompt string, options LLMOptions) (string, error)

	// CompleteWithMessages generates completion with conversation history
	CompleteWithMessages(ctx context.Context, messages []Message, options LLMOptions) (string, error)

	// Embed generates embeddings for text
	Embed(ctx context.Context, texts []string) ([][]float64, error)

	// EstimateTokens estimates token count for text
	EstimateTokens(ctx context.Context, text string) (int, error)
}

// LLMOptions provides options for LLM calls
type LLMOptions struct {
	Model       string                 `json:"model,omitempty"`
	Temperature float64                `json:"temperature,omitempty"`
	MaxTokens   int                    `json:"max_tokens,omitempty"`
	SystemPrompt string                `json:"system_prompt,omitempty"`
	Functions   []interface{}          `json:"functions,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ErrorHandler handles and potentially recovers from errors
// Inspired by 12-Factor Agents self-healing pattern
type ErrorHandler interface {
	// Handle processes an error and potentially retries
	Handle(ctx context.Context, err error, attempt int, maxAttempts int) (shouldRetry bool, backoff int)

	// Recover attempts to recover from an error
	Recover(ctx context.Context, err error, state *SessionState) error
}

// MetricsCollector collects metrics and telemetry
type MetricsCollector interface {
	// RecordLatency records operation latency
	RecordLatency(operation string, duration int64)

	// RecordError records an error occurrence
	RecordError(operation string, err error)

	// RecordSuccess records a successful operation
	RecordSuccess(operation string)

	// GetMetrics returns current metrics
	GetMetrics() map[string]interface{}
}
