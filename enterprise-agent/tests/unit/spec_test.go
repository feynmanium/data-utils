package unit

import (
	"context"
	"testing"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/spec"
)

func TestSpecManager(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	specMgr := spec.NewSpecManager(mockLLM)

	t.Run("CreateSpec", func(t *testing.T) {
		request := "Create a user authentication system with login and registration"

		specification, err := specMgr.CreateSpec(ctx, request)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if specification == nil {
			t.Fatal("Expected specification, got nil")
		}
		if specification.ID == "" {
			t.Error("Expected spec to have an ID")
		}
		if specification.Title == "" {
			t.Error("Expected spec to have a title")
		}
		if specification.Description == "" {
			t.Error("Expected spec to have a description")
		}
		if len(specification.FunctionalReqs) == 0 {
			t.Error("Expected functional requirements")
		}
		if len(specification.AcceptanceCriteria) == 0 {
			t.Error("Expected acceptance criteria")
		}
	})

	t.Run("Clarify", func(t *testing.T) {
		specification := &common.Specification{
			ID:                 "test-spec-1",
			Title:              "User Authentication",
			Description:        "Implement user authentication",
			FunctionalReqs:     []string{},
			NonFunctionalReqs:  []string{},
			AcceptanceCriteria: []string{},
			EdgeCases:          []string{},
		}

		questions, err := specMgr.Clarify(ctx, specification)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if len(questions) == 0 {
			t.Fatal("Expected clarifying questions, got none")
		}

		for _, qa := range questions {
			if qa.Question == "" {
				t.Error("Expected question text")
			}
			if qa.Category == "" {
				t.Error("Expected category")
			}
		}
	})

	t.Run("UpdateSpecWithAnswers", func(t *testing.T) {
		specification := &common.Specification{
			ID:          "test-spec-2",
			Title:       "User Authentication",
			Description: "Implement user authentication",
			FunctionalReqs: []string{
				"User registration",
			},
			NonFunctionalReqs:  []string{},
			AcceptanceCriteria: []string{"Users can register"},
		}

		answers := []common.QAPair{
			{
				Question: "What is the expected response time?",
				Answer:   "Less than 200ms for authentication requests",
				Category: "performance",
			},
			{
				Question: "What authentication method should be used?",
				Answer:   "JWT tokens with refresh tokens",
				Category: "security",
			},
		}

		err := specMgr.UpdateSpecWithAnswers(ctx, specification, answers)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if len(specification.Clarifications) != len(answers) {
			t.Errorf("Expected %d clarifications, got %d", len(answers), len(specification.Clarifications))
		}
	})

	t.Run("ValidateSpec_Valid", func(t *testing.T) {
		validSpec := &common.Specification{
			ID:          "valid-spec",
			Title:       "Valid Spec",
			Description: "This is a valid specification",
			AcceptanceCriteria: []string{
				"Criterion 1",
				"Criterion 2",
			},
			FunctionalReqs: []string{
				"Requirement 1",
				"Requirement 2",
			},
			NonFunctionalReqs: []string{
				"Security: all API endpoints require authentication",
				"Performance: latency under 200ms",
			},
		}

		isValid, issues, err := specMgr.ValidateSpec(ctx, validSpec)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if !isValid {
			t.Errorf("Expected spec to be valid, got issues: %v", issues)
		}
	})

	t.Run("ValidateSpec_MissingTitle", func(t *testing.T) {
		invalidSpec := &common.Specification{
			ID:          "invalid-spec",
			Title:       "",
			Description: "Has description",
			AcceptanceCriteria: []string{
				"Criterion 1",
			},
		}

		isValid, issues, err := specMgr.ValidateSpec(ctx, invalidSpec)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if isValid {
			t.Error("Expected spec to be invalid")
		}
		if len(issues) == 0 {
			t.Error("Expected validation issues")
		}
	})

	t.Run("ValidateSpec_MissingAcceptanceCriteria", func(t *testing.T) {
		invalidSpec := &common.Specification{
			ID:                 "invalid-spec-2",
			Title:              "Invalid Spec",
			Description:        "Missing acceptance criteria",
			AcceptanceCriteria: []string{},
		}

		isValid, _, _ := specMgr.ValidateSpec(ctx, invalidSpec)
		if isValid {
			t.Error("Expected spec to be invalid without acceptance criteria")
		}
	})

	t.Run("SaveAndGetSpec", func(t *testing.T) {
		specification := &common.Specification{
			ID:          "save-test-1",
			Title:       "Test Spec",
			Description: "Test specification for save/get",
			AcceptanceCriteria: []string{
				"Test criterion",
			},
		}

		err := specMgr.SaveSpec(ctx, specification)
		if err != nil {
			t.Fatalf("Expected no error saving spec, got %v", err)
		}

		retrieved, err := specMgr.GetSpec(ctx, "save-test-1")
		if err != nil {
			t.Fatalf("Expected no error getting spec, got %v", err)
		}
		if retrieved.ID != specification.ID {
			t.Errorf("Expected ID '%s', got '%s'", specification.ID, retrieved.ID)
		}
		if retrieved.Title != specification.Title {
			t.Errorf("Expected title '%s', got '%s'", specification.Title, retrieved.Title)
		}
	})

	t.Run("GetNonExistentSpec", func(t *testing.T) {
		_, err := specMgr.GetSpec(ctx, "non-existent-spec")
		if err == nil {
			t.Error("Expected error for non-existent spec, got nil")
		}
	})
}

func TestSpecWorkflow(t *testing.T) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	specMgr := spec.NewSpecManager(mockLLM)

	t.Run("EndToEndWorkflow", func(t *testing.T) {
		// Step 1: Create initial spec
		specification, err := specMgr.CreateSpec(ctx, "Build a REST API for user management")
		if err != nil {
			t.Fatalf("Failed to create spec: %v", err)
		}

		t.Logf("Created spec: %s (FRs: %d, NFRs: %d, ACs: %d)",
			specification.Title,
			len(specification.FunctionalReqs),
			len(specification.NonFunctionalReqs),
			len(specification.AcceptanceCriteria))

		// Step 2: Get clarifying questions (spec from CreateSpec has content,
		// so fewer gaps; that's OK, some gaps will still exist)
		questions, err := specMgr.Clarify(ctx, specification)
		if err != nil {
			t.Fatalf("Failed to get clarifications: %v", err)
		}

		t.Logf("Got %d clarifying questions", len(questions))

		// Step 3: Answer questions (even if 0, workflow should still work)
		answers := make([]common.QAPair, 0)
		for _, q := range questions {
			q.Answer = "Test answer for " + q.Category
			answers = append(answers, q)
		}

		// Step 4: Update spec with answers
		if len(answers) > 0 {
			err = specMgr.UpdateSpecWithAnswers(ctx, specification, answers)
			if err != nil {
				t.Fatalf("Failed to update spec with answers: %v", err)
			}
		}

		// Step 5: Validate
		isValid, issues, err := specMgr.ValidateSpec(ctx, specification)
		if err != nil {
			t.Fatalf("Failed to validate spec: %v", err)
		}

		t.Logf("Spec validation: valid=%v, issues=%v", isValid, issues)

		// Step 6: Save spec
		err = specMgr.SaveSpec(ctx, specification)
		if err != nil {
			t.Fatalf("Failed to save spec: %v", err)
		}

		// Step 7: Retrieve and verify
		retrieved, err := specMgr.GetSpec(ctx, specification.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve spec: %v", err)
		}
		if retrieved.ID != specification.ID {
			t.Errorf("Retrieved spec ID mismatch")
		}

		// Clarifications only present if we had answers
		if len(answers) > 0 && len(retrieved.Clarifications) == 0 {
			t.Error("Expected clarifications in retrieved spec")
		}
	})
}

func BenchmarkCreateSpec(b *testing.B) {
	ctx := context.Background()
	mockLLM := common.NewMockLLMProvider()
	specMgr := spec.NewSpecManager(mockLLM)

	request := "Create a user authentication system"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = specMgr.CreateSpec(ctx, request)
	}
}
