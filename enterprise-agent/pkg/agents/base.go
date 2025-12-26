// Package agents implements multi-agent orchestration
// Inspired by AWS Agent Squad and AgenticSeek patterns
package agents

import (
	"context"
	"fmt"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
)

// BaseAgent provides common functionality for all agents
type BaseAgent struct {
	id          string
	agentType   string
	description string
	enabled     bool
	llm         common.LLMProvider
}

// NewBaseAgent creates a new base agent
func NewBaseAgent(id, agentType, description string, enabled bool, llm common.LLMProvider) *BaseAgent {
	return &BaseAgent{
		id:          id,
		agentType:   agentType,
		description: description,
		enabled:     enabled,
		llm:         llm,
	}
}

func (b *BaseAgent) ID() string          { return b.id }
func (b *BaseAgent) Type() string        { return b.agentType }
func (b *BaseAgent) Description() string { return b.description }
func (b *BaseAgent) IsEnabled() bool     { return b.enabled }

// SearchAgent performs search and answers questions using enterprise knowledge
type SearchAgent struct {
	*BaseAgent
	searchEngine common.FederatedSearchEngine
}

// NewSearchAgent creates a new search agent
func NewSearchAgent(id string, llm common.LLMProvider, searchEngine common.FederatedSearchEngine) *SearchAgent {
	return &SearchAgent{
		BaseAgent: NewBaseAgent(
			id,
			"searcher",
			"Answers questions by searching enterprise knowledge sources (Confluence, Jira, GitHub, etc.)",
			true,
			llm,
		),
		searchEngine: searchEngine,
	}
}

func (s *SearchAgent) CanHandle(ctx context.Context, request common.AgentRequest) (bool, float64, error) {
	// Search agent is good for informational queries
	if request.Classification != nil {
		switch request.Classification.Intent {
		case common.IntentQuestion, common.IntentResearch:
			return true, 0.9, nil
		case common.IntentCoding:
			// Can help with coding by finding examples
			return true, 0.6, nil
		default:
			return false, 0.0, nil
		}
	}
	// Default: can handle if it's a question
	return true, 0.5, nil
}

func (s *SearchAgent) Process(ctx context.Context, request common.AgentRequest) (*common.AgentResponse, error) {
	// Search for relevant information
	searchOpts := common.SearchOptions{
		MaxResults: 10,
	}

	// Apply context filters if available
	if request.Context != nil && request.Context.Context != nil {
		if project, ok := request.Context.Context["project"].(string); ok {
			searchOpts.ProjectContext = project
		}
	}

	searchResult, err := s.searchEngine.Search(ctx, request.Query, searchOpts)
	if err != nil {
		return nil, err
	}

	// Build context from search results
	contextDocs := make([]string, 0, len(searchResult.Sources))
	for i, source := range searchResult.Sources {
		doc := fmt.Sprintf("[%d] %s (%s)\n%s\nURL: %s\n",
			i+1, source.Title, source.Type, source.Snippet, source.URL)
		contextDocs = append(contextDocs, doc)
	}

	// Generate answer using LLM with search context
	prompt := s.buildPrompt(request.Query, contextDocs)
	answer, err := s.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   1000,
		Temperature: 0.3,
	})
	if err != nil {
		return nil, err
	}

	return &common.AgentResponse{
		AgentID: s.ID(),
		Content: answer,
		Sources: searchResult.Sources,
		Metadata: map[string]interface{}{
			"search_time_ms": searchResult.TotalTime,
			"sources_count":  len(searchResult.Sources),
		},
	}, nil
}

func (s *SearchAgent) buildPrompt(query string, contextDocs []string) string {
	prompt := fmt.Sprintf(`You are a helpful assistant that answers questions using enterprise knowledge sources.

User Question: %s

Relevant Information:
%s

Please provide a comprehensive answer based on the information above. Cite sources by their numbers [1], [2], etc.
If the information is insufficient, say so and explain what additional information would be helpful.`,
		query, contextDocs)
	return prompt
}

// PlannerAgent decomposes complex tasks into plans
type PlannerAgent struct {
	*BaseAgent
}

// NewPlannerAgent creates a new planner agent
func NewPlannerAgent(id string, llm common.LLMProvider) *PlannerAgent {
	return &PlannerAgent{
		BaseAgent: NewBaseAgent(
			id,
			"planner",
			"Breaks down complex tasks into detailed plans with subtasks",
			true,
			llm,
		),
	}
}

func (p *PlannerAgent) CanHandle(ctx context.Context, request common.AgentRequest) (bool, float64, error) {
	if request.Classification != nil {
		if request.Classification.Complexity == common.ComplexityComplex {
			return true, 0.95, nil
		}
		if request.Classification.Intent == common.IntentPlanning {
			return true, 0.9, nil
		}
	}
	return false, 0.0, nil
}

func (p *PlannerAgent) Process(ctx context.Context, request common.AgentRequest) (*common.AgentResponse, error) {
	// Generate a plan using LLM
	prompt := p.buildPlanningPrompt(request.Query)
	planText, err := p.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   2000,
		Temperature: 0.5,
	})
	if err != nil {
		return nil, err
	}

	return &common.AgentResponse{
		AgentID: p.ID(),
		Content: planText,
		Metadata: map[string]interface{}{
			"type": "plan",
		},
	}, nil
}

func (p *PlannerAgent) buildPlanningPrompt(query string) string {
	return fmt.Sprintf(`You are an expert planning agent. Break down the following task into a detailed, actionable plan.

Task: %s

Provide a plan with:
1. Clear, numbered steps
2. Dependencies between steps
3. Success criteria for each step
4. Estimated complexity

Format your response as a structured plan.`, query)
}

// CoderAgent generates or modifies code
type CoderAgent struct {
	*BaseAgent
}

// NewCoderAgent creates a new coder agent
func NewCoderAgent(id string, llm common.LLMProvider) *CoderAgent {
	return &CoderAgent{
		BaseAgent: NewBaseAgent(
			id,
			"coder",
			"Generates and modifies code based on specifications",
			true,
			llm,
		),
	}
}

func (c *CoderAgent) CanHandle(ctx context.Context, request common.AgentRequest) (bool, float64, error) {
	if request.Classification != nil {
		if request.Classification.Intent == common.IntentCoding {
			return true, 0.95, nil
		}
	}
	return false, 0.0, nil
}

func (c *CoderAgent) Process(ctx context.Context, request common.AgentRequest) (*common.AgentResponse, error) {
	prompt := c.buildCodingPrompt(request.Query, request.Context)
	code, err := c.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   3000,
		Temperature: 0.2,
	})
	if err != nil {
		return nil, err
	}

	return &common.AgentResponse{
		AgentID: c.ID(),
		Content: code,
		Metadata: map[string]interface{}{
			"type": "code",
		},
	}, nil
}

func (c *CoderAgent) buildCodingPrompt(query string, context *common.SessionState) string {
	prompt := fmt.Sprintf(`You are an expert software engineer. Generate code for the following request:

Request: %s

`, query)

	// Add specification context if available
	if context != nil && context.CurrentSpec != nil {
		prompt += fmt.Sprintf(`Specification:
Title: %s
Description: %s

Acceptance Criteria:
`, context.CurrentSpec.Title, context.CurrentSpec.Description)
		for _, criterion := range context.CurrentSpec.AcceptanceCriteria {
			prompt += fmt.Sprintf("- %s\n", criterion)
		}
	}

	prompt += `
Provide clean, well-documented code that follows best practices.`
	return prompt
}

// ClarificationAgent asks clarifying questions
type ClarificationAgent struct {
	*BaseAgent
}

// NewClarificationAgent creates a new clarification agent
func NewClarificationAgent(id string, llm common.LLMProvider) *ClarificationAgent {
	return &ClarificationAgent{
		BaseAgent: NewBaseAgent(
			id,
			"clarifier",
			"Asks clarifying questions to understand requirements better",
			true,
			llm,
		),
	}
}

func (c *ClarificationAgent) CanHandle(ctx context.Context, request common.AgentRequest) (bool, float64, error) {
	if request.Classification != nil {
		if request.Classification.Intent == common.IntentClarification {
			return true, 1.0, nil
		}
		// Also handle if confidence is low
		if request.Classification.Confidence < 0.6 {
			return true, 0.8, nil
		}
	}
	return false, 0.0, nil
}

func (c *ClarificationAgent) Process(ctx context.Context, request common.AgentRequest) (*common.AgentResponse, error) {
	prompt := c.buildClarificationPrompt(request.Query)
	questions, err := c.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   500,
		Temperature: 0.4,
	})
	if err != nil {
		return nil, err
	}

	return &common.AgentResponse{
		AgentID: c.ID(),
		Content: questions,
		Metadata: map[string]interface{}{
			"type": "clarification_questions",
		},
	}, nil
}

func (c *ClarificationAgent) buildClarificationPrompt(query string) string {
	return fmt.Sprintf(`The user has made the following request, but it needs clarification:

Request: %s

Generate 3-5 specific clarifying questions to better understand:
1. The intended outcome
2. Constraints or requirements
3. Edge cases to consider
4. Success criteria

Format as a numbered list of questions.`, query)
}
