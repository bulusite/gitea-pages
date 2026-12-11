package main

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gobwas/glob"
)

// App holds application dependencies.
type App struct {
	client      *http.Client
	apiURL      string
	config      *config
	branchGlobs []*glob.Pattern
	branches    *branchCache
}

func newApp(cfg *config) *App {
	// loadConfig rejects invalid patterns; a config built in code may still carry one.
	branchGlobs, err := compileBranchPatterns(cfg.MultiBranch)
	if err != nil {
		slog.Error("Invalid branch pattern", "error", err)
	}

	return &App{
		client:      &http.Client{Timeout: 10 * time.Second},
		apiURL:      strings.TrimSuffix(cfg.GiteaServer, "/") + "/api/v1",
		config:      cfg,
		branchGlobs: branchGlobs,
		branches:    newBranchCache(branchesCacheTTL),
	}
}

func (app *App) newServer() *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /{owner}/{repo}", handleRepoRedirect)
	mux.HandleFunc("GET /{owner}/{repo}/{path...}", app.handlePages)

	return &http.Server{
		Addr:         app.config.Addr,
		Handler:      logger(recoverer(mux)),
		IdleTimeout:  60 * time.Second,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
}
