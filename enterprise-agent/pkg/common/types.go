// Package common provides shared types and utilities for the enterprise agent framework
package common

import (
	"context"
	"time"
)

// Priority levels for patterns and tasks
type Priority string

const (
	PriorityP0 Priority = "P0" // Critical/Foundational
	PriorityP1 Priority = "P1" // High priority
	PriorityP2 Priority = "P2" // Medium priority
	PriorityP3 Priority = "P3" // Low priority/Future
)

// Impact levels for features
type Impact string

const (
	ImpactHigh   Impact = "🔥🔥🔥" // Transformative
	ImpactMedium Impact = "🔥🔥"   // Significant
	ImpactLow    Impact = "🔥"     // Useful
)

// Message represents a conversation message
type Message struct {
	ID        string                 `json:"id"`
	Role      string                 `json:"role"` // user, assistant, system
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// Source represents a data source for search results
type Source struct {
	Type     string                 `json:"type"`      // confluence, jira, github, slack, etc.
	URL      string                 `json:"url"`       // Original URL
	Title    string                 `json:"title"`     // Document/page title
	Snippet  string                 `json:"snippet"`   // Text snippet
	Metadata map[string]interface{} `json:"metadata"`  // Additional metadata
	Score    float64                `json:"score"`     // Relevance score
	Date     time.Time              `json:"date"`      // Last modified date
}

// SearchResult represents aggregated search results
type SearchResult struct {
	Query     string    `json:"query"`
	Sources   []*Source `json:"sources"`
	TotalTime int64     `json:"total_time_ms"`
	Timestamp time.Time `json:"timestamp"`
}

// TaskComplexity indicates how complex a task is
type TaskComplexity string

const (
	ComplexitySimple  TaskComplexity = "simple"   // Single-step task
	ComplexityMedium  TaskComplexity = "medium"   // Multi-step but straightforward
	ComplexityComplex TaskComplexity = "complex"  // Requires planning and decomposition
)

// IntentCategory categorizes user intent
type IntentCategory string

const (
	IntentQuestion      IntentCategory = "question"       // Informational query
	IntentCoding        IntentCategory = "coding"         // Code generation/modification
	IntentPlanning      IntentCategory = "planning"       // Design/planning task
	IntentResearch      IntentCategory = "research"       // Deep research needed
	IntentClarification IntentCategory = "clarification"  // Need more info from user
	IntentDebug         IntentCategory = "debug"          // Debugging task
)

// Classification result from intent analyzer
type Classification struct {
	Intent     IntentCategory `json:"intent"`
	Complexity TaskComplexity `json:"complexity"`
	Confidence float64        `json:"confidence"`
	Rationale  string         `json:"rationale"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// AgentResponse represents a response from an agent
type AgentResponse struct {
	AgentID   string                 `json:"agent_id"`
	Content   string                 `json:"content"`
	Sources   []*Source              `json:"sources,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Error     error                  `json:"error,omitempty"`
}

// Specification represents a requirements spec
type Specification struct {
	ID                  string                 `json:"id"`
	Title               string                 `json:"title"`
	Description         string                 `json:"description"`
	UserStories         []string               `json:"user_stories,omitempty"`
	AcceptanceCriteria  []string               `json:"acceptance_criteria,omitempty"`
	FunctionalReqs      []string               `json:"functional_requirements,omitempty"`
	NonFunctionalReqs   []string               `json:"non_functional_requirements,omitempty"`
	EdgeCases           []string               `json:"edge_cases,omitempty"`
	OutOfScope          []string               `json:"out_of_scope,omitempty"`
	Clarifications      []QAPair               `json:"clarifications,omitempty"`
	Metadata            map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// QAPair represents a question-answer pair for clarifications
type QAPair struct {
	Question  string    `json:"question"`
	Answer    string    `json:"answer,omitempty"`
	Category  string    `json:"category"` // e.g., "performance", "security", "edge_cases"
	AskedAt   time.Time `json:"asked_at"`
	AnsweredAt *time.Time `json:"answered_at,omitempty"`
}

// Proposal represents a change proposal (OpenSpec pattern)
type Proposal struct {
	ID          string                 `json:"id"`
	SpecID      string                 `json:"spec_id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Changes     []string               `json:"changes"`
	Rationale   string                 `json:"rationale"`
	Status      ProposalStatus         `json:"status"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// ProposalStatus represents the status of a proposal
type ProposalStatus string

const (
	ProposalDraft    ProposalStatus = "draft"
	ProposalPending  ProposalStatus = "pending_review"
	ProposalApproved ProposalStatus = "approved"
	ProposalRejected ProposalStatus = "rejected"
	ProposalApplied  ProposalStatus = "applied"
)

// SessionState represents persistent state for long-running sessions
type SessionState struct {
	SessionID     string                 `json:"session_id"`
	Messages      []Message              `json:"messages"`
	CurrentSpec   *Specification         `json:"current_spec,omitempty"`
	CurrentPlan   *Plan                  `json:"current_plan,omitempty"`
	Context       map[string]interface{} `json:"context"`
	Phase         WorkflowPhase          `json:"phase"`
	LastUpdated   time.Time              `json:"last_updated"`
}

// WorkflowPhase represents the current phase in spec-driven workflow
type WorkflowPhase string

const (
	PhaseInitial       WorkflowPhase = "initial"
	PhaseClarification WorkflowPhase = "clarification"
	PhaseSpecification WorkflowPhase = "specification"
	PhasePlanning      WorkflowPhase = "planning"
	PhaseImplementation WorkflowPhase = "implementation"
	PhaseTesting       WorkflowPhase = "testing"
	PhaseComplete      WorkflowPhase = "complete"
)

// Plan represents a decomposed task plan (MindSearch pattern)
type Plan struct {
	ID          string                 `json:"id"`
	Description string                 `json:"description"`
	Tasks       []Task                 `json:"tasks"`
	Dependencies map[string][]string   `json:"dependencies"` // task_id -> [dependent_task_ids]
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

// Task represents a single task in a plan
type Task struct {
	ID          string                 `json:"id"`
	Description string                 `json:"description"`
	Status      TaskStatus             `json:"status"`
	AgentType   string                 `json:"agent_type,omitempty"` // Which agent should handle this
	Result      string                 `json:"result,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
}

// TaskStatus represents task execution status
type TaskStatus string

const (
	TaskPending    TaskStatus = "pending"
	TaskInProgress TaskStatus = "in_progress"
	TaskCompleted  TaskStatus = "completed"
	TaskFailed     TaskStatus = "failed"
	TaskSkipped    TaskStatus = "skipped"
)

// Config represents configuration for the enterprise agent
type Config struct {
	// Search configuration
	SearchEngines []SearchEngineConfig `json:"search_engines"`

	// Agent configuration
	Agents []AgentConfig `json:"agents"`

	// LLM configuration
	LLMProvider   string                 `json:"llm_provider"` // openai, anthropic, etc.
	LLMModel      string                 `json:"llm_model"`
	LLMAPIKey     string                 `json:"llm_api_key"`
	LLMConfig     map[string]interface{} `json:"llm_config,omitempty"`

	// Workflow configuration
	EnableSpecWorkflow   bool `json:"enable_spec_workflow"`
	EnableMultiAgent     bool `json:"enable_multi_agent"`
	EnableSemanticSearch bool `json:"enable_semantic_search"`

	// Context management
	MaxContextTokens int `json:"max_context_tokens"`

	// Misc
	LogLevel string                 `json:"log_level"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SearchEngineConfig configures a single search engine
type SearchEngineConfig struct {
	Type     string                 `json:"type"`     // confluence, jira, github, etc.
	Name     string                 `json:"name"`     // Display name
	Enabled  bool                   `json:"enabled"`
	BaseURL  string                 `json:"base_url"`
	APIKey   string                 `json:"api_key,omitempty"`
	Username string                 `json:"username,omitempty"`
	Password string                 `json:"password,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty"`
}

// AgentConfig configures a single agent
type AgentConfig struct {
	Type        string                 `json:"type"`         // searcher, planner, coder, etc.
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Enabled     bool                   `json:"enabled"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// ContextWindow manages LLM context
type ContextWindow struct {
	SystemPrompt string    `json:"system_prompt"`
	Messages     []Message `json:"messages"`
	MaxTokens    int       `json:"max_tokens"`
}

// Error types
type ErrorType string

const (
	ErrorTypeAPI          ErrorType = "api_error"
	ErrorTypeAuth         ErrorType = "auth_error"
	ErrorTypeRateLimit    ErrorType = "rate_limit"
	ErrorTypeValidation   ErrorType = "validation_error"
	ErrorTypeNotFound     ErrorType = "not_found"
	ErrorTypeInternal     ErrorType = "internal_error"
)

// EnterpriseError represents a structured error
type EnterpriseError struct {
	Type    ErrorType `json:"type"`
	Message string    `json:"message"`
	Detail  string    `json:"detail,omitempty"`
	Cause   error     `json:"-"`
}

func (e *EnterpriseError) Error() string {
	if e.Detail != "" {
		return e.Message + ": " + e.Detail
	}
	return e.Message
}

func (e *EnterpriseError) Unwrap() error {
	return e.Cause
}

// Context helpers
func NewContext() context.Context {
	return context.Background()
}

func NewContextWithTimeout(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}
