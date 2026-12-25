package repos

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/tool"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
)

const (
	roleOwner       = "owner"
	roleAdmin       = "admin"
	roleContributor = "contributor"
	roleMember      = "member"
	pagelenMin      = 1
	pagelenMax      = 100
	pageMin         = 1
	defaultPagelen  = 25
	defaultPage     = 1
)

type listRepositoriesInput struct {
	Workspace *string `json:"workspace,omitempty" jsonschema:"Bitbucket workspace slug, e.g. evotor; empty uses the configured default workspace"`
	Q         *string `json:"q,omitempty"         jsonschema:"filter expression, e.g. name~\"retail\"; empty returns all repositories"`
	Role      *string `json:"role,omitempty"      jsonschema:"filter by access role: owner, admin, contributor or member; empty returns all roles"`
	Sort      *string `json:"sort,omitempty"      jsonschema:"sort order, e.g. -updated_on (newest first) or name; empty uses the API default"`
	Pagelen   *int    `json:"pagelen,omitempty"   jsonschema:"page size between 1 and 100; empty uses 25"`
	Page      *int    `json:"page,omitempty"      jsonschema:"page number, at least 1; empty uses 1"`
}

// Validate rejects invalid list_repositories input before any HTTP call. Empty
// optional strings mean "absent" and are accepted. The workspace itself is
// resolved against the configured default by the handler.
func (in listRepositoriesInput) Validate() string {
	if in.Role != nil && *in.Role != "" &&
		*in.Role != roleOwner && *in.Role != roleAdmin &&
		*in.Role != roleContributor && *in.Role != roleMember {
		return "role must be one of owner, admin, contributor, member"
	}
	if in.Pagelen != nil && (*in.Pagelen < pagelenMin || *in.Pagelen > pagelenMax) {
		return "pagelen must be between 1 and 100"
	}
	if in.Page != nil && *in.Page < pageMin {
		return "page must be at least 1"
	}

	return ""
}

// repositorySummary is the light repository row returned by list_repositories.
type repositorySummary struct {
	FullName    string `json:"full_name"             jsonschema:"workspace/slug identifier"`
	Name        string `json:"name"                  jsonschema:"repository display name"`
	Slug        string `json:"slug"                  jsonschema:"URL slug within the workspace"`
	Description string `json:"description,omitempty" jsonschema:"repository description"`
	IsPrivate   bool   `json:"is_private"            jsonschema:"true when the repository is private"`
	Language    string `json:"language,omitempty"    jsonschema:"primary language, e.g. Kotlin"`
	MainBranch  string `json:"main_branch,omitempty" jsonschema:"default branch name"`
	UpdatedOn   string `json:"updated_on,omitempty"  jsonschema:"last update time (RFC3339)"`
	HTMLURL     string `json:"html_url,omitempty"    jsonschema:"Bitbucket web URL"`
}

// repositoryDetail embeds the summary and adds clone URLs, SCM and creation time.
type repositoryDetail struct {
	repositorySummary

	CreatedOn string     `json:"created_on,omitempty" jsonschema:"creation time (RFC3339)"`
	SCM       string     `json:"scm,omitempty"        jsonschema:"source control type, e.g. git"`
	CloneURLs []cloneURL `json:"clone_urls"           jsonschema:"clone URLs by name (ssh, https)"`
}

// cloneURL is one clone link in repositoryDetail.
type cloneURL struct {
	Name string `json:"name" jsonschema:"clone link name, e.g. ssh or https"`
	Href string `json:"href" jsonschema:"clone URL"`
}

type listRepositoriesOutput struct {
	Page         int                 `json:"page"         jsonschema:"page returned"`
	Pagelen      int                 `json:"pagelen"      jsonschema:"page size used"`
	Size         int                 `json:"size"         jsonschema:"total repositories matching the filters"`
	HasMore      bool                `json:"has_more"     jsonschema:"true when another page exists; increment page to fetch it"`
	Repositories []repositorySummary `json:"repositories" jsonschema:"page of repository summaries; use get_repository for clone URLs"`
}

func (t *Tool) registerListRepositories(server *mcp.Server) {
	const title = "List repositories"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "List Bitbucket repositories in a workspace with optional filters by name query (q), " +
			"access role and sort, paginated." + t.workspaceHint() +
			" Returns summaries (slug, full_name, main branch, language, updated_on, html_url); use get_repository for clone URLs. role accepts owner, admin, contributor " +
			"or member; pagelen is 1-100 (default 25); page starts at 1.",
		InputSchema:  nil,
		Name:         "list_repositories",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleListRepositories)
}

func (t *Tool) handleListRepositories(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in listRepositoriesInput,
) (*mcp.CallToolResult, listRepositoriesOutput, error) {
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), listRepositoriesOutput{
			Page:         0,
			Pagelen:      0,
			Size:         0,
			HasMore:      false,
			Repositories: nil,
		}, nil
	}

	workspace := t.resolveWorkspace(in.Workspace)
	if workspace == "" {
		return toolerr.Error(
			"workspace is required; pass workspace explicitly or configure a default workspace",
		), listRepositoriesOutput{
			Page:         0,
			Pagelen:      0,
			Size:         0,
			HasMore:      false,
			Repositories: nil,
		}, nil
	}

	page := in.Page
	if page == nil {
		page = new(defaultPage)
	}

	pagelen := in.Pagelen
	if pagelen == nil {
		pagelen = new(defaultPagelen)
	}

	result, err := t.client.ListRepositories(ctx, workspace, bitbucket.RepositoryListQuery{
		PaginationOptions: bitbucket.PaginationOptions{
			Page:    page,
			Pagelen: pagelen,
		},
		Q:    in.Q,
		Role: in.Role,
		Sort: in.Sort,
	})
	if err != nil {
		return toolerr.Error(describe(err)), listRepositoriesOutput{
			Page:         0,
			Pagelen:      0,
			Size:         0,
			HasMore:      false,
			Repositories: nil,
		}, nil
	}

	rows := make([]repositorySummary, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, newRepositorySummary(item))
	}

	return nil, listRepositoriesOutput{
		Page:         result.Page,
		Pagelen:      result.Pagelen,
		Size:         result.Size,
		HasMore:      result.HasNext,
		Repositories: rows,
	}, nil
}
