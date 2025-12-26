// Package context implements context and state management
// Inspired by 12-Factor Agents pattern
package context

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	"github.com/pkg/errors"
)

// contextManager implements ContextManager interface
type contextManager struct {
	store      common.StateStore
	llm        common.LLMProvider
	maxTokens  int
	mu         sync.RWMutex
}

// NewContextManager creates a new context manager
func NewContextManager(store common.StateStore, llm common.LLMProvider, maxTokens int) common.ContextManager {
	if maxTokens == 0 {
		maxTokens = 8000 // Default context window
	}
	return &contextManager{
		store:     store,
		llm:       llm,
		maxTokens: maxTokens,
	}
}

// SaveState persists session state
func (cm *contextManager) SaveState(ctx context.Context, state *common.SessionState) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	state.LastUpdated = time.Now()
	return cm.store.Save(ctx, state)
}

// LoadState retrieves session state
func (cm *contextManager) LoadState(ctx context.Context, sessionID string) (*common.SessionState, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	return cm.store.Load(ctx, sessionID)
}

// UpdateContext updates context with new information
func (cm *contextManager) UpdateContext(ctx context.Context, sessionID string, updates map[string]interface{}) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	state, err := cm.store.Load(ctx, sessionID)
	if err != nil {
		return err
	}

	// Merge updates into context
	if state.Context == nil {
		state.Context = make(map[string]interface{})
	}

	for k, v := range updates {
		state.Context[k] = v
	}

	state.LastUpdated = time.Now()
	return cm.store.Save(ctx, state)
}

// GetContextWindow builds an optimized context window for LLM
func (cm *contextManager) GetContextWindow(ctx context.Context, sessionID string, maxTokens int) (*common.ContextWindow, error) {
	state, err := cm.store.Load(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	if maxTokens == 0 {
		maxTokens = cm.maxTokens
	}

	// Build system prompt
	systemPrompt := cm.buildSystemPrompt(state)

	// Estimate system prompt tokens
	systemTokens, _ := cm.llm.EstimateTokens(ctx, systemPrompt)
	availableTokens := maxTokens - systemTokens - 500 // Reserve 500 for response

	// Select messages that fit in context
	messages := cm.selectMessages(state.Messages, availableTokens)

	return &common.ContextWindow{
		SystemPrompt: systemPrompt,
		Messages:     messages,
		MaxTokens:    maxTokens,
	}, nil
}

// SummarizeHistory condenses older messages to fit in context
func (cm *contextManager) SummarizeHistory(ctx context.Context, messages []common.Message, targetTokens int) (string, error) {
	// Build message history text
	var historyText strings.Builder
	for _, msg := range messages {
		historyText.WriteString(fmt.Sprintf("%s: %s\n", msg.Role, msg.Content))
	}

	prompt := fmt.Sprintf(`Summarize the following conversation history into a concise summary (target: ~%d tokens):

%s

Provide a summary that captures:
1. Key decisions made
2. Important context
3. Current state/progress
4. Any outstanding questions

Summary:`, targetTokens/4, historyText.String())

	summary, err := cm.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   targetTokens,
		Temperature: 0.3,
	})
	if err != nil {
		return "", errors.Wrap(err, "failed to summarize history")
	}

	return summary, nil
}

// Helper methods

func (cm *contextManager) buildSystemPrompt(state *common.SessionState) string {
	var prompt strings.Builder

	prompt.WriteString("You are an advanced enterprise AI assistant with access to multiple data sources and specialized capabilities.\n\n")

	// Add spec context if available
	if state.CurrentSpec != nil {
		prompt.WriteString(fmt.Sprintf("Current Specification:\n"))
		prompt.WriteString(fmt.Sprintf("Title: %s\n", state.CurrentSpec.Title))
		prompt.WriteString(fmt.Sprintf("Description: %s\n", state.CurrentSpec.Description))

		if len(state.CurrentSpec.AcceptanceCriteria) > 0 {
			prompt.WriteString("\nAcceptance Criteria:\n")
			for _, criterion := range state.CurrentSpec.AcceptanceCriteria {
				prompt.WriteString(fmt.Sprintf("- %s\n", criterion))
			}
		}
		prompt.WriteString("\n")
	}

	// Add plan context if available
	if state.CurrentPlan != nil {
		prompt.WriteString(fmt.Sprintf("Current Plan: %s\n", state.CurrentPlan.Description))
		prompt.WriteString(fmt.Sprintf("Tasks: %d total, %d completed\n\n",
			len(state.CurrentPlan.Tasks),
			cm.countCompletedTasks(state.CurrentPlan)))
	}

	// Add project context
	if project, ok := state.Context["project"].(string); ok {
		prompt.WriteString(fmt.Sprintf("Project Context: %s\n", project))
	}

	// Add workflow phase
	prompt.WriteString(fmt.Sprintf("Current Phase: %s\n", state.Phase))

	return prompt.String()
}

func (cm *contextManager) selectMessages(messages []common.Message, maxTokens int) []common.Message {
	// Start from most recent and work backwards
	selected := make([]common.Message, 0)
	totalTokens := 0

	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		msgTokens, _ := cm.llm.EstimateTokens(context.Background(), msg.Content)

		if totalTokens+msgTokens > maxTokens {
			// If we can't fit this message, stop
			// TODO: Implement summarization of older messages
			break
		}

		selected = append([]common.Message{msg}, selected...)
		totalTokens += msgTokens
	}

	return selected
}

func (cm *contextManager) countCompletedTasks(plan *common.Plan) int {
	count := 0
	for _, task := range plan.Tasks {
		if task.Status == common.TaskCompleted {
			count++
		}
	}
	return count
}

// FileStateStore implements StateStore using filesystem
type FileStateStore struct {
	baseDir string
	mu      sync.RWMutex
}

// NewFileStateStore creates a file-based state store
func NewFileStateStore(baseDir string) (common.StateStore, error) {
	if baseDir == "" {
		baseDir = ".enterprise-agent-state"
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, errors.Wrap(err, "failed to create state directory")
	}

	return &FileStateStore{
		baseDir: baseDir,
	}, nil
}

// Save stores a session state
func (fs *FileStateStore) Save(ctx context.Context, state *common.SessionState) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	filePath := filepath.Join(fs.baseDir, state.SessionID+".json")

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return errors.Wrap(err, "failed to marshal state")
	}

	if err := ioutil.WriteFile(filePath, data, 0644); err != nil {
		return errors.Wrap(err, "failed to write state file")
	}

	return nil
}

// Load retrieves a session state
func (fs *FileStateStore) Load(ctx context.Context, sessionID string) (*common.SessionState, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	filePath := filepath.Join(fs.baseDir, sessionID+".json")

	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return new state if file doesn't exist
			return &common.SessionState{
				SessionID:   sessionID,
				Messages:    make([]common.Message, 0),
				Context:     make(map[string]interface{}),
				Phase:       common.PhaseInitial,
				LastUpdated: time.Now(),
			}, nil
		}
		return nil, errors.Wrap(err, "failed to read state file")
	}

	var state common.SessionState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal state")
	}

	return &state, nil
}

// Delete removes a session state
func (fs *FileStateStore) Delete(ctx context.Context, sessionID string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	filePath := filepath.Join(fs.baseDir, sessionID+".json")
	return os.Remove(filePath)
}

// List returns all session IDs
func (fs *FileStateStore) List(ctx context.Context) ([]string, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	files, err := ioutil.ReadDir(fs.baseDir)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list state directory")
	}

	sessions := make([]string, 0, len(files))
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			sessionID := strings.TrimSuffix(file.Name(), ".json")
			sessions = append(sessions, sessionID)
		}
	}

	return sessions, nil
}

// InMemoryStateStore implements StateStore in memory
type InMemoryStateStore struct {
	states map[string]*common.SessionState
	mu     sync.RWMutex
}

// NewInMemoryStateStore creates an in-memory state store
func NewInMemoryStateStore() common.StateStore {
	return &InMemoryStateStore{
		states: make(map[string]*common.SessionState),
	}
}

func (ms *InMemoryStateStore) Save(ctx context.Context, state *common.SessionState) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.states[state.SessionID] = state
	return nil
}

func (ms *InMemoryStateStore) Load(ctx context.Context, sessionID string) (*common.SessionState, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	state, ok := ms.states[sessionID]
	if !ok {
		// Return new state
		return &common.SessionState{
			SessionID:   sessionID,
			Messages:    make([]common.Message, 0),
			Context:     make(map[string]interface{}),
			Phase:       common.PhaseInitial,
			LastUpdated: time.Now(),
		}, nil
	}

	return state, nil
}

func (ms *InMemoryStateStore) Delete(ctx context.Context, sessionID string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	delete(ms.states, sessionID)
	return nil
}

func (ms *InMemoryStateStore) List(ctx context.Context) ([]string, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	sessions := make([]string, 0, len(ms.states))
	for id := range ms.states {
		sessions = append(sessions, id)
	}
	return sessions, nil
}
