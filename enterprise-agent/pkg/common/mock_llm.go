// Package common - Mock LLM provider for testing
package common

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// MockLLMProvider provides a mock LLM for testing
type MockLLMProvider struct {
	responses  map[string]string
	callCount  int
	lastPrompt string
}

// NewMockLLMProvider creates a new mock LLM provider
func NewMockLLMProvider() *MockLLMProvider {
	return &MockLLMProvider{
		responses: make(map[string]string),
	}
}

// SetResponse sets a canned response for a prompt pattern
func (m *MockLLMProvider) SetResponse(pattern string, response string) {
	m.responses[pattern] = response
}

// Complete generates a completion for the given prompt
func (m *MockLLMProvider) Complete(ctx context.Context, prompt string, options LLMOptions) (string, error) {
	m.callCount++
	m.lastPrompt = prompt

	// Check for explicit pattern matches first
	for pattern, response := range m.responses {
		if strings.Contains(strings.ToLower(prompt), strings.ToLower(pattern)) {
			return response, nil
		}
	}

	lower := strings.ToLower(prompt)

	// Classification: extract only the user request line
	if strings.Contains(lower, "classify") && strings.Contains(lower, "user request:") {
		userQuery := extractUserRequest(lower)
		return classifyQuery(userQuery), nil
	}

	// Summarization
	if strings.Contains(lower, "summarize") {
		return "Summary: The conversation covered authentication implementation using JWT tokens. Key decisions include using bcrypt for passwords and 24h token expiry.", nil
	}

	// Specification generation
	if strings.Contains(lower, "create") && (strings.Contains(lower, "specification") || strings.Contains(lower, "spec")) {
		return specResponse(), nil
	}

	// Clarification questions - match the clarify prompt pattern
	if strings.Contains(lower, "needs clarification") || (strings.Contains(lower, "clarify") && strings.Contains(lower, "category")) {
		return clarifyResponse(lower), nil
	}

	// Update spec with answers
	if strings.Contains(lower, "update") && strings.Contains(lower, "clarification answers") {
		return updateSpecResponse(), nil
	}

	// Planning
	if strings.Contains(lower, "break down") || (strings.Contains(lower, "plan") && strings.Contains(lower, "task")) {
		return planResponse(), nil
	}

	// Code generation
	if strings.Contains(lower, "generate code") || strings.Contains(lower, "expert software engineer") {
		return codeResponse(), nil
	}

	// Search/answer with sources
	if strings.Contains(lower, "enterprise knowledge") || strings.Contains(lower, "relevant information") {
		return "Based on the provided documentation [1], our authentication system uses JWT tokens with RS256 signing. Tokens expire after 1 hour with refresh tokens valid for 30 days [2].", nil
	}

	// Default
	return fmt.Sprintf("Mock response for: %s", prompt[:min(80, len(prompt))]), nil
}

// extractUserRequest pulls just the user's query from the classification prompt
func extractUserRequest(lower string) string {
	marker := "user request: "
	start := strings.Index(lower, marker)
	if start < 0 {
		marker = "user request:"
		start = strings.Index(lower, marker)
		if start < 0 {
			return lower
		}
	}
	start += len(marker)

	// Find the end of the user request line
	end := strings.Index(lower[start:], "\n")
	if end < 0 {
		return strings.TrimSpace(lower[start:])
	}
	return strings.TrimSpace(lower[start : start+end])
}

// classifyQuery returns a JSON classification for a user query
func classifyQuery(query string) string {
	intent := "question"
	complexity := "simple"

	// Question detection first: explicit question words at start
	isQuestion := strings.HasPrefix(query, "what ") ||
		strings.HasPrefix(query, "how ") ||
		strings.HasPrefix(query, "why ") ||
		strings.HasPrefix(query, "when ") ||
		strings.HasPrefix(query, "where ") ||
		strings.HasPrefix(query, "which ") ||
		strings.Contains(query, "?")

	// Planning: explicit planning verbs (check before coding since "plan to implement" is planning)
	isPlanning := strings.Contains(query, " plan ") ||
		strings.Contains(query, " plan for") ||
		strings.HasPrefix(query, "plan ") ||
		strings.HasPrefix(query, "design ") ||
		strings.HasPrefix(query, "create a plan") ||
		strings.HasPrefix(query, "create a detailed")

	// Coding: implementation verbs
	isCoding := strings.HasPrefix(query, "implement ") ||
		strings.Contains(query, "write a function") ||
		strings.Contains(query, "write code") ||
		strings.HasPrefix(query, "write a ") ||
		strings.HasPrefix(query, "code ")

	// Intent priority: question > planning > coding > research > debug
	switch {
	case isQuestion:
		intent = "question"
	case isPlanning:
		intent = "planning"
	case isCoding:
		intent = "coding"
	case strings.Contains(query, "research") || strings.Contains(query, "compare"):
		intent = "research"
	case strings.Contains(query, "debug") || strings.Contains(query, "fix "):
		intent = "debug"
	}

	// Complexity detection
	wordCount := len(strings.Fields(query))
	hasMultiple := strings.Contains(query, "and then") ||
		strings.Contains(query, ", then") ||
		strings.Contains(query, "comprehensive") ||
		strings.Contains(query, "also ")

	switch {
	case wordCount > 20 || hasMultiple:
		complexity = "complex"
	case wordCount > 10:
		complexity = "medium"
	}

	data, _ := json.Marshal(map[string]interface{}{
		"intent":     intent,
		"complexity": complexity,
		"confidence": 0.9,
		"rationale":  "Classified based on query keywords",
	})
	return string(data)
}

func specResponse() string {
	return `Title: User Authentication Feature
Description: Implement a secure user authentication system with login and registration capabilities.

Functional Requirements:
- User registration with email and password
- User login with credentials
- Password reset functionality
- Session management

Non-Functional Requirements:
- Passwords must be hashed using bcrypt
- Session tokens should expire after 24 hours
- System should handle 1000 concurrent users
- Security: all endpoints require HTTPS and rate limiting

Acceptance Criteria:
- Users can successfully register with valid email
- Users can log in with correct credentials
- Invalid credentials show appropriate error messages
- Sessions persist across page refreshes

Edge Cases:
- Duplicate email registration attempts
- SQL injection attempts
- Extremely long passwords`
}

func clarifyResponse(lower string) string {
	if strings.Contains(lower, "performance") {
		return "What is the expected response time for authentication requests?\nHow many concurrent users should the system support?"
	}
	if strings.Contains(lower, "security") {
		return "What authentication mechanism should be used (JWT, sessions, etc.)?\nAre there specific compliance requirements (GDPR, HIPAA)?"
	}
	if strings.Contains(lower, "edge") {
		return "What should happen when a user enters an invalid email format?\nHow should the system handle brute force login attempts?"
	}
	if strings.Contains(lower, "acceptance") || strings.Contains(lower, "functional") {
		return "What are the primary functional requirements for this feature?\nWhat does success look like for this feature?"
	}
	return "What platforms should this support (web, mobile, both)?\nAre there any integration requirements with existing systems?"
}

func updateSpecResponse() string {
	return `Updated Sections:

Functional Requirements:
- Support web and mobile platforms
- Integrate with existing identity provider

Non-Functional Requirements:
- Response time under 200ms for auth requests
- Support 10,000 concurrent users
- Security: JWT tokens with refresh rotation

Acceptance Criteria:
- Authentication works on web and mobile
- Performance meets SLA targets

Edge Cases:
- Handle network timeouts gracefully
- Offline mode for mobile clients`
}

func planResponse() string {
	return `Plan for Implementation:

1. Database Schema Design
   - Create users table
   - Create sessions table
   Dependencies: None
   Complexity: Medium

2. User Registration Endpoint
   - Validate input
   - Hash password
   Dependencies: Step 1
   Complexity: Medium

3. User Login Endpoint
   - Validate credentials
   - Create session
   Dependencies: Step 1, 2
   Complexity: Medium

4. Session Management
   - Token refresh
   - Logout
   Dependencies: Step 3
   Complexity: High

5. Testing
   - Unit tests
   - Integration tests
   Dependencies: All previous steps
   Complexity: High`
}

func codeResponse() string {
	return `package auth

import (
    "crypto/bcrypt"
)

// User represents a user in the system
type User struct {
    ID       string
    Email    string
    Password string
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

// CheckPassword verifies a password against a hash
func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}`
}

// CompleteWithMessages generates completion with conversation history
func (m *MockLLMProvider) CompleteWithMessages(ctx context.Context, messages []Message, options LLMOptions) (string, error) {
	var prompt strings.Builder
	for _, msg := range messages {
		prompt.WriteString(fmt.Sprintf("%s: %s\n", msg.Role, msg.Content))
	}
	return m.Complete(ctx, prompt.String(), options)
}

// Embed generates mock embeddings
func (m *MockLLMProvider) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	embeddings := make([][]float64, len(texts))
	for i := range texts {
		embedding := make([]float64, 384)
		for j := range embedding {
			embedding[j] = float64((len(texts[i])+j)%100) / 100.0
		}
		embeddings[i] = embedding
	}
	return embeddings, nil
}

// EstimateTokens estimates token count for text
func (m *MockLLMProvider) EstimateTokens(ctx context.Context, text string) (int, error) {
	return len(text) / 4, nil
}

// GetCallCount returns number of times Complete was called
func (m *MockLLMProvider) GetCallCount() int {
	return m.callCount
}

// GetLastPrompt returns the last prompt received
func (m *MockLLMProvider) GetLastPrompt() string {
	return m.lastPrompt
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
