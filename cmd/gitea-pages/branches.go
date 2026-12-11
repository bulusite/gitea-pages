package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	branchesPageSize = 50
	branchesMaxPages = 20
	branchesCacheTTL = time.Minute
)

// branchCache caches the branch names of a repository for a short time,
// so a request needs at most one branch listing per repository and TTL.
type branchCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]branchCacheEntry
}

type branchCacheEntry struct {
	names   []string
	expires time.Time
}

func newBranchCache(ttl time.Duration) *branchCache {
	return &branchCache{ttl: ttl, entries: make(map[string]branchCacheEntry)}
}

func (c *branchCache) get(key string) ([]string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok || time.Now().After(entry.expires) {
		delete(c.entries, key)
		return nil, false
	}
	return entry.names, true
}

func (c *branchCache) set(key string, names []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = branchCacheEntry{names: names, expires: time.Now().Add(c.ttl)}
}

// listBranches returns the branch names of a repository.
func (app *App) listBranches(ctx context.Context, owner, repo string) ([]string, error) {
	key := owner + "/" + repo
	if names, ok := app.branches.get(key); ok {
		return names, nil
	}

	var names []string
	for page := 1; page <= branchesMaxPages; page++ {
		pageNames, err := app.fetchBranches(ctx, owner, repo, page)
		if err != nil {
			return nil, err
		}
		names = append(names, pageNames...)
		if len(pageNames) < branchesPageSize {
			break
		}
	}

	app.branches.set(key, names)
	return names, nil
}

func (app *App) fetchBranches(ctx context.Context, owner, repo string, page int) ([]string, error) {
	branchesURL := fmt.Sprintf("%s/repos/%s/%s/branches?limit=%d&page=%d", app.apiURL,
		url.PathEscape(owner), url.PathEscape(repo), branchesPageSize, page)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, branchesURL, http.NoBody) //nolint:gosec // G704
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "token "+app.config.GiteaToken)

	resp, err := app.client.Do(req) //nolint:gosec // G704
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var branches []struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&branches); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	names := make([]string, 0, len(branches))
	for _, branch := range branches {
		names = append(names, branch.Name)
	}
	return names, nil
}
