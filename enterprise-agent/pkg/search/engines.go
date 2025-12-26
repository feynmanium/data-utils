// Package search provides concrete search engine implementations
package search

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
)

// ConfluenceEngine implements SearchEngine for Atlassian Confluence
type ConfluenceEngine struct {
	name     string
	baseURL  string
	username string
	apiToken string
	enabled  bool
	client   *http.Client
}

// NewConfluenceEngine creates a new Confluence search engine
func NewConfluenceEngine(config common.SearchEngineConfig) (*ConfluenceEngine, error) {
	if config.BaseURL == "" {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeValidation,
			Message: "Confluence base URL is required",
		}
	}

	return &ConfluenceEngine{
		name:     config.Name,
		baseURL:  strings.TrimSuffix(config.BaseURL, "/"),
		username: config.Username,
		apiToken: config.APIKey,
		enabled:  config.Enabled,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (c *ConfluenceEngine) Name() string     { return c.name }
func (c *ConfluenceEngine) Type() string     { return "confluence" }
func (c *ConfluenceEngine) IsEnabled() bool  { return c.enabled }

func (c *ConfluenceEngine) Search(ctx context.Context, query string, options common.SearchOptions) ([]*common.Source, error) {
	// Build CQL query with context-aware filters
	cql := c.buildCQL(query, options)

	// Construct API URL
	apiURL := fmt.Sprintf("%s/rest/api/content/search", c.baseURL)
	params := url.Values{}
	params.Add("cql", cql)
	params.Add("limit", fmt.Sprintf("%d", c.getLimit(options)))
	if options.Offset > 0 {
		params.Add("start", fmt.Sprintf("%d", options.Offset))
	}
	params.Add("expand", "metadata.labels,space,version")

	fullURL := fmt.Sprintf("%s?%s", apiURL, params.Encode())

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(c.username, c.apiToken)
	req.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeAPI,
			Message: "Failed to query Confluence",
			Cause:   err,
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeAPI,
			Message: fmt.Sprintf("Confluence API error: %d", resp.StatusCode),
			Detail:  string(body),
		}
	}

	// Parse response
	var result confluenceSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	// Convert to common sources
	sources := make([]*common.Source, 0, len(result.Results))
	for _, item := range result.Results {
		source := &common.Source{
			Type:    "confluence",
			URL:     c.baseURL + item.Links.WebUI,
			Title:   item.Title,
			Snippet: c.extractSnippet(item.Body),
			Score:   100.0, // Base score, can be enhanced
			Date:    c.parseDate(item.Version.When),
			Metadata: map[string]interface{}{
				"space_key":  item.Space.Key,
				"space_name": item.Space.Name,
				"type":       item.Type,
			},
		}
		sources = append(sources, source)
	}

	return sources, nil
}

func (c *ConfluenceEngine) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/rest/api/space", nil)
	if err != nil {
		return err
	}

	req.SetBasicAuth(c.username, c.apiToken)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status %d", resp.StatusCode)
	}
	return nil
}

func (c *ConfluenceEngine) buildCQL(query string, options common.SearchOptions) string {
	parts := []string{
		fmt.Sprintf("text ~ \"%s\"", query),
		"type = page",
	}

	// Add space filters if provided
	if len(options.SpaceKeys) > 0 {
		spaceFilter := fmt.Sprintf("space in (%s)", strings.Join(options.SpaceKeys, ","))
		parts = append(parts, spaceFilter)
	}

	// Add project context filter
	if options.ProjectContext != "" {
		parts = append(parts, fmt.Sprintf("space = %s", options.ProjectContext))
	}

	return strings.Join(parts, " AND ")
}

func (c *ConfluenceEngine) extractSnippet(body confluenceBody) string {
	if body.View.Value != "" {
		// Strip HTML tags and limit length
		text := stripHTML(body.View.Value)
		if len(text) > 300 {
			return text[:297] + "..."
		}
		return text
	}
	return ""
}

func (c *ConfluenceEngine) parseDate(dateStr string) time.Time {
	t, _ := time.Parse(time.RFC3339, dateStr)
	return t
}

func (c *ConfluenceEngine) getLimit(options common.SearchOptions) int {
	if options.MaxResults > 0 {
		return options.MaxResults
	}
	return 10
}

// Confluence API response structures
type confluenceSearchResult struct {
	Results []confluencePage `json:"results"`
}

type confluencePage struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Title   string          `json:"title"`
	Space   confluenceSpace `json:"space"`
	Body    confluenceBody  `json:"body"`
	Version struct {
		When string `json:"when"`
	} `json:"version"`
	Links struct {
		WebUI string `json:"webui"`
	} `json:"_links"`
}

type confluenceSpace struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type confluenceBody struct {
	View struct {
		Value string `json:"value"`
	} `json:"view"`
}

// JiraEngine implements SearchEngine for Atlassian Jira
type JiraEngine struct {
	name     string
	baseURL  string
	username string
	apiToken string
	enabled  bool
	client   *http.Client
}

// NewJiraEngine creates a new Jira search engine
func NewJiraEngine(config common.SearchEngineConfig) (*JiraEngine, error) {
	if config.BaseURL == "" {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeValidation,
			Message: "Jira base URL is required",
		}
	}

	return &JiraEngine{
		name:     config.Name,
		baseURL:  strings.TrimSuffix(config.BaseURL, "/"),
		username: config.Username,
		apiToken: config.APIKey,
		enabled:  config.Enabled,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (j *JiraEngine) Name() string     { return j.name }
func (j *JiraEngine) Type() string     { return "jira" }
func (j *JiraEngine) IsEnabled() bool  { return j.enabled }

func (j *JiraEngine) Search(ctx context.Context, query string, options common.SearchOptions) ([]*common.Source, error) {
	// Build JQL query
	jql := j.buildJQL(query, options)

	// Construct API URL
	apiURL := fmt.Sprintf("%s/rest/api/3/search", j.baseURL)
	params := url.Values{}
	params.Add("jql", jql)
	params.Add("maxResults", fmt.Sprintf("%d", j.getLimit(options)))
	if options.Offset > 0 {
		params.Add("startAt", fmt.Sprintf("%d", options.Offset))
	}
	params.Add("fields", "summary,description,updated,status,issuetype,project")

	fullURL := fmt.Sprintf("%s?%s", apiURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(j.username, j.apiToken)
	req.Header.Set("Accept", "application/json")

	resp, err := j.client.Do(req)
	if err != nil {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeAPI,
			Message: "Failed to query Jira",
			Cause:   err,
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeAPI,
			Message: fmt.Sprintf("Jira API error: %d", resp.StatusCode),
			Detail:  string(body),
		}
	}

	var result jiraSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	sources := make([]*common.Source, 0, len(result.Issues))
	for _, issue := range result.Issues {
		source := &common.Source{
			Type:    "jira",
			URL:     fmt.Sprintf("%s/browse/%s", j.baseURL, issue.Key),
			Title:   fmt.Sprintf("[%s] %s", issue.Key, issue.Fields.Summary),
			Snippet: j.extractSnippet(issue.Fields.Description),
			Score:   100.0,
			Date:    j.parseDate(issue.Fields.Updated),
			Metadata: map[string]interface{}{
				"key":        issue.Key,
				"status":     issue.Fields.Status.Name,
				"type":       issue.Fields.IssueType.Name,
				"project":    issue.Fields.Project.Key,
			},
		}
		sources = append(sources, source)
	}

	return sources, nil
}

func (j *JiraEngine) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", j.baseURL+"/rest/api/3/myself", nil)
	if err != nil {
		return err
	}

	req.SetBasicAuth(j.username, j.apiToken)
	resp, err := j.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status %d", resp.StatusCode)
	}
	return nil
}

func (j *JiraEngine) buildJQL(query string, options common.SearchOptions) string {
	parts := []string{
		fmt.Sprintf("text ~ \"%s\"", query),
	}

	if options.ProjectContext != "" {
		parts = append(parts, fmt.Sprintf("project = %s", options.ProjectContext))
	}

	parts = append(parts, "ORDER BY updated DESC")
	return strings.Join(parts, " AND ")
}

func (j *JiraEngine) extractSnippet(desc string) string {
	if len(desc) > 300 {
		return desc[:297] + "..."
	}
	return desc
}

func (j *JiraEngine) parseDate(dateStr string) time.Time {
	t, _ := time.Parse("2006-01-02T15:04:05.000-0700", dateStr)
	return t
}

func (j *JiraEngine) getLimit(options common.SearchOptions) int {
	if options.MaxResults > 0 {
		return options.MaxResults
	}
	return 10
}

// Jira API response structures
type jiraSearchResult struct {
	Issues []jiraIssue `json:"issues"`
}

type jiraIssue struct {
	Key    string      `json:"key"`
	Fields jiraFields  `json:"fields"`
}

type jiraFields struct {
	Summary     string          `json:"summary"`
	Description string          `json:"description"`
	Updated     string          `json:"updated"`
	Status      jiraStatus      `json:"status"`
	IssueType   jiraIssueType   `json:"issuetype"`
	Project     jiraProject     `json:"project"`
}

type jiraStatus struct {
	Name string `json:"name"`
}

type jiraIssueType struct {
	Name string `json:"name"`
}

type jiraProject struct {
	Key string `json:"key"`
}

// Helper function to strip HTML tags
func stripHTML(html string) string {
	// Simple HTML stripping - in production, use a proper HTML parser
	result := html
	result = strings.ReplaceAll(result, "<br>", "\n")
	result = strings.ReplaceAll(result, "<br/>", "\n")
	result = strings.ReplaceAll(result, "</p>", "\n")

	// Remove all tags
	inTag := false
	stripped := strings.Builder{}
	for _, r := range result {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			stripped.WriteRune(r)
		}
	}

	return strings.TrimSpace(stripped.String())
}

// MockEngine provides a mock search engine for testing
type MockEngine struct {
	name    string
	enabled bool
	results []*common.Source
}

// NewMockEngine creates a mock search engine
func NewMockEngine(name string, enabled bool) *MockEngine {
	return &MockEngine{
		name:    name,
		enabled: enabled,
		results: make([]*common.Source, 0),
	}
}

func (m *MockEngine) Name() string     { return m.name }
func (m *MockEngine) Type() string     { return "mock" }
func (m *MockEngine) IsEnabled() bool  { return m.enabled }

func (m *MockEngine) Search(ctx context.Context, query string, options common.SearchOptions) ([]*common.Source, error) {
	// Return pre-configured results
	return m.results, nil
}

func (m *MockEngine) HealthCheck(ctx context.Context) error {
	return nil
}

func (m *MockEngine) SetResults(results []*common.Source) {
	m.results = results
}
