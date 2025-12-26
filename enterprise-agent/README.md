# Enterprise Agent Framework

A production-ready, modular AI agent framework for enterprise software development, implementing patterns from leading AI systems including federated search, multi-agent orchestration, and spec-driven workflows.

## Features

### 🔍 **Federated Enterprise Search** (Phase 1 - P0)
- Unified search across multiple enterprise data sources (Confluence, Jira, GitHub, etc.)
- Parallel query execution with result aggregation and deduplication
- Context-aware filtering by project, space, or user
- Built-in rate limiting and caching
- Inspired by: Duolingo Metasearch, Gerev AI

### 🤖 **Multi-Agent Orchestration** (Phase 2 - P1)
- Intent classification routing with LLM-based or heuristic classifiers
- Specialized agents: Search, Coder, Planner, Clarification
- Automatic complexity detection and agent selection
- Fallback chains for error recovery
- Inspired by: AWS Agent Squad, AgenticSeek

### 📋 **Spec-Driven Workflow** (Phase 1 - P0)
- Automated clarification Q&A across 11+ requirement categories
- Structured specification creation with validation
- Requirements taxonomy coverage (functional, non-functional, edge cases, etc.)
- Proposal-based change management
- Inspired by: GitHub Spec-Kit, OpenSpec

### 💾 **Context Management** (All Phases)
- Persistent session state with file or in-memory storage
- Intelligent context window optimization
- Automatic history summarization for long conversations
- Checkpoint and resume capabilities
- Inspired by: 12-Factor Agents

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Enterprise Agent                        │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  Classifier  │→ │    Router    │→ │ Orchestrator │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                                               │               │
│          ┌────────────────────────────────────┘              │
│          ↓                                                    │
│  ┌──────────────────────────────────────────────────┐       │
│  │              Agent Pool                          │       │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐        │       │
│  │  │ Search   │ │  Coder   │ │ Planner  │ ...    │       │
│  │  │  Agent   │ │  Agent   │ │  Agent   │        │       │
│  │  └──────────┘ └──────────┘ └──────────┘        │       │
│  └──────────────────────────────────────────────────┘       │
│                                                               │
│  ┌──────────────────────────────────────────────────┐       │
│  │        Federated Search Engine                   │       │
│  │  ┌────────────┐ ┌────────────┐ ┌─────────────┐  │       │
│  │  │ Confluence │ │    Jira    │ │   GitHub    │  │       │
│  │  └────────────┘ └────────────┘ └─────────────┘  │       │
│  └──────────────────────────────────────────────────┘       │
│                                                               │
│  ┌──────────────────────────────────────────────────┐       │
│  │         Context & State Management               │       │
│  │  ┌────────────┐ ┌────────────┐                  │       │
│  │  │   Spec     │ │  Session   │                  │       │
│  │  │  Manager   │ │   State    │                  │       │
│  │  └────────────┘ └────────────┘                  │       │
│  └──────────────────────────────────────────────────┘       │
└─────────────────────────────────────────────────────────────┘
```

## Installation

```bash
cd enterprise-agent
go mod init
go mod tidy
go test ./tests/unit/...
go test ./tests/integration/...
```

## Quick Start

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/agents"
    "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
    "github.com/hofstadter-io/data-utils/enterprise-agent/pkg/search"
)

func main() {
    ctx := context.Background()

    // Setup LLM provider (use real provider in production)
    llm := common.NewMockLLMProvider()

    // Setup federated search
    fedSearch := search.NewFederatedSearch()

    // Setup multi-agent system
    classifier := agents.NewLLMClassifier(llm)
    router := agents.NewAgentRouter(classifier)

    // Register agents
    searchAgent := agents.NewSearchAgent("search", llm, fedSearch)
    coderAgent := agents.NewCoderAgent("coder", llm)

    router.RegisterAgent(searchAgent)
    router.RegisterAgent(coderAgent)

    // Create orchestrator
    orchestrator := agents.NewSimpleOrchestrator(router)

    // Process request
    request := common.AgentRequest{
        ID:    "req-1",
        Query: "How does our authentication work?",
    }

    response, _ := orchestrator.Execute(ctx, request)
    fmt.Println(response.Content)
}
```

### Command Line Usage

```bash
# Process a query
go run cmd/main.go -session my-session -query "What is our coding standard?"

# Create a specification
go run cmd/main.go -session my-session -create-spec "Build user authentication system"

# Use custom configuration
go run cmd/main.go -config config.json -query "Search for API docs"
```

### Configuration

Create a `config.json` file:

```json
{
  "search_engines": [
    {
      "type": "confluence",
      "name": "Company Wiki",
      "enabled": true,
      "base_url": "https://wiki.company.com",
      "username": "user@company.com",
      "api_key": "your-api-key"
    },
    {
      "type": "jira",
      "name": "Company Jira",
      "enabled": true,
      "base_url": "https://jira.company.com",
      "username": "user@company.com",
      "api_key": "your-api-key"
    }
  ],
  "agents": [
    {
      "type": "searcher",
      "name": "enterprise-search",
      "description": "Searches company knowledge bases",
      "enabled": true
    },
    {
      "type": "coder",
      "name": "code-generator",
      "description": "Generates code",
      "enabled": true
    },
    {
      "type": "planner",
      "name": "task-planner",
      "description": "Creates implementation plans",
      "enabled": true
    }
  ],
  "llm_provider": "openai",
  "llm_model": "gpt-4",
  "llm_api_key": "your-openai-key",
  "enable_spec_workflow": true,
  "enable_multi_agent": true,
  "max_context_tokens": 8000,
  "log_level": "info"
}
```

## Core Concepts

### 1. Federated Search

Search across multiple enterprise systems simultaneously:

```go
fedSearch := search.NewFederatedSearch()

// Add search engines
confluenceEngine, _ := search.NewConfluenceEngine(config)
jiraEngine, _ := search.NewJiraEngine(config)

fedSearch.AddEngine(confluenceEngine)
fedSearch.AddEngine(jiraEngine)

// Search with context filters
result, _ := fedSearch.Search(ctx, "authentication", common.SearchOptions{
    MaxResults:     10,
    ProjectContext: "auth-service",
})

// Results are deduplicated, sorted by relevance
for _, source := range result.Sources {
    fmt.Printf("%s (%s): %s\n", source.Title, source.Type, source.URL)
}
```

### 2. Agent Classification & Routing

Automatically route requests to the right agent:

```go
classifier := agents.NewLLMClassifier(llm)
router := agents.NewAgentRouter(classifier)

// Register specialized agents
router.RegisterAgent(searchAgent)
router.RegisterAgent(coderAgent)
router.RegisterAgent(plannerAgent)

// Classify request
classification, _ := classifier.Classify(ctx, request)
// Returns: Intent (question/coding/planning), Complexity, Confidence

// Route to best agent
agent, _ := router.Route(ctx, classification, request)
response, _ := agent.Process(ctx, request)
```

### 3. Spec-Driven Workflow

Ensure requirements clarity before coding:

```go
specManager := spec.NewSpecManager(llm)

// Create specification
spec, _ := specManager.CreateSpec(ctx, "Build OAuth2 support")

// Get clarifying questions
questions, _ := specManager.Clarify(ctx, spec)
// Returns questions across categories: performance, security, edge cases, etc.

// User answers questions
answers := []common.QAPair{
    {Question: "...", Answer: "...", Category: "security"},
}

// Update spec with answers
specManager.UpdateSpecWithAnswers(ctx, spec, answers)

// Validate completeness
isValid, issues, _ := specManager.ValidateSpec(ctx, spec)
```

### 4. Context Management

Maintain state across long conversations:

```go
contextManager := ctx_pkg.NewContextManager(store, llm, 8000)

// Save session state
state := &common.SessionState{
    SessionID:   "user-123",
    Messages:    messages,
    CurrentSpec: spec,
    Phase:       common.PhaseSpecification,
}
contextManager.SaveState(ctx, state)

// Load and resume
loaded, _ := contextManager.LoadState(ctx, "user-123")

// Get optimized context window
window, _ := contextManager.GetContextWindow(ctx, "user-123", 8000)
// Automatically summarizes old messages if needed
```

## Testing

### Unit Tests

```bash
# Run all unit tests
go test ./tests/unit/...

# Run specific test suite
go test ./tests/unit/search_test.go -v
go test ./tests/unit/agents_test.go -v
go test ./tests/unit/spec_test.go -v

# Run with coverage
go test ./tests/unit/... -cover
```

### Integration Tests

```bash
# Run end-to-end tests
go test ./tests/integration/... -v

# Run with race detector
go test ./tests/integration/... -race
```

### Benchmarks

```bash
go test ./tests/unit/... -bench=. -benchmem
```

## Design Patterns & Best Practices

### SOLID Principles

- **Single Responsibility**: Each agent has one clear purpose
- **Open/Closed**: Extend via new engines/agents without modifying core
- **Liskov Substitution**: All engines/agents implement common interfaces
- **Interface Segregation**: Focused interfaces (SearchEngine, Agent, etc.)
- **Dependency Inversion**: Depend on abstractions, not concrete types

### Enterprise Patterns

- **Federated Architecture**: Modular, pluggable search engines
- **Strategy Pattern**: Different agents for different intents
- **Chain of Responsibility**: Router → Agent → Fallback
- **State Pattern**: Session phases (initial, clarification, spec, etc.)
- **Template Method**: Base agent with customizable processing

### LLMOps Best Practices

- **Prompt Engineering**: Structured prompts with clear instructions
- **Token Management**: Context window optimization and summarization
- **Error Handling**: Graceful degradation and fallback strategies
- **Observability**: Logging, metrics collection points
- **Cost Optimization**: Caching, appropriate model selection

## Extensibility

### Adding New Search Engines

```go
type CustomEngine struct {
    // Implement common.SearchEngine interface
}

func (e *CustomEngine) Search(ctx context.Context, query string, options common.SearchOptions) ([]*common.Source, error) {
    // Your implementation
}

// Register
fedSearch.AddEngine(&CustomEngine{})
```

### Adding New Agents

```go
type CustomAgent struct {
    *agents.BaseAgent
}

func (a *CustomAgent) CanHandle(ctx context.Context, request common.AgentRequest) (bool, float64, error) {
    // Your logic
}

func (a *CustomAgent) Process(ctx context.Context, request common.AgentRequest) (*common.AgentResponse, error) {
    // Your implementation
}

// Register
router.RegisterAgent(customAgent)
```

## Production Deployment

### Environment Variables

```bash
export EA_LLM_PROVIDER=openai
export EA_LLM_API_KEY=your-key
export EA_CONFLUENCE_URL=https://wiki.company.com
export EA_CONFLUENCE_API_KEY=your-key
export EA_JIRA_URL=https://jira.company.com
export EA_JIRA_API_KEY=your-key
```

### Docker

```dockerfile
FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o enterprise-agent cmd/main.go
CMD ["./enterprise-agent"]
```

### Monitoring

Implement the `MetricsCollector` interface for observability:

```go
type PrometheusCollector struct{}

func (p *PrometheusCollector) RecordLatency(operation string, duration int64) {
    // Prometheus metrics
}
```

## Roadmap

- [x] Phase 1: Federated Search + Spec Workflow (P0)
- [x] Phase 2: Multi-Agent Routing (P1)
- [ ] Phase 3: Hybrid Semantic Search (P1)
- [ ] Phase 4: Graph-Based Query Planning (P2)
- [ ] Phase 5: Self-Healing Error Recovery (P2)
- [ ] Phase 6: Ontology & Knowledge Graph (P3)

## Research Foundation

This framework implements patterns from:

- **Duolingo Metasearch**: Federated search architecture
- **Gerev AI**: Hybrid BM25 + semantic retrieval
- **AWS Agent Squad**: Multi-agent orchestration
- **GitHub Spec-Kit**: Spec-driven development
- **12-Factor Agents**: Context management best practices
- **MindSearch**: Query decomposition and graph planning
- **OpenSpec**: Proposal-based change management

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

See [LICENSE](../../LICENSE) for details.

## Support

For issues and questions, please file a GitHub issue.
