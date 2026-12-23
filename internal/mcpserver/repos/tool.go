// Package repos implements the repository read tools over the Bitbucket client.
package repos

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/bitbucketerr"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
)

// Tool registers the repository read tools on an MCP server.
type Tool struct {
	client *bitbucket.Client
}

// New builds the repositories tool group on top of the shared Bitbucket client.
func New(client *bitbucket.Client) *Tool {
	return &Tool{client: client}
}

// Register adds every repository tool to the server.
func (t *Tool) Register(server *mcp.Server) {
	t.registerListRepositories(server)
	t.registerGetRepository(server)
}

// describe maps the Bitbucket error taxonomy to a model-facing message.
// Tool handlers return it inside an IsError result; the Go error channel
// stays reserved for protocol failures.
func describe(err error) string {
	return toolerr.Describe(err, bitbucketerr.Taxonomy())
}

// newRepositorySummary maps the domain repository to the light list row.
func newRepositorySummary(item bitbucket.Repository) repositorySummary {
	return repositorySummary{
		FullName:    item.FullName,
		Name:        item.Name,
		Slug:        item.Slug,
		Description: item.Description,
		IsPrivate:   item.IsPrivate,
		Language:    item.Language,
		MainBranch:  item.MainBranch,
		UpdatedOn:   item.UpdatedOn,
		HTMLURL:     item.HTMLURL,
	}
}

// newRepositoryDetail maps the domain repository to the full detail row
// with clone URLs.
func newRepositoryDetail(item bitbucket.Repository) repositoryDetail {
	cloneURLs := make([]cloneURL, 0, len(item.CloneLinks))
	for _, link := range item.CloneLinks {
		cloneURLs = append(cloneURLs, cloneURL{Name: link.Name, Href: link.Href})
	}

	return repositoryDetail{
		repositorySummary: newRepositorySummary(item),
		CreatedOn:         item.CreatedOn,
		SCM:               item.SCM,
		CloneURLs:         cloneURLs,
	}
}
