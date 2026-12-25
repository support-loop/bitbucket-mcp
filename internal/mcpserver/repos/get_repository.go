package repos

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/tool"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/toolerr"
)

type getRepositoryInput struct {
	Workspace *string `json:"workspace,omitempty" jsonschema:"Bitbucket workspace slug, e.g. evotor; empty uses the configured default workspace"`
	RepoSlug  string  `json:"repo_slug"           jsonschema:"repository URL slug within the workspace"`
}

// Validate rejects invalid get_repository input before any HTTP call. The
// workspace itself is resolved against the configured default by the handler.
func (in getRepositoryInput) Validate() string {
	if in.RepoSlug == "" {
		return "repo_slug is required"
	}

	return ""
}

type getRepositoryOutput struct {
	Repository repositoryDetail `json:"repository" jsonschema:"repository detail including clone URLs and main branch"`
}

func (t *Tool) registerGetRepository(server *mcp.Server) {
	const title = "Get repository"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get one Bitbucket repository by workspace and slug, including its clone URLs (SSH/HTTPS), " +
			"main branch, language and timestamps." + t.workspaceHint() +
			" Use the clone URLs to clone locally; this server never clones.",
		InputSchema:  nil,
		Name:         "get_repository",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetRepository)
}

func (t *Tool) handleGetRepository(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getRepositoryInput,
) (*mcp.CallToolResult, getRepositoryOutput, error) {
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), getRepositoryOutput{Repository: zeroRepositoryDetail()}, nil
	}

	workspace := t.resolveWorkspace(in.Workspace)
	if workspace == "" {
		return toolerr.Error(
			"workspace is required; pass workspace explicitly or configure a default workspace",
		), getRepositoryOutput{
			Repository: zeroRepositoryDetail(),
		}, nil
	}

	repository, err := t.client.GetRepository(ctx, workspace, in.RepoSlug)
	if err != nil {
		return toolerr.Error(describe(err)), getRepositoryOutput{Repository: zeroRepositoryDetail()}, nil
	}

	return nil, getRepositoryOutput{Repository: newRepositoryDetail(repository)}, nil
}

// zeroRepositoryDetail is the empty output named return for error results; the
// SDK ignores the typed output when the handler returns a non-nil result.
func zeroRepositoryDetail() repositoryDetail {
	return repositoryDetail{
		repositorySummary: repositorySummary{
			FullName:    "",
			Name:        "",
			Slug:        "",
			Description: "",
			IsPrivate:   false,
			Language:    "",
			MainBranch:  "",
			UpdatedOn:   "",
			HTMLURL:     "",
		},
		CreatedOn: "",
		SCM:       "",
		CloneURLs: nil,
	}
}
