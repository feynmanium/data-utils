// Package spec implements specification-driven development workflow
// Inspired by GitHub Spec-Kit and OpenSpec patterns
package spec

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	"github.com/pkg/errors"
)

// specManager implements SpecManager interface
type specManager struct {
	llm        common.LLMProvider
	store      specStore
	categories []string
}

// NewSpecManager creates a new specification manager
func NewSpecManager(llm common.LLMProvider) common.SpecManager {
	return &specManager{
		llm:   llm,
		store: newInMemorySpecStore(),
		categories: []string{
			"functional_requirements",
			"non_functional_requirements",
			"performance",
			"security",
			"edge_cases",
			"error_handling",
			"user_experience",
			"data_requirements",
			"integration_requirements",
			"acceptance_criteria",
			"out_of_scope",
		},
	}
}

// CreateSpec creates a new specification from a request
func (s *specManager) CreateSpec(ctx context.Context, request string) (*common.Specification, error) {
	prompt := s.buildSpecCreationPrompt(request)

	response, err := s.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   2000,
		Temperature: 0.3,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate spec")
	}

	spec := s.parseSpecFromResponse(response, request)
	spec.ID = generateID()
	spec.CreatedAt = time.Now()
	spec.UpdatedAt = time.Now()

	if err := s.store.Save(spec); err != nil {
		return nil, errors.Wrap(err, "failed to save spec")
	}

	return spec, nil
}

// Clarify generates clarifying questions for a spec
func (s *specManager) Clarify(ctx context.Context, spec *common.Specification) ([]common.QAPair, error) {
	// Analyze spec to identify gaps
	gaps := s.identifyGaps(spec)

	questions := make([]common.QAPair, 0)

	// Generate questions for each gap/category
	for category, needsClarification := range gaps {
		if !needsClarification {
			continue
		}

		prompt := s.buildClarificationPrompt(spec, category)
		response, err := s.llm.Complete(ctx, prompt, common.LLMOptions{
			MaxTokens:   300,
			Temperature: 0.4,
		})
		if err != nil {
			// Log but continue with other categories
			continue
		}

		// Parse questions from response
		categoryQuestions := s.parseQuestions(response, category)
		questions = append(questions, categoryQuestions...)
	}

	return questions, nil
}

// UpdateSpecWithAnswers updates spec based on clarification answers
func (s *specManager) UpdateSpecWithAnswers(ctx context.Context, spec *common.Specification, answers []common.QAPair) error {
	// Add answers to clarifications
	spec.Clarifications = append(spec.Clarifications, answers...)

	// Use LLM to incorporate answers into spec sections
	prompt := s.buildUpdatePrompt(spec, answers)
	response, err := s.llm.Complete(ctx, prompt, common.LLMOptions{
		MaxTokens:   1500,
		Temperature: 0.3,
	})
	if err != nil {
		return errors.Wrap(err, "failed to update spec")
	}

	// Parse updated sections from response
	s.updateSpecSections(spec, response, answers)
	spec.UpdatedAt = time.Now()

	return s.store.Save(spec)
}

// ValidateSpec ensures spec meets coverage requirements
func (s *specManager) ValidateSpec(ctx context.Context, spec *common.Specification) (bool, []string, error) {
	issues := make([]string, 0)

	// Check required sections
	if spec.Title == "" {
		issues = append(issues, "Title is required")
	}
	if spec.Description == "" {
		issues = append(issues, "Description is required")
	}
	if len(spec.AcceptanceCriteria) == 0 {
		issues = append(issues, "At least one acceptance criterion is required")
	}

	// Check for common gaps
	gaps := s.identifyGaps(spec)
	for category, hasGap := range gaps {
		if hasGap && s.isCriticalCategory(category) {
			issues = append(issues, fmt.Sprintf("Missing critical information: %s", category))
		}
	}

	return len(issues) == 0, issues, nil
}

// GetSpec retrieves a specification by ID
func (s *specManager) GetSpec(ctx context.Context, id string) (*common.Specification, error) {
	return s.store.Load(id)
}

// SaveSpec persists a specification
func (s *specManager) SaveSpec(ctx context.Context, spec *common.Specification) error {
	spec.UpdatedAt = time.Now()
	return s.store.Save(spec)
}

// Helper methods

func (s *specManager) buildSpecCreationPrompt(request string) string {
	return fmt.Sprintf(`You are an expert business analyst. Create a comprehensive specification for the following request.

User Request: %s

Generate a specification with:

1. Title: A clear, concise title
2. Description: Detailed description of what needs to be built
3. User Stories: 2-3 user stories in the format "As a [role], I want [feature] so that [benefit]"
4. Functional Requirements: List of functional requirements
5. Non-Functional Requirements: Performance, security, scalability, etc.
6. Acceptance Criteria: Specific, testable criteria for completion
7. Edge Cases: Potential edge cases to consider

Format your response clearly with section headers.`, request)
}

func (s *specManager) buildClarificationPrompt(spec *common.Specification, category string) string {
	return fmt.Sprintf(`You are helping clarify a software specification. The current spec is:

Title: %s
Description: %s

The category "%s" needs clarification. Generate 1-2 specific, pointed questions to clarify this aspect.

Format: One question per line, no numbering.`, spec.Title, spec.Description, category)
}

func (s *specManager) buildUpdatePrompt(spec *common.Specification, answers []common.QAPair) string {
	answersText := make([]string, 0, len(answers))
	for _, qa := range answers {
		answersText = append(answersText, fmt.Sprintf("Q: %s\nA: %s\nCategory: %s", qa.Question, qa.Answer, qa.Category))
	}

	return fmt.Sprintf(`Update the following specification based on the clarification answers provided.

Current Spec:
Title: %s
Description: %s

Clarification Answers:
%s

Generate updated sections for the spec, incorporating the new information. Include:
- Updated description (if needed)
- Additional functional requirements
- Additional non-functional requirements
- Updated acceptance criteria
- Any identified edge cases

Format with clear section headers.`, spec.Title, spec.Description, strings.Join(answersText, "\n\n"))
}

func (s *specManager) parseSpecFromResponse(response string, originalRequest string) *common.Specification {
	spec := &common.Specification{
		UserStories:       make([]string, 0),
		AcceptanceCriteria: make([]string, 0),
		FunctionalReqs:    make([]string, 0),
		NonFunctionalReqs: make([]string, 0),
		EdgeCases:         make([]string, 0),
		OutOfScope:        make([]string, 0),
		Clarifications:    make([]common.QAPair, 0),
	}

	// Parse sections from response
	lines := strings.Split(response, "\n")
	currentSection := ""

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Detect section headers
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "title:") {
			spec.Title = strings.TrimSpace(strings.TrimPrefix(line, "Title:"))
			spec.Title = strings.TrimSpace(strings.TrimPrefix(spec.Title, "title:"))
			continue
		}

		if strings.Contains(lower, "description") {
			currentSection = "description"
			continue
		}
		if strings.Contains(lower, "user stor") {
			currentSection = "user_stories"
			continue
		}
		if strings.Contains(lower, "functional req") {
			currentSection = "functional"
			continue
		}
		if strings.Contains(lower, "non-functional") || strings.Contains(lower, "nonfunctional") {
			currentSection = "non_functional"
			continue
		}
		if strings.Contains(lower, "acceptance") {
			currentSection = "acceptance"
			continue
		}
		if strings.Contains(lower, "edge case") {
			currentSection = "edge_cases"
			continue
		}

		// Add content to current section
		switch currentSection {
		case "description":
			if spec.Description == "" {
				spec.Description = line
			} else {
				spec.Description += " " + line
			}
		case "user_stories":
			if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") || strings.Contains(line, "As a") {
				spec.UserStories = append(spec.UserStories, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "*"))
			}
		case "functional":
			if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
				spec.FunctionalReqs = append(spec.FunctionalReqs, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "*"))
			}
		case "non_functional":
			if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
				spec.NonFunctionalReqs = append(spec.NonFunctionalReqs, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "*"))
			}
		case "acceptance":
			if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
				spec.AcceptanceCriteria = append(spec.AcceptanceCriteria, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "*"))
			}
		case "edge_cases":
			if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
				spec.EdgeCases = append(spec.EdgeCases, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "*"))
			}
		}
	}

	// Fallback if parsing failed
	if spec.Title == "" {
		spec.Title = "Specification for: " + originalRequest
	}
	if spec.Description == "" {
		spec.Description = originalRequest
	}

	return spec
}

func (s *specManager) parseQuestions(response string, category string) []common.QAPair {
	questions := make([]common.QAPair, 0)
	lines := strings.Split(response, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Remove common prefixes
		line = strings.TrimPrefix(line, "-")
		line = strings.TrimPrefix(line, "*")
		line = strings.TrimPrefix(line, "?")
		line = strings.TrimSpace(line)

		// Skip section headers
		if strings.Contains(strings.ToLower(line), "question") {
			continue
		}

		if line != "" && strings.Contains(line, "?") {
			questions = append(questions, common.QAPair{
				Question: line,
				Category: category,
				AskedAt:  time.Now(),
			})
		}
	}

	return questions
}

func (s *specManager) updateSpecSections(spec *common.Specification, response string, answers []common.QAPair) {
	// Parse updated sections from LLM response
	lines := strings.Split(response, "\n")
	currentSection := ""

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		lower := strings.ToLower(line)
		if strings.Contains(lower, "functional req") {
			currentSection = "functional"
			continue
		}
		if strings.Contains(lower, "non-functional") {
			currentSection = "non_functional"
			continue
		}
		if strings.Contains(lower, "acceptance") {
			currentSection = "acceptance"
			continue
		}
		if strings.Contains(lower, "edge case") {
			currentSection = "edge_cases"
			continue
		}

		// Add new items to sections
		if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
			item := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "-"), "*"))
			switch currentSection {
			case "functional":
				spec.FunctionalReqs = append(spec.FunctionalReqs, item)
			case "non_functional":
				spec.NonFunctionalReqs = append(spec.NonFunctionalReqs, item)
			case "acceptance":
				spec.AcceptanceCriteria = append(spec.AcceptanceCriteria, item)
			case "edge_cases":
				spec.EdgeCases = append(spec.EdgeCases, item)
			}
		}
	}
}

func (s *specManager) identifyGaps(spec *common.Specification) map[string]bool {
	gaps := make(map[string]bool)

	gaps["functional_requirements"] = len(spec.FunctionalReqs) < 2
	gaps["non_functional_requirements"] = len(spec.NonFunctionalReqs) == 0
	gaps["acceptance_criteria"] = len(spec.AcceptanceCriteria) < 2
	gaps["edge_cases"] = len(spec.EdgeCases) == 0

	// Check if specific NFRs are mentioned
	nfrText := strings.ToLower(strings.Join(spec.NonFunctionalReqs, " "))
	gaps["performance"] = !strings.Contains(nfrText, "performance") && !strings.Contains(nfrText, "latency")
	gaps["security"] = !strings.Contains(nfrText, "security") && !strings.Contains(nfrText, "auth")

	return gaps
}

func (s *specManager) isCriticalCategory(category string) bool {
	critical := map[string]bool{
		"functional_requirements": true,
		"acceptance_criteria":     true,
		"security":                true,
	}
	return critical[category]
}

// Simple in-memory store
type specStore interface {
	Save(spec *common.Specification) error
	Load(id string) (*common.Specification, error)
}

type inMemorySpecStore struct {
	specs map[string]*common.Specification
}

func newInMemorySpecStore() specStore {
	return &inMemorySpecStore{
		specs: make(map[string]*common.Specification),
	}
}

func (s *inMemorySpecStore) Save(spec *common.Specification) error {
	s.specs[spec.ID] = spec
	return nil
}

func (s *inMemorySpecStore) Load(id string) (*common.Specification, error) {
	spec, ok := s.specs[id]
	if !ok {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeNotFound,
			Message: fmt.Sprintf("spec not found: %s", id),
		}
	}
	return spec, nil
}

// Simple ID generator
var idCounter = 0

func generateID() string {
	idCounter++
	return fmt.Sprintf("spec-%d-%d", time.Now().Unix(), idCounter)
}
