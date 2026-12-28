package bitbucket

import "time"

// RateLimitInfo carries the quota hint attached to a 429 response.
type RateLimitInfo struct {
	RetryAfter time.Duration
}

// ListResult is one page of a paginated list endpoint response.
type ListResult[T any] struct {
	Items     []T
	Size      int
	Page      int
	Pagelen   int
	HasNext   bool
	RateLimit RateLimitInfo
}

// CloneLink is one clone URL of a repository.
type CloneLink struct {
	Name string
	Href string
}

// Repository is the domain view of a Bitbucket repository.
type Repository struct {
	UUID        string
	FullName    string
	Name        string
	Slug        string
	Description string
	IsPrivate   bool
	Language    string
	SCM         string
	MainBranch  string
	CreatedOn   string
	UpdatedOn   string
	HTMLURL     string
	CloneLinks  []CloneLink
}

// newRepository maps the wire repository to the domain view.
func newRepository(dto repositoryDTO) Repository {
	cloneLinks := make([]CloneLink, 0, len(dto.Links.Clone))
	for _, link := range dto.Links.Clone {
		cloneLinks = append(cloneLinks, CloneLink{Name: link.Name, Href: link.Href})
	}

	return Repository{
		UUID:        dto.UUID,
		FullName:    dto.FullName,
		Name:        dto.Name,
		Slug:        dto.Slug,
		Description: dto.Description,
		IsPrivate:   dto.IsPrivate,
		Language:    dto.Language,
		SCM:         dto.SCM,
		MainBranch:  dto.Mainbranch.Name,
		CreatedOn:   dto.CreatedOn,
		UpdatedOn:   dto.UpdatedOn,
		HTMLURL:     dto.Links.HTML.Href,
		CloneLinks:  cloneLinks,
	}
}
