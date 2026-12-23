package bitbucket

import (
	"net/url"
	"strconv"
)

// PaginationOptions carries the page-number pagination parameters shared by
// list endpoints. Nil fields are omitted from the query string.
type PaginationOptions struct {
	Page    *int
	Pagelen *int
}

// ToQuery renders the pagination parameters for the wire.
func (p PaginationOptions) ToQuery() url.Values {
	values := url.Values{}
	setQueryInt(values, "page", p.Page)
	setQueryInt(values, "pagelen", p.Pagelen)

	return values
}

// RepositoryListQuery holds the filter parameters of
// GET /2.0/repositories/{workspace}. Nil or empty fields are omitted.
type RepositoryListQuery struct {
	PaginationOptions

	Q    *string
	Role *string
	Sort *string
}

// ToQuery renders the query parameters for the wire.
func (q RepositoryListQuery) ToQuery() url.Values {
	values := q.PaginationOptions.ToQuery()
	setQueryString(values, "q", q.Q)
	setQueryString(values, "role", q.Role)
	setQueryString(values, "sort", q.Sort)

	return values
}

// listEnvelope is the paginated list response envelope shared by list endpoints.
type listEnvelope[T any] struct {
	Pagelen int    `json:"pagelen"`
	Page    int    `json:"page"`
	Size    int    `json:"size"`
	Next    string `json:"next"`
	Values  []T    `json:"values"`
}

// repositoryDTO is the wire shape of one Bitbucket repository object.
type repositoryDTO struct {
	UUID        string             `json:"uuid"`
	FullName    string             `json:"full_name"`
	Name        string             `json:"name"`
	Slug        string             `json:"slug"`
	Description string             `json:"description"`
	IsPrivate   bool               `json:"is_private"`
	Language    string             `json:"language"`
	SCM         string             `json:"scm"`
	CreatedOn   string             `json:"created_on"`
	UpdatedOn   string             `json:"updated_on"`
	Mainbranch  mainBranchDTO      `json:"mainbranch"`
	Links       repositoryLinksDTO `json:"links"`
}

// mainBranchDTO is the repository default-branch wire shape.
type mainBranchDTO struct {
	Name string `json:"name"`
}

// repositoryLinksDTO is the repository links wire shape.
type repositoryLinksDTO struct {
	HTML  linkDTO    `json:"html"`
	Clone []cloneDTO `json:"clone"`
}

// linkDTO is a single href-carrying link wire shape.
type linkDTO struct {
	Href string `json:"href"`
}

// cloneDTO is one clone link wire shape.
type cloneDTO struct {
	Href string `json:"href"`
	Name string `json:"name"`
}

func setQueryString(values url.Values, key string, value *string) {
	if value == nil || *value == "" {
		return
	}

	values.Set(key, *value)
}

func setQueryInt(values url.Values, key string, value *int) {
	if value == nil {
		return
	}

	values.Set(key, strconv.Itoa(*value))
}
