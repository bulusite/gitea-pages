package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/gobwas/glob"
)

type config struct {
	GiteaServer string
	GiteaToken  string
	PagesBranch string
	// MultiBranch lists branch patterns served under /{owner}/{repo}/{branch}/.
	// Empty keeps the single-branch behavior.
	MultiBranch []string
	Addr        string
}

// loadConfig loads configuration from environment variables.
func loadConfig() (*config, error) {
	cfg := &config{
		GiteaServer: os.Getenv("GITEA_PAGES_SERVER"),
		GiteaToken:  os.Getenv("GITEA_PAGES_TOKEN"),
		PagesBranch: cmp.Or(os.Getenv("GITEA_PAGES_BRANCH"), "gh-pages"),
		MultiBranch: parseBranchList(os.Getenv("GITEA_PAGES_MULTI_BRANCH")),
		Addr:        cmp.Or(os.Getenv("GITEA_PAGES_ADDR"), ":8000"),
	}

	if cfg.GiteaServer == "" {
		return nil, errors.New("GITEA_PAGES_SERVER environment variable is required")
	}
	if cfg.GiteaToken == "" {
		return nil, errors.New("GITEA_PAGES_TOKEN environment variable is required")
	}
	if _, err := compileBranchPatterns(cfg.MultiBranch); err != nil {
		return nil, err
	}

	return cfg, nil
}

// parseBranchList parses a branch list from "[master,dev]" or "master, dev".
func parseBranchList(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")

	var branches []string
	for branch := range strings.SplitSeq(raw, ",") {
		branch = strings.Trim(strings.TrimSpace(branch), `"'`)
		if branch != "" && !slices.Contains(branches, branch) {
			branches = append(branches, branch)
		}
	}
	return branches
}

// branchSeparator keeps "*" inside one branch name segment, as in Gitea
// branch protection rules, where "**" is what crosses a slash.
const branchSeparator = '/'

// compileBranchPatterns compiles the branch patterns, which use the glob
// syntax of Gitea branch protection rules and match a whole branch name.
func compileBranchPatterns(patterns []string) ([]*glob.Pattern, error) {
	compiled := make([]*glob.Pattern, 0, len(patterns))
	for _, pattern := range patterns {
		matcher, err := glob.Compile(pattern, branchSeparator)
		if err != nil {
			return nil, fmt.Errorf("invalid GITEA_PAGES_MULTI_BRANCH pattern %q: %w", pattern, err)
		}
		compiled = append(compiled, matcher)
	}
	return compiled, nil
}
