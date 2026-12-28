package repos_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/repos"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
)

type listRepositoriesWire struct {
	Page         int  `json:"page"`
	Pagelen      int  `json:"pagelen"`
	Size         int  `json:"size"`
	HasMore      bool `json:"has_more"`
	Repositories []struct {
		FullName   string `json:"full_name"`
		Name       string `json:"name"`
		Slug       string `json:"slug"`
		IsPrivate  bool   `json:"is_private"`
		Language   string `json:"language"`
		MainBranch string `json:"main_branch"`
		UpdatedOn  string `json:"updated_on"`
		HTMLURL    string `json:"html_url"`
	} `json:"repositories"`
}

type getRepositoryWire struct {
	Repository struct {
		FullName   string `json:"full_name"`
		Slug       string `json:"slug"`
		MainBranch string `json:"main_branch"`
		Language   string `json:"language"`
		CloneURLs  []struct {
			Name string `json:"name"`
			Href string `json:"href"`
		} `json:"clone_urls"`
	} `json:"repository"`
}

const (
	repositoryFixture = `{
		"scm": "git",
		"type": "repository",
		"uuid": "{6155246b-9c9a-4f6d-9f2c-1a2b3c4d5e6f}",
		"links": {
			"clone": [
				{"name": "https", "href": "https://bitbucket.org/evotor/evotorretail.git"},
				{"name": "ssh", "href": "git@bitbucket.org:evotor/evotorretail.git"}
			],
			"html": {"href": "https://bitbucket.org/evotor/evotorretail"}
		},
		"slug": "evotorretail",
		"is_private": true,
		"name": "Evotor Retail",
		"description": "Retail Android app",
		"mainbranch": {"type": "branch", "name": "master"},
		"created_on": "2020-01-02T03:04:05.000000+00:00",
		"updated_on": "2026-12-20T10:11:12.000000+00:00",
		"full_name": "evotor/evotorretail",
		"language": "Kotlin",
		"size": 123456
	}`

	repositoryListFixture = `{
		"pagelen": 2,
		"page": 1,
		"size": 42,
		"values": [` + repositoryFixture + `]
	}`
)

// newTestSession builds a repos tool server over in-memory transports backed
// by the given upstream handler and tool config.
func newTestSession(t *testing.T, handler http.HandlerFunc, cfg repos.Config) (*mcp.ClientSession, func()) {
	t.Helper()

	upstream := httptest.NewServer(handler)

	client, err := bitbucket.NewClient(bitbucket.Config{
		Token:   "test-token",
		BaseURL: upstream.URL + "/2.0/",
	}, upstream.Client())
	if err != nil {
		upstream.Close()
		t.Fatalf("new bitbucket client: %v", err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "repos-test", Version: "0.0.0"}, nil)
	repos.New(client, cfg).Register(server)

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "repos-test-client", Version: "0.0.0"}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	if err != nil {
		upstream.Close()
		t.Fatalf("server connect: %v", err)
	}

	clientSession, err := mcpClient.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		_ = serverSession.Close()
		upstream.Close()
		t.Fatalf("client connect: %v", err)
	}

	cleanup := func() {
		_ = clientSession.Close()
		_ = serverSession.Close()
		upstream.Close()
	}

	return clientSession, cleanup
}

func resultText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()

	if len(result.Content) == 0 {
		t.Fatal("empty content")
	}

	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content type %T, want *mcp.TextContent", result.Content[0])
	}

	return text.Text
}

func decodeStructured[T any](t *testing.T, result *mcp.CallToolResult) T {
	t.Helper()

	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}

	var out T

	err = json.Unmarshal(data, &out)
	if err != nil {
		t.Fatalf("decode structured content %s: %v", data, err)
	}

	return out
}

func TestToolsListPublishesSchemasAndReadOnlyHints(t *testing.T) {
	t.Parallel()

	session, cleanup := newTestSession(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}, repos.Config{})
	defer cleanup()

	tools, err := session.ListTools(context.Background(), &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(tools.Tools) != 2 {
		t.Fatalf("tools = %d, want 2", len(tools.Tools))
	}

	for _, tool := range tools.Tools {
		inputJSON, marshalErr := json.Marshal(tool.InputSchema)
		if marshalErr != nil || !strings.Contains(string(inputJSON), `"properties"`) {
			t.Errorf("tool %q inputSchema lacks properties: %s (%v)", tool.Name, inputJSON, marshalErr)
		}

		outputJSON, marshalErr := json.Marshal(tool.OutputSchema)
		if marshalErr != nil || !strings.Contains(string(outputJSON), `"properties"`) {
			t.Errorf("tool %q outputSchema lacks properties: %s (%v)", tool.Name, outputJSON, marshalErr)
		}

		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q missing ReadOnlyHint", tool.Name)
		}
		if !strings.Contains(tool.Description, "workspace is required") {
			t.Errorf("tool %q description does not state workspace is required: %q", tool.Name, tool.Description)
		}
	}
}

func TestListRepositoriesToolCall(t *testing.T) {
	t.Parallel()

	session, cleanup := newTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/repositories/evotor" {
			t.Errorf("path = %q, want /2.0/repositories/evotor", r.URL.Path)
		}
		if got := r.URL.Query().Get("pagelen"); got != "2" {
			t.Errorf("pagelen = %q, want 2", got)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Errorf("page = %q, want 1", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(repositoryListFixture))
	}, repos.Config{})
	defer cleanup()

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "list_repositories",
		Arguments: map[string]any{"workspace": "evotor", "pagelen": 2, "page": 1},
	})
	if err != nil {
		t.Fatalf("call list_repositories: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error result: %s", resultText(t, result))
	}

	out := decodeStructured[listRepositoriesWire](t, result)
	if out.Size != 42 || out.Page != 1 || out.Pagelen != 2 || out.HasMore {
		t.Fatalf("envelope = %+v, want size 42 page 1 pagelen 2 has_more false", out)
	}
	if len(out.Repositories) != 1 {
		t.Fatalf("repositories = %d, want 1", len(out.Repositories))
	}

	row := out.Repositories[0]
	if row.Slug != "evotorretail" || row.FullName != "evotor/evotorretail" || !row.IsPrivate ||
		row.Language != "Kotlin" || row.MainBranch != "master" ||
		row.HTMLURL != "https://bitbucket.org/evotor/evotorretail" {
		t.Fatalf("repository row decoded wrong: %+v", row)
	}
}

func TestGetRepositoryToolCall(t *testing.T) {
	t.Parallel()

	session, cleanup := newTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/repositories/evotor/evotorretail" {
			t.Errorf("path = %q, want /2.0/repositories/evotor/evotorretail", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(repositoryFixture))
	}, repos.Config{})
	defer cleanup()

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "get_repository",
		Arguments: map[string]any{"workspace": "evotor", "repo_slug": "evotorretail"},
	})
	if err != nil {
		t.Fatalf("call get_repository: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error result: %s", resultText(t, result))
	}

	out := decodeStructured[getRepositoryWire](t, result)
	repo := out.Repository
	if repo.Slug != "evotorretail" || repo.MainBranch != "master" || repo.Language != "Kotlin" {
		t.Fatalf("repository decoded wrong: %+v", repo)
	}
	if len(repo.CloneURLs) != 2 || repo.CloneURLs[0].Name != "https" ||
		repo.CloneURLs[1].Href != "git@bitbucket.org:evotor/evotorretail.git" {
		t.Fatalf("clone urls decoded wrong: %+v", repo.CloneURLs)
	}
}

func TestToolValidationErrorsNeverCallUpstream(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	// Cleanups run after all (parallel) subtests complete, so the counter
	// read here sees every subtest's upstream traffic.
	t.Cleanup(func() {
		if got := calls.Load(); got != 0 {
			t.Errorf("upstream calls = %d, want 0 for validation failures", got)
		}
	})

	handler := func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{"missing workspace", map[string]any{}, "workspace is required"},
		{
			"pagelen too large",
			map[string]any{"workspace": "evotor", "pagelen": 101},
			"pagelen must be between 1 and 100",
		},
		{"invalid role", map[string]any{"workspace": "evotor", "role": "superuser"}, "role must be one of"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			session, cleanup := newTestSession(t, handler, repos.Config{})
			defer cleanup()

			result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      "list_repositories",
				Arguments: tt.args,
			})
			if err != nil {
				t.Fatalf("call list_repositories: %v", err)
			}
			if !result.IsError {
				t.Fatalf("expected error result, got structured content %v", result.StructuredContent)
			}
			if got := resultText(t, result); !strings.Contains(got, tt.want) {
				t.Fatalf("error text = %q, want substring %q", got, tt.want)
			}
		})
	}
}

func TestUpstreamNotFoundMapsToErrorResult(t *testing.T) {
	t.Parallel()

	session, cleanup := newTestSession(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"error","error":{"message":"Repository not found"}}`))
	}, repos.Config{})
	defer cleanup()

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "get_repository",
		Arguments: map[string]any{"workspace": "evotor", "repo_slug": "nosuchrepo"},
	})
	if err != nil {
		t.Fatalf("call get_repository: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error result for upstream 404")
	}
	if got := resultText(t, result); !strings.Contains(got, "not found") {
		t.Fatalf("error text = %q, want substring %q", got, "not found")
	}
}

func TestDefaultWorkspaceUsedWhenOmitted(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex

	var paths []string

	session, cleanup := newTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/evotorretail") {
			_, _ = w.Write([]byte(repositoryFixture))
			return
		}
		_, _ = w.Write([]byte(repositoryListFixture))
	}, repos.Config{DefaultWorkspace: "otherws"})
	defer cleanup()

	// Tool descriptions reflect the configured default workspace.
	tools, err := session.ListTools(context.Background(), &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	for _, tool := range tools.Tools {
		if !strings.Contains(tool.Description, `"otherws"`) {
			t.Errorf("tool %q description does not name the default workspace: %q", tool.Name, tool.Description)
		}
	}

	call := func(name string, args map[string]any) {
		t.Helper()

		result, callErr := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
		if callErr != nil {
			t.Fatalf("call %s: %v", name, callErr)
		}
		if result.IsError {
			t.Fatalf("call %s: unexpected error result: %s", name, resultText(t, result))
		}
	}

	// Omitted workspace falls back to the configured default for both tools.
	call("list_repositories", map[string]any{})
	call("get_repository", map[string]any{"repo_slug": "evotorretail"})

	// An explicit workspace still wins over the default.
	call("list_repositories", map[string]any{"workspace": "evotor"})
	call("get_repository", map[string]any{"workspace": "evotor", "repo_slug": "evotorretail"})

	// An empty workspace counts as omitted and falls back to the default.
	call("list_repositories", map[string]any{"workspace": ""})
	call("get_repository", map[string]any{"workspace": "", "repo_slug": "evotorretail"})

	mu.Lock()
	defer mu.Unlock()

	want := []string{
		"/2.0/repositories/otherws",
		"/2.0/repositories/otherws/evotorretail",
		"/2.0/repositories/evotor",
		"/2.0/repositories/evotor/evotorretail",
		"/2.0/repositories/otherws",
		"/2.0/repositories/otherws/evotorretail",
	}
	if len(paths) != len(want) {
		t.Fatalf("upstream paths = %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("path[%d] = %q, want %q", i, paths[i], want[i])
		}
	}
}
