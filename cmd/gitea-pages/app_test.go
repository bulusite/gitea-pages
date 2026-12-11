package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakeToken = "test-token"

// fakeGitea is an in-memory Gitea API stub for tests.
type fakeGitea struct {
	server         *httptest.Server
	fileRequests   atomic.Int32
	branchRequests atomic.Int32
}

func newFakeGitea(t *testing.T) *fakeGitea {
	t.Helper()

	fg := &fakeGitea{}
	// Keyed by "{owner}/{repo}/{ref}/{path}";
	// an empty ref models Gitea falling back to the repository default branch.
	files := map[string]string{
		"testorg/testrepo/gh-pages/index.html":         "<html>index</html>",
		"testorg/testrepo/gh-pages/style.css":          "body {}",
		"testorg/testrepo/gh-pages/assets/app.js":      "console.log('hello')",
		"testorg/testrepo/gh-pages/subdir/index.html":  "<html>subdir</html>",
		"testorg/testrepo/gh-pages/data":               "raw data",
		"testorg/testrepo/gh-pages/a b.html":           "<html>spaced</html>",
		"testorg/testrepo/gh-pages/a?b/index.html":     "<html>query char</html>",
		"testorg/testrepo//default-only.txt":           "default branch content",
		"testorg/testrepo/dev/index.html":              "<html>dev index</html>",
		"testorg/testrepo/dev/style.css":               "dev body {}",
		"testorg/testrepo/dev/subdir/index.html":       "<html>dev subdir</html>",
		"testorg/testrepo/gh-pages/dev/style.css":      "default branch dir",
		"testorg/testrepo/main/index.html":             "<html>main</html>",
		"testorg/testrepo/main/style.css":              "main body {}",
		"testorg/testrepo/release/1.2/index.html":      "<html>release 1.2</html>",
		"testorg/testrepo/release/1.2/docs/index.html": "<html>release docs</html>",
		"testorg/testrepo/release/2.0/rc/index.html":   "<html>release rc</html>",
	}

	branches := []string{"gh-pages", "dev", "main", "release/1.2", "release/2.0/rc"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token "+fakeToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		prefix := "/api/v1/repos/"
		if !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}

		// [owner, repo, "media", filepath] or [owner, repo, "branches"]
		parts := strings.SplitN(r.URL.Path[len(prefix):], "/", 4)

		switch {
		case len(parts) == 3 && parts[2] == "branches":
			fg.serveBranches(w, r, parts, branches)
		case len(parts) == 4 && parts[2] == "media":
			fg.serveFile(w, r, parts, files)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	fg.server = server
	return fg
}

// serveBranches answers GET /api/v1/repos/{owner}/{repo}/branches?limit=&page=.
func (f *fakeGitea) serveBranches(w http.ResponseWriter, r *http.Request, parts, branches []string) {
	if parts[0] != "testorg" || parts[1] != "testrepo" {
		http.NotFound(w, r)
		return
	}

	f.branchRequests.Add(1)

	names := make([]map[string]string, 0, len(branches))
	if r.URL.Query().Get("page") == "1" {
		for _, name := range branches {
			names = append(names, map[string]string{"name": name})
		}
	}
	_ = json.NewEncoder(w).Encode(names)
}

// serveFile answers GET /api/v1/repos/{owner}/{repo}/media/{filepath}?ref={ref}.
func (f *fakeGitea) serveFile(w http.ResponseWriter, r *http.Request, parts []string, files map[string]string) {
	f.fileRequests.Add(1)

	key := fmt.Sprintf("%s/%s/%s/%s", parts[0], parts[1], r.URL.Query().Get("ref"), parts[3])
	if content, ok := files[key]; ok {
		_, _ = w.Write([]byte(content))
		return
	}

	http.NotFound(w, r)
}

func (f *fakeGitea) newApp() *App {
	return newApp(&config{
		GiteaServer: f.server.URL,
		GiteaToken:  fakeToken,
		PagesBranch: "gh-pages",
		Addr:        ":8000",
	})
}

// newMultiBranchApp returns an app that also serves branches matching the
// given patterns under /{owner}/{repo}/{branch}/.
func (f *fakeGitea) newMultiBranchApp(patterns ...string) *App {
	return newApp(&config{
		GiteaServer: f.server.URL,
		GiteaToken:  fakeToken,
		PagesBranch: "gh-pages",
		MultiBranch: patterns,
		Addr:        ":8000",
	})
}

func TestNewApp(t *testing.T) {
	tests := []struct {
		name       string
		server     string
		wantAPIURL string
	}{
		{
			name:       "appends API path to bare host",
			server:     "https://gitea.example.com",
			wantAPIURL: "https://gitea.example.com/api/v1",
		},
		{
			name:       "ignores trailing slash",
			server:     "https://gitea.example.com/",
			wantAPIURL: "https://gitea.example.com/api/v1",
		},
		{
			name:       "keeps subpath",
			server:     "https://example.com/gitea/",
			wantAPIURL: "https://example.com/gitea/api/v1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newApp(&config{GiteaServer: tt.server})

			assert.Equal(t, tt.wantAPIURL, app.apiURL)
		})
	}
}

func TestNewServerNonExistentRoute(t *testing.T) {
	app := newFakeGitea(t).newApp()
	server := app.newServer()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nonexistent", http.NoBody)

	rr := httptest.NewRecorder()
	server.Handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestNewServerMethodNotAllowed(t *testing.T) {
	app := newFakeGitea(t).newApp()
	server := app.newServer()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/health", http.NoBody)

	rr := httptest.NewRecorder()
	server.Handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusMethodNotAllowed, rr.Code)
}

// TestIntegration uses a real HTTP server and client to verify end-to-end
// behavior including redirect chains that httptest.NewRecorder cannot exercise.
func TestIntegration(t *testing.T) {
	app := newFakeGitea(t).newApp()
	app.config.Addr = ":0"
	srv := httptest.NewServer(app.newServer().Handler)
	t.Cleanup(srv.Close)

	client := srv.Client()

	tests := []struct {
		name       string
		method     string
		path       string
		wantURL    string // expected final URL path after redirects
		wantStatus int
		wantBody   string
		wantHeader map[string]string
	}{
		{
			name:       "repo root redirect chain serves index",
			path:       "/testorg/testrepo",
			wantURL:    "/testorg/testrepo/",
			wantStatus: http.StatusOK,
			wantBody:   "<html>index</html>",
			wantHeader: map[string]string{"Content-Type": "text/html; charset=utf-8"},
		},
		{
			name:       "directory redirect chain serves index",
			path:       "/testorg/testrepo/subdir",
			wantURL:    "/testorg/testrepo/subdir/",
			wantStatus: http.StatusOK,
			wantBody:   "<html>subdir</html>",
		},
		{
			name:       "HEAD returns headers without body",
			method:     http.MethodHead,
			path:       "/testorg/testrepo/style.css",
			wantURL:    "/testorg/testrepo/style.css",
			wantStatus: http.StatusOK,
			wantHeader: map[string]string{"Content-Type": "text/css; charset=utf-8"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			method := tt.method
			if method == "" {
				method = http.MethodGet
			}

			req, err := http.NewRequestWithContext(t.Context(), method, srv.URL+tt.path, http.NoBody)
			require.NoError(t, err)

			resp, err := client.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			if tt.wantURL != "" {
				assert.Equal(t, tt.wantURL, resp.Request.URL.Path)
			}

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			if tt.wantBody != "" {
				assert.Equal(t, tt.wantBody, string(body))
			}

			if tt.method == http.MethodHead {
				assert.Empty(t, body)
			}

			for k, v := range tt.wantHeader {
				assert.Equal(t, v, resp.Header.Get(k))
			}
		})
	}
}
