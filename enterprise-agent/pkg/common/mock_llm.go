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
	responses map[string]string
	callCount int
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

	// Check for pattern matches
	for pattern, response := range m.responses {
		if strings.Contains(strings.ToLower(prompt), strings.ToLower(pattern)) {
			return response, nil
		}
	}

	// Default responses based on prompt content
	lower := strings.ToLower(prompt)

	// Classification responses
	if strings.Contains(lower, "classify") {
		intent := "question"
		complexity := "simple"

		// Extract the user request from the prompt
		requestStart := strings.Index(lower, "user request:")
		if requestStart >= 0 {
			requestText := lower[requestStart:]

			// Intent detection based on request text
			if strings.Contains(requestText, "implement") ||
			   strings.Contains(requestText, "write") ||
			   strings.Contains(requestText, "code") ||
			   strings.Contains(requestText, "function") {
				intent = "coding"
			} else if strings.Contains(requestText, "plan") ||
					  strings.Contains(requestText, "design") ||
					  strings.Contains(requestText, "create a detailed") {
				intent = "planning"
			} else if strings.Contains(requestText, "what") ||
					  strings.Contains(requestText, "how") ||
					  strings.Contains(requestText, "?") {
				intent = "question"
			} else if strings.Contains(requestText, "research") {
				intent = "research"
			}

			// Complexity detection
			wordCount := len(strings.Fields(requestText))
			hasMultiple := strings.Contains(requestText, "and then") ||
						  strings.Contains(requestText, "also") ||
						  strings.Contains(requestText, "comprehensive")

			if wordCount > 100 || hasMultiple {
				complexity = "complex"
			} else if wordCount > 40 {
				complexity = "medium"
			}
		}

		classification := map[string]interface{}{
			"intent":     intent,
			"complexity": complexity,
			"confidence": 0.9,
			"rationale":  "Classified based on keywords and structure",
		}
		data, _ := json.Marshal(classification)
		return string(data), nil
	}

	// Specification generation
	if strings.Contains(lower, "specification") || strings.Contains(lower, "spec") {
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

Acceptance Criteria:
- Users can successfully register with valid email
- Users can log in with correct credentials
- Invalid credentials show appropriate error messages
- Sessions persist across page refreshes

Edge Cases:
- Duplicate email registration attempts
- SQL injection attempts
- Extremely long passwords`, nil
	}

	// Clarification questions
	if strings.Contains(lower, "clarif") || strings.Contains(lower, "question") {
		category := "general"
		if strings.Contains(lower, "performance") {
			category = "performance"
		} else if strings.Contains(lower, "security") {
			category = "security"
		}

		switch category {
		case "performance":
			return "What is the expected response time for user authentication?\nHow many concurrent users should the system support?", nil
		case "security":
			return "What authentication mechanism should be used (JWT, sessions, etc.)?\nAre there specific compliance requirements (GDPR, HIPAA)?", nil
		default:
			return "What platforms should this support (web, mobile, both)?\nAre there any integration requirements with existing systems?", nil
		}
	}

	// Planning responses
	if strings.Contains(lower, "plan") || strings.Contains(lower, "break down") {
		return `Plan for Implementation:

1. Database Schema Design
   - Create users table
   - Create sessions table
   - Set up migrations
   Dependencies: None
   Complexity: Medium

2. User Registration Endpoint
   - Validate input
   - Hash password
   - Store in database
   Dependencies: Step 1
   Complexity: Medium

3. User Login Endpoint
   - Validate credentials
   - Create session
   - Return token
   Dependencies: Step 1, 2
   Complexity: Medium

4. Session Management
   - Implement session validation middleware
   - Handle token refresh
   - Implement logout
   Dependencies: Step 3
   Complexity: High

5. Testing & Security Audit
   - Unit tests for all endpoints
   - Integration tests
   - Security vulnerability scan
   Dependencies: All previous steps
   Complexity: High`, nil
	}

	// Code generation
	if strings.Contains(lower, "code") || strings.Contains(lower, "implement") {
		return `package auth

import (
    "crypto/bcrypt"
    "errors"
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
}`, nil
	}

	// Search/answer responses
	if strings.Contains(lower, "answer") || strings.Contains(lower, "question") {
		return "Based on the provided documentation, the answer is found in the Enterprise Knowledge Base. The system uses a federated search approach to query multiple data sources including Confluence, Jira, and GitHub. See sources [1] and [2] for more details.", nil
	}

	// Default response
	return fmt.Sprintf("Mock response for prompt: %s", prompt[:min(50, len(prompt))]), nil
}

// CompleteWithMessages generates completion with conversation history
func (m *MockLLMProvider) CompleteWithMessages(ctx context.Context, messages []Message, options LLMOptions) (string, error) {
	// Concatenate messages into a single prompt
	var prompt strings.Builder
	for _, msg := range messages {
		prompt.WriteString(fmt.Sprintf("%s: %s\n", msg.Role, msg.Content))
	}
	return m.Complete(ctx, prompt.String(), options)
}

// Embed generates embeddings for text (mock implementation)
func (m *MockLLMProvider) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	embeddings := make([][]float64, len(texts))
	for i := range texts {
		// Generate mock embeddings (384 dimensions, random-ish values based on text)
		embedding := make([]float64, 384)
		for j := range embedding {
			// Simple hash-based mock embedding
			embedding[j] = float64((len(texts[i])+j)%100) / 100.0
		}
		embeddings[i] = embedding
	}
	return embeddings, nil
}

// EstimateTokens estimates token count for text
func (m *MockLLMProvider) EstimateTokens(ctx context.Context, text string) (int, error) {
	// Rough estimate: ~4 characters per token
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
