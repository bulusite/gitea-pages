package main

import (
	"cmp"
	"errors"
	"os"
	"slices"
	"strings"
)

type config struct {
	GiteaServer string
	GiteaToken  string
	PagesBranch string
	// MultiBranch lists branches served under /{owner}/{repo}/{branch}/.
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

	return cfg, nil
}

// parseBranchList parses a branch list from "[master,dev]" or "master, dev".
func parseBranchList(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")

	var branches []string
	for _, branch := range strings.Split(raw, ",") {
		branch = strings.Trim(strings.TrimSpace(branch), `"'`)
		if branch != "" && !slices.Contains(branches, branch) {
			branches = append(branches, branch)
		}
	}
	return branches
}
