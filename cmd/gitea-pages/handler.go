package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
)

var errNotFound = errors.New("not found")

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// handlePages serves static files from Gitea repositories.
func (app *App) handlePages(w http.ResponseWriter, r *http.Request) {
	owner := r.PathValue("owner")
	repo := r.PathValue("repo")
	branch, rawPath, bareBranch := app.resolveTarget(r.Context(), owner, repo, r.PathValue("path"))

	// "/{owner}/{repo}/{branch}" addresses the branch root → redirect to add the slash.
	if bareBranch {
		if _, ok := app.getFile(r.Context(), owner, repo, branch, "index.html"); ok {
			dir := r.URL.EscapedPath() + "/"
			http.Redirect(w, r, dir, http.StatusMovedPermanently) //nolint:gosec // G710
			return
		}
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}

	// Directory requests (root or trailing slash) serve index.html.
	isDir := rawPath == "" || strings.HasSuffix(rawPath, "/")
	filePath := rawPath
	if isDir {
		filePath += "index.html"
	}
	if content, ok := app.getFile(r.Context(), owner, repo, branch, filePath); ok {
		writeContent(w, filePath, content)
		return
	}

	// Directory without trailing slash → redirect if its index.html exists.
	if !isDir {
		if _, ok := app.getFile(r.Context(), owner, repo, branch, rawPath+"/index.html"); ok {
			dir := r.URL.EscapedPath() + "/"
			http.Redirect(w, r, dir, http.StatusMovedPermanently) //nolint:gosec // G710
			return
		}
	}

	http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
}

// resolveTarget splits a leading branch from the request path.
// Branch names may contain slashes, so the branch is the longest prefix of the
// path that names an existing branch covered by a pattern. Paths that match no
// branch stay on the default pages branch, so old URLs still work.
// bareBranch reports a "/{owner}/{repo}/{branch}" request, which addresses the
// branch root directory but lacks the trailing slash.
func (app *App) resolveTarget(ctx context.Context, owner, repo, rawPath string) (branch, filePath string, bareBranch bool) {
	branch = app.config.PagesBranch

	trimmed := strings.TrimSuffix(rawPath, "/")
	if len(app.branchGlobs) == 0 || trimmed == "" || isDotSegment(owner) || isDotSegment(repo) {
		return branch, rawPath, false
	}

	branches, err := app.listBranches(ctx, owner, repo)
	if err != nil {
		slog.Warn("Failed to list branches from Gitea",
			"owner", owner, "repo", repo, "error", err)
		return branch, rawPath, false
	}

	segments := strings.Split(trimmed, "/")
	for i := len(segments); i > 0; i-- {
		candidate := strings.Join(segments[:i], "/")
		if !slices.Contains(branches, candidate) || !app.matchBranch(candidate, segments[:i]) {
			continue
		}

		rest := strings.Join(segments[i:], "/")
		switch {
		case rest != "":
			if strings.HasSuffix(rawPath, "/") {
				rest += "/"
			}
			return candidate, rest, false
		case strings.HasSuffix(rawPath, "/"):
			return candidate, "", false
		default:
			return candidate, "", true
		}
	}

	return branch, rawPath, false
}

// matchBranch reports whether the candidate, split into segments, is covered
// by a configured pattern.
func (app *App) matchBranch(candidate string, segments []string) bool {
	for _, segment := range segments {
		if segment == "" || isDotSegment(segment) {
			return false
		}
	}
	for _, matcher := range app.branchGlobs {
		if matcher.Match(candidate) {
			return true
		}
	}
	return false
}

func writeContent(w http.ResponseWriter, filePath string, content []byte) {
	if ct := mime.TypeByExtension(path.Ext(filePath)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))

	if _, err := w.Write(content); err != nil { //nolint:gosec // G705
		slog.Error("Failed to write response", "error", err)
	}
}

func (app *App) getFile(ctx context.Context, owner, repo, branch, filePath string) ([]byte, bool) {
	content, err := app.fetchFile(ctx, owner, repo, branch, filePath)
	if err != nil {
		if !errors.Is(err, errNotFound) {
			slog.Warn("Failed to fetch from Gitea",
				"owner", owner, "repo", repo, "branch", branch, "path", filePath, "error", err)
		}
		return nil, false
	}
	return content, true
}

func (app *App) fetchFile(ctx context.Context, owner, repo, branch, filePath string) ([]byte, error) {
	escaped, ok := escapeFilePath(filePath)
	if !ok || isDotSegment(owner) || isDotSegment(repo) {
		return nil, errNotFound
	}

	// The media endpoint resolves LFS pointers, the raw one returns them as is.
	fileURL := fmt.Sprintf("%s/repos/%s/%s/media/%s?ref=%s", app.apiURL,
		url.PathEscape(owner), url.PathEscape(repo), escaped,
		url.QueryEscape(branch))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, http.NoBody) //nolint:gosec // G704
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "token "+app.config.GiteaToken)

	resp, err := app.client.Do(req) //nolint:gosec // G704
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return content, nil
}

// escapeFilePath encodes each segment so the path cannot alter the upstream
// request URL, and reports false for a dot segment.
func escapeFilePath(filePath string) (string, bool) {
	segments := strings.Split(filePath, "/")
	for i, segment := range segments {
		if isDotSegment(segment) {
			return "", false
		}
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/"), true
}

// isDotSegment reports a segment the upstream would resolve to another path.
func isDotSegment(segment string) bool {
	return segment == "." || segment == ".."
}

// handleRepoRedirect redirects /{owner}/{repo} to /{owner}/{repo}/.
func handleRepoRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, r.URL.EscapedPath()+"/", http.StatusMovedPermanently) //nolint:gosec // G710
}
