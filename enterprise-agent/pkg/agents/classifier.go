// Package agents - Classifier implementation
// Implements intent classification and routing logic
package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
)

// LLMClassifier uses an LLM to classify user intent
type LLMClassifier struct {
	llm common.LLMProvider
}

// NewLLMClassifier creates a new LLM-based classifier
func NewLLMClassifier(llm common.LLMProvider) common.Classifier {
	return &LLMClassifier{
		llm: llm,
	}
}

// Classify analyzes a request and determines intent and complexity
func (c *LLMClassifier) Classify(ctx context.Context, request common.AgentRequest) (*common.Classification, error) {
	prompt := c.buildClassificationPrompt(request)

	response, err := c.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   500,
		Temperature: 0.1, // Low temperature for consistent classification
	})
	if err != nil {
		return nil, err
	}

	// Parse the classification from response
	classification, err := c.parseClassification(response)
	if err != nil {
		// Fall back to heuristic classification
		return c.heuristicClassify(request), nil
	}

	return classification, nil
}

func (c *LLMClassifier) buildClassificationPrompt(request common.AgentRequest) string {
	prompt := fmt.Sprintf(`You are an expert at classifying user requests for an AI assistant system.

User Request: %s

Analyze this request and classify it according to:

1. Intent (one of):
   - question: Informational query that needs an answer
   - coding: Code generation or modification
   - planning: Design or planning task
   - research: Deep research needed across multiple sources
   - clarification: Request is ambiguous and needs clarification
   - debug: Debugging or troubleshooting task

2. Complexity (one of):
   - simple: Single-step task, straightforward
   - medium: Multi-step but straightforward
   - complex: Requires planning and decomposition

3. Confidence: Your confidence in this classification (0.0 to 1.0)

4. Rationale: Brief explanation of why you chose this classification

Respond in this exact JSON format:
{
  "intent": "<intent>",
  "complexity": "<complexity>",
  "confidence": <0.0-1.0>,
  "rationale": "<explanation>"
}`, request.Query)

	// Add context if available
	if request.Context != nil {
		var recentMessages []string
		for i := len(request.Context.Messages) - 3; i < len(request.Context.Messages) && i >= 0; i++ {
			if i < 0 {
				continue
			}
			msg := request.Context.Messages[i]
			recentMessages = append(recentMessages, fmt.Sprintf("%s: %s", msg.Role, msg.Content))
		}
		if len(recentMessages) > 0 {
			prompt += fmt.Sprintf("\n\nRecent conversation context:\n%s", strings.Join(recentMessages, "\n"))
		}
	}

	return prompt
}

func (c *LLMClassifier) parseClassification(response string) (*common.Classification, error) {
	// Extract JSON from response (it might be wrapped in markdown)
	jsonStr := c.extractJSON(response)

	var result struct {
		Intent     string  `json:"intent"`
		Complexity string  `json:"complexity"`
		Confidence float64 `json:"confidence"`
		Rationale  string  `json:"rationale"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, err
	}

	classification := &common.Classification{
		Intent:     common.IntentCategory(result.Intent),
		Complexity: common.TaskComplexity(result.Complexity),
		Confidence: result.Confidence,
		Rationale:  result.Rationale,
	}

	return classification, nil
}

func (c *LLMClassifier) extractJSON(response string) string {
	// Remove markdown code fences if present
	response = strings.TrimSpace(response)
	if strings.HasPrefix(response, "```") {
		lines := strings.Split(response, "\n")
		if len(lines) > 2 {
			// Remove first and last lines (``` markers)
			response = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}
	// Find JSON object
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")
	if start >= 0 && end > start {
		return response[start : end+1]
	}
	return response
}

// heuristicClassify provides fallback classification using simple heuristics
func (c *LLMClassifier) heuristicClassify(request common.AgentRequest) *common.Classification {
	query := strings.ToLower(request.Query)

	// Detect intent
	var intent common.IntentCategory
	var complexity common.TaskComplexity

	// Intent detection
	if strings.Contains(query, "?") ||
		strings.HasPrefix(query, "what") ||
		strings.HasPrefix(query, "how") ||
		strings.HasPrefix(query, "why") ||
		strings.HasPrefix(query, "when") ||
		strings.HasPrefix(query, "where") {
		intent = common.IntentQuestion
	} else if strings.Contains(query, "implement") ||
		strings.Contains(query, "code") ||
		strings.Contains(query, "function") ||
		strings.Contains(query, "write") {
		intent = common.IntentCoding
	} else if strings.Contains(query, "plan") ||
		strings.Contains(query, "design") ||
		strings.Contains(query, "architect") {
		intent = common.IntentPlanning
	} else if strings.Contains(query, "research") ||
		strings.Contains(query, "compare") ||
		strings.Contains(query, "analyze") {
		intent = common.IntentResearch
	} else if strings.Contains(query, "debug") ||
		strings.Contains(query, "fix") ||
		strings.Contains(query, "error") {
		intent = common.IntentDebug
	} else {
		intent = common.IntentQuestion
	}

	// Complexity detection
	wordCount := len(strings.Fields(query))
	hasMultipleParts := strings.Contains(query, "and then") ||
		strings.Contains(query, "also") ||
		strings.Contains(query, "after that")

	if wordCount > 50 || hasMultipleParts {
		complexity = common.ComplexityComplex
	} else if wordCount > 20 {
		complexity = common.ComplexityMedium
	} else {
		complexity = common.ComplexitySimple
	}

	return &common.Classification{
		Intent:     intent,
		Complexity: complexity,
		Confidence: 0.5, // Lower confidence for heuristic
		Rationale:  "Heuristic classification based on keywords",
	}
}

// AgentRouter routes requests to appropriate agents
type AgentRouter struct {
	agents     []common.Agent
	classifier common.Classifier
	fallback   common.Agent
}

// NewAgentRouter creates a new router
func NewAgentRouter(classifier common.Classifier) common.Router {
	return &AgentRouter{
		agents:     make([]common.Agent, 0),
		classifier: classifier,
	}
}

// RegisterAgent adds an agent to the routing pool
func (r *AgentRouter) RegisterAgent(agent common.Agent) error {
	if agent == nil {
		return &common.EnterpriseError{
			Type:    common.ErrorTypeValidation,
			Message: "agent cannot be nil",
		}
	}

	r.agents = append(r.agents, agent)

	// Use first enabled search agent as fallback
	if r.fallback == nil && agent.Type() == "searcher" && agent.IsEnabled() {
		r.fallback = agent
	}

	return nil
}

// GetAgents returns all registered agents
func (r *AgentRouter) GetAgents() []common.Agent {
	agents := make([]common.Agent, len(r.agents))
	copy(agents, r.agents)
	return agents
}

// Route determines which agent should handle a request
func (r *AgentRouter) Route(ctx context.Context, classification *common.Classification, request common.AgentRequest) (common.Agent, error) {
	if len(r.agents) == 0 {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeInternal,
			Message: "no agents registered",
		}
	}

	// Ensure request has classification
	if classification == nil {
		var err error
		classification, err = r.classifier.Classify(ctx, request)
		if err != nil {
			return nil, err
		}
		request.Classification = classification
	}

	// Find best agent
	type agentScore struct {
		agent      common.Agent
		canHandle  bool
		confidence float64
	}

	scores := make([]agentScore, 0, len(r.agents))

	for _, agent := range r.agents {
		if !agent.IsEnabled() {
			continue
		}

		canHandle, confidence, err := agent.CanHandle(ctx, request)
		if err != nil {
			// Log error but continue with other agents
			continue
		}

		if canHandle {
			scores = append(scores, agentScore{
				agent:      agent,
				canHandle:  canHandle,
				confidence: confidence,
			})
		}
	}

	// Sort by confidence (descending)
	if len(scores) == 0 {
		// Use fallback agent
		if r.fallback != nil {
			return r.fallback, nil
		}
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeInternal,
			Message: "no capable agent found for request",
			Detail:  fmt.Sprintf("intent: %s, complexity: %s", classification.Intent, classification.Complexity),
		}
	}

	// Return agent with highest confidence
	bestAgent := scores[0].agent
	bestConfidence := scores[0].confidence
	for _, score := range scores[1:] {
		if score.confidence > bestConfidence {
			bestAgent = score.agent
			bestConfidence = score.confidence
		}
	}

	return bestAgent, nil
}

// SimpleOrchestrator implements basic orchestration
type SimpleOrchestrator struct {
	router common.Router
}

// NewSimpleOrchestrator creates a new orchestrator
func NewSimpleOrchestrator(router common.Router) common.Orchestrator {
	return &SimpleOrchestrator{
		router: router,
	}
}

// Execute orchestrates a request through the agent system
func (o *SimpleOrchestrator) Execute(ctx context.Context, request common.AgentRequest) (*common.AgentResponse, error) {
	// Route to appropriate agent
	agent, err := o.router.Route(ctx, request.Classification, request)
	if err != nil {
		return nil, err
	}

	// Execute with the selected agent
	response, err := agent.Process(ctx, request)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// ExecutePlan executes a multi-step plan
func (o *SimpleOrchestrator) ExecutePlan(ctx context.Context, plan *common.Plan) ([]*common.AgentResponse, error) {
	responses := make([]*common.AgentResponse, 0, len(plan.Tasks))

	// Execute tasks in order (simple sequential execution)
	// TODO: Implement DAG-based parallel execution
	for i := range plan.Tasks {
		task := &plan.Tasks[i]

		// Create request for this task
		request := common.AgentRequest{
			ID:    fmt.Sprintf("%s-task-%d", plan.ID, i),
			Query: task.Description,
		}

		// Route and execute
		agent, err := o.router.Route(ctx, nil, request)
		if err != nil {
			task.Status = common.TaskFailed
			task.Error = err.Error()
			continue
		}

		task.Status = common.TaskInProgress
		response, err := agent.Process(ctx, request)
		if err != nil {
			task.Status = common.TaskFailed
			task.Error = err.Error()
			continue
		}

		task.Status = common.TaskCompleted
		task.Result = response.Content
		responses = append(responses, response)
	}

	return responses, nil
}
