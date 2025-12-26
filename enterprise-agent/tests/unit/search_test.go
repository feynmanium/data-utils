package unit

import (
	"context"
	"testing"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/search"
)

func TestFederatedSearch(t *testing.T) {
	ctx := context.Background()

	t.Run("AddEngine", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()

		// Create mock engine
		mockEngine := search.NewMockEngine("test-engine", true)

		err := fedSearch.AddEngine(mockEngine)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		engines := fedSearch.GetEngines()
		if len(engines) != 1 {
			t.Errorf("Expected 1 engine, got %d", len(engines))
		}
	})

	t.Run("AddDuplicateEngine", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()

		mockEngine1 := search.NewMockEngine("test-engine", true)
		mockEngine2 := search.NewMockEngine("test-engine", true)

		_ = fedSearch.AddEngine(mockEngine1)
		err := fedSearch.AddEngine(mockEngine2)

		if err == nil {
			t.Error("Expected error for duplicate engine, got nil")
		}
	})

	t.Run("Search", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()

		// Create mock engines with results
		mockEngine1 := search.NewMockEngine("engine1", true)
		mockEngine1.SetResults([]*common.Source{
			{
				Type:    "confluence",
				URL:     "https://example.com/page1",
				Title:   "Test Page 1",
				Snippet: "This is a test page",
				Score:   95.0,
				Date:    time.Now(),
			},
		})

		mockEngine2 := search.NewMockEngine("engine2", true)
		mockEngine2.SetResults([]*common.Source{
			{
				Type:    "jira",
				URL:     "https://example.com/issue1",
				Title:   "Test Issue 1",
				Snippet: "This is a test issue",
				Score:   90.0,
				Date:    time.Now(),
			},
		})

		_ = fedSearch.AddEngine(mockEngine1)
		_ = fedSearch.AddEngine(mockEngine2)

		result, err := fedSearch.Search(ctx, "test query", common.SearchOptions{
			MaxResults: 10,
		})

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(result.Sources) != 2 {
			t.Errorf("Expected 2 sources, got %d", len(result.Sources))
		}

		// Check sorting by score (descending)
		if result.Sources[0].Score < result.Sources[1].Score {
			t.Error("Results not sorted by score")
		}
	})

	t.Run("SearchWithMaxResults", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()

		mockEngine := search.NewMockEngine("engine", true)
		mockEngine.SetResults([]*common.Source{
			{Title: "Result 1", Score: 100.0},
			{Title: "Result 2", Score: 90.0},
			{Title: "Result 3", Score: 80.0},
			{Title: "Result 4", Score: 70.0},
		})

		_ = fedSearch.AddEngine(mockEngine)

		result, err := fedSearch.Search(ctx, "test", common.SearchOptions{
			MaxResults: 2,
		})

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(result.Sources) != 2 {
			t.Errorf("Expected 2 sources (max results), got %d", len(result.Sources))
		}
	})

	t.Run("SearchDeduplication", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()

		// Create two engines returning duplicate results
		mockEngine1 := search.NewMockEngine("engine1", true)
		mockEngine1.SetResults([]*common.Source{
			{
				URL:   "https://example.com/page1",
				Title: "Duplicate Page",
				Score: 95.0,
			},
		})

		mockEngine2 := search.NewMockEngine("engine2", true)
		mockEngine2.SetResults([]*common.Source{
			{
				URL:   "https://example.com/page1",
				Title: "Duplicate Page",
				Score: 90.0, // Lower score
			},
		})

		_ = fedSearch.AddEngine(mockEngine1)
		_ = fedSearch.AddEngine(mockEngine2)

		result, err := fedSearch.Search(ctx, "test", common.SearchOptions{})

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(result.Sources) != 1 {
			t.Errorf("Expected 1 source after deduplication, got %d", len(result.Sources))
		}

		// Should keep the higher score
		if result.Sources[0].Score != 95.0 {
			t.Errorf("Expected score 95.0, got %f", result.Sources[0].Score)
		}
	})

	t.Run("SearchWithDisabledEngine", func(t *testing.T) {
		fedSearch := search.NewFederatedSearch()

		enabledEngine := search.NewMockEngine("enabled", true)
		enabledEngine.SetResults([]*common.Source{
			{Title: "Enabled Result", Score: 100.0},
		})

		disabledEngine := search.NewMockEngine("disabled", false)
		disabledEngine.SetResults([]*common.Source{
			{Title: "Disabled Result", Score: 100.0},
		})

		_ = fedSearch.AddEngine(enabledEngine)
		_ = fedSearch.AddEngine(disabledEngine)

		result, err := fedSearch.Search(ctx, "test", common.SearchOptions{})

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(result.Sources) != 1 {
			t.Errorf("Expected 1 source (only enabled engine), got %d", len(result.Sources))
		}

		if result.Sources[0].Title != "Enabled Result" {
			t.Error("Got result from disabled engine")
		}
	})
}

func TestMockEngine(t *testing.T) {
	ctx := context.Background()

	t.Run("BasicProperties", func(t *testing.T) {
		engine := search.NewMockEngine("test-mock", true)

		if engine.Name() != "test-mock" {
			t.Errorf("Expected name 'test-mock', got '%s'", engine.Name())
		}

		if engine.Type() != "mock" {
			t.Errorf("Expected type 'mock', got '%s'", engine.Type())
		}

		if !engine.IsEnabled() {
			t.Error("Expected engine to be enabled")
		}
	})

	t.Run("Search", func(t *testing.T) {
		engine := search.NewMockEngine("test-mock", true)

		results := []*common.Source{
			{Title: "Test 1"},
			{Title: "Test 2"},
		}
		engine.SetResults(results)

		searchResults, err := engine.Search(ctx, "query", common.SearchOptions{})

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if len(searchResults) != 2 {
			t.Errorf("Expected 2 results, got %d", len(searchResults))
		}
	})

	t.Run("HealthCheck", func(t *testing.T) {
		engine := search.NewMockEngine("test-mock", true)

		err := engine.HealthCheck(ctx)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})
}

func BenchmarkFederatedSearch(b *testing.B) {
	ctx := context.Background()
	fedSearch := search.NewFederatedSearch()

	// Add 5 mock engines
	for i := 0; i < 5; i++ {
		engine := search.NewMockEngine(string(rune('a'+i)), true)
		results := make([]*common.Source, 10)
		for j := range results {
			results[j] = &common.Source{
				Title: "Result",
				Score: float64(100 - j),
			}
		}
		engine.SetResults(results)
		_ = fedSearch.AddEngine(engine)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fedSearch.Search(ctx, "test query", common.SearchOptions{
			MaxResults: 10,
		})
	}
}
