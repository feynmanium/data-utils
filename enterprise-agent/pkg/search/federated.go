// Package search implements federated enterprise search
// Inspired by Duolingo Metasearch and Gerev patterns
package search

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/hofstadter-io/data-utils/enterprise-agent/pkg/common"
)

// federatedSearch implements FederatedSearchEngine
type federatedSearch struct {
	engines       []common.SearchEngine
	mu            sync.RWMutex
	cache         *resultCache
	deduplicator  *deduplicator
	rateLimiter   *rateLimiter
}

// NewFederatedSearch creates a new federated search engine
func NewFederatedSearch() common.FederatedSearchEngine {
	return &federatedSearch{
		engines:      make([]common.SearchEngine, 0),
		cache:        newResultCache(15 * time.Minute), // 15-minute cache
		deduplicator: newDeduplicator(),
		rateLimiter:  newRateLimiter(),
	}
}

// AddEngine registers a new search engine
func (f *federatedSearch) AddEngine(engine common.SearchEngine) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Validate engine
	if engine == nil {
		return &common.EnterpriseError{
			Type:    common.ErrorTypeValidation,
			Message: "engine cannot be nil",
		}
	}

	// Check for duplicates
	for _, existing := range f.engines {
		if existing.Name() == engine.Name() {
			return &common.EnterpriseError{
				Type:    common.ErrorTypeValidation,
				Message: fmt.Sprintf("engine %s already registered", engine.Name()),
			}
		}
	}

	f.engines = append(f.engines, engine)
	return nil
}

// Search queries all enabled engines and aggregates results
func (f *federatedSearch) Search(ctx context.Context, query string, options common.SearchOptions) (*common.SearchResult, error) {
	startTime := time.Now()

	// Check cache first
	if cachedResult := f.cache.Get(query, options); cachedResult != nil {
		return cachedResult, nil
	}

	f.mu.RLock()
	enabledEngines := make([]common.SearchEngine, 0)
	for _, engine := range f.engines {
		if engine.IsEnabled() {
			enabledEngines = append(enabledEngines, engine)
		}
	}
	f.mu.RUnlock()

	if len(enabledEngines) == 0 {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeInternal,
			Message: "no search engines enabled",
		}
	}

	// Fan-out search to all engines in parallel
	type engineResult struct {
		sources []*common.Source
		err     error
	}

	resultsChan := make(chan engineResult, len(enabledEngines))
	var wg sync.WaitGroup

	for _, engine := range enabledEngines {
		wg.Add(1)
		go func(eng common.SearchEngine) {
			defer wg.Done()

			// Apply rate limiting
			if err := f.rateLimiter.Wait(ctx, eng.Type()); err != nil {
				resultsChan <- engineResult{err: err}
				return
			}

			// Execute search with timeout
			searchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()

			sources, err := eng.Search(searchCtx, query, options)
			resultsChan <- engineResult{sources: sources, err: err}
		}(engine)
	}

	// Wait for all searches to complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	allSources := make([]*common.Source, 0)
	var errors []error

	for result := range resultsChan {
		if result.err != nil {
			errors = append(errors, result.err)
			continue
		}
		allSources = append(allSources, result.sources...)
	}

	// If all engines failed, return error
	if len(allSources) == 0 && len(errors) > 0 {
		return nil, &common.EnterpriseError{
			Type:    common.ErrorTypeInternal,
			Message: "all search engines failed",
			Detail:  fmt.Sprintf("%d errors occurred", len(errors)),
		}
	}

	// Deduplicate results
	allSources = f.deduplicator.Deduplicate(allSources)

	// Sort by relevance score (descending)
	sort.Slice(allSources, func(i, j int) bool {
		return allSources[i].Score > allSources[j].Score
	})

	// Apply result limit
	if options.MaxResults > 0 && len(allSources) > options.MaxResults {
		allSources = allSources[:options.MaxResults]
	}

	result := &common.SearchResult{
		Query:     query,
		Sources:   allSources,
		TotalTime: time.Since(startTime).Milliseconds(),
		Timestamp: time.Now(),
	}

	// Cache the result
	f.cache.Put(query, options, result)

	return result, nil
}

// GetEngines returns all registered engines
func (f *federatedSearch) GetEngines() []common.SearchEngine {
	f.mu.RLock()
	defer f.mu.RUnlock()

	engines := make([]common.SearchEngine, len(f.engines))
	copy(engines, f.engines)
	return engines
}

// resultCache implements time-based caching of search results
type resultCache struct {
	cache  map[string]*cacheEntry
	mu     sync.RWMutex
	ttl    time.Duration
}

type cacheEntry struct {
	result    *common.SearchResult
	timestamp time.Time
}

func newResultCache(ttl time.Duration) *resultCache {
	return &resultCache{
		cache: make(map[string]*cacheEntry),
		ttl:   ttl,
	}
}

func (c *resultCache) Get(query string, options common.SearchOptions) *common.SearchResult {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := c.makeKey(query, options)
	if entry, ok := c.cache[key]; ok {
		if time.Since(entry.timestamp) < c.ttl {
			return entry.result
		}
		// Expired, will be cleaned up later
	}
	return nil
}

func (c *resultCache) Put(query string, options common.SearchOptions, result *common.SearchResult) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := c.makeKey(query, options)
	c.cache[key] = &cacheEntry{
		result:    result,
		timestamp: time.Now(),
	}

	// Clean expired entries (simple cleanup strategy)
	for k, v := range c.cache {
		if time.Since(v.timestamp) >= c.ttl {
			delete(c.cache, k)
		}
	}
}

func (c *resultCache) makeKey(query string, options common.SearchOptions) string {
	return fmt.Sprintf("%s:%d:%s", query, options.MaxResults, options.ProjectContext)
}

// deduplicator removes duplicate sources based on URL and title
type deduplicator struct{}

func newDeduplicator() *deduplicator {
	return &deduplicator{}
}

func (d *deduplicator) Deduplicate(sources []*common.Source) []*common.Source {
	seen := make(map[string]bool)
	unique := make([]*common.Source, 0, len(sources))

	for _, source := range sources {
		// Create a key from URL and title
		key := d.makeKey(source)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, source)
		} else {
			// If duplicate, keep the one with higher score
			for i, existing := range unique {
				if d.makeKey(existing) == key && source.Score > existing.Score {
					unique[i] = source
					break
				}
			}
		}
	}

	return unique
}

func (d *deduplicator) makeKey(source *common.Source) string {
	// Normalize URL by removing trailing slashes and query params
	url := source.URL
	if len(url) > 0 && url[len(url)-1] == '/' {
		url = url[:len(url)-1]
	}
	return fmt.Sprintf("%s::%s", url, source.Title)
}

// rateLimiter implements per-engine rate limiting
type rateLimiter struct {
	limiters map[string]*engineLimiter
	mu       sync.RWMutex
}

type engineLimiter struct {
	tokens    int
	maxTokens int
	refillRate time.Duration
	lastRefill time.Time
	mu        sync.Mutex
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{
		limiters: make(map[string]*engineLimiter),
	}
}

func (r *rateLimiter) Wait(ctx context.Context, engineType string) error {
	r.mu.Lock()
	limiter, ok := r.limiters[engineType]
	if !ok {
		// Create new limiter with default settings
		// 50 requests per minute for most engines
		limiter = &engineLimiter{
			tokens:     50,
			maxTokens:  50,
			refillRate: time.Minute,
			lastRefill: time.Now(),
		}
		r.limiters[engineType] = limiter
	}
	r.mu.Unlock()

	return limiter.acquire(ctx)
}

func (e *engineLimiter) acquire(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Refill tokens based on time passed
	now := time.Now()
	timePassed := now.Sub(e.lastRefill)
	tokensToAdd := int(timePassed / e.refillRate * time.Duration(e.maxTokens))
	if tokensToAdd > 0 {
		e.tokens = min(e.tokens+tokensToAdd, e.maxTokens)
		e.lastRefill = now
	}

	// Check if we have tokens
	if e.tokens > 0 {
		e.tokens--
		return nil
	}

	// Wait for refill
	waitTime := e.refillRate - timePassed
	select {
	case <-time.After(waitTime):
		e.tokens = e.maxTokens - 1
		e.lastRefill = time.Now()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
