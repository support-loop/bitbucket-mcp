package bitbucket

import (
	"context"
	"net/url"
)

// ListRepositories reads one page of repositories in a workspace:
// GET /2.0/repositories/{workspace}.
func (c *Client) ListRepositories(
	ctx context.Context,
	workspace string,
	q RepositoryListQuery,
) (ListResult[Repository], error) {
	path := "repositories/" + url.PathEscape(workspace)

	var envelope listEnvelope[repositoryDTO]

	info, err := c.doGet(ctx, withQuery(path, q.ToQuery()), &envelope)
	if err != nil {
		return ListResult[Repository]{}, err
	}

	items := make([]Repository, 0, len(envelope.Values))
	for _, dto := range envelope.Values {
		items = append(items, newRepository(dto))
	}

	return ListResult[Repository]{
		Items:     items,
		Size:      envelope.Size,
		Page:      envelope.Page,
		Pagelen:   envelope.Pagelen,
		HasNext:   envelope.Next != "",
		RateLimit: info,
	}, nil
}

// GetRepository reads a single repository:
// GET /2.0/repositories/{workspace}/{repo_slug}.
func (c *Client) GetRepository(ctx context.Context, workspace, repoSlug string) (Repository, error) {
	path := "repositories/" + url.PathEscape(workspace) + "/" + url.PathEscape(repoSlug)

	var dto repositoryDTO

	if _, err := c.doGet(ctx, path, &dto); err != nil {
		return Repository{}, err
	}

	return newRepository(dto), nil
}
