package bitbucket_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
)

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

	secondRepositoryFixture = `{
		"scm": "git",
		"type": "repository",
		"uuid": "{7a2b3c4d-5e6f-4a5b-8c9d-0e1f2a3b4c5d}",
		"links": {
			"clone": [
				{"name": "ssh", "href": "git@bitbucket.org:evotor/evotorlabeling.git"}
			],
			"html": {"href": "https://bitbucket.org/evotor/evotorlabeling"}
		},
		"slug": "evotorlabeling",
		"is_private": true,
		"name": "Evotor Labeling",
		"description": "",
		"mainbranch": {"type": "branch", "name": "main"},
		"created_on": "2021-03-04T05:06:07.000000+00:00",
		"updated_on": "2026-12-19T08:09:10.000000+00:00",
		"full_name": "evotor/evotorlabeling",
		"language": "Kotlin",
		"size": 654321
	}`
)

func TestListRepositoriesDecodesEnvelopeAndSendsQuery(t *testing.T) {
	t.Parallel()

	var gotQuery map[string]string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+secretMarker {
			t.Errorf("Authorization = %q, want Bearer token", got)
		}
		if r.URL.Path != "/2.0/repositories/evotor" {
			t.Errorf("path = %q, want /2.0/repositories/evotor", r.URL.Path)
		}

		gotQuery = map[string]string{}
		for key, values := range r.URL.Query() {
			if len(values) > 0 {
				gotQuery[key] = values[0]
			}
		}

		writeJSON(w, http.StatusOK, `{
			"pagelen": 2,
			"page": 1,
			"size": 42,
			"next": "https://api.bitbucket.org/2.0/repositories/evotor?page=2",
			"values": [`+repositoryFixture+`,`+secondRepositoryFixture+`]
		}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	result, err := client.ListRepositories(context.Background(), "evotor", bitbucket.RepositoryListQuery{
		PaginationOptions: bitbucket.PaginationOptions{
			Page:    new(1),
			Pagelen: new(2),
		},
		Q:    new(`name~"evotor"`),
		Role: new("member"),
		Sort: new("-updated_on"),
	})
	if err != nil {
		t.Fatalf("list repositories: %v", err)
	}

	if result.Size != 42 || result.Page != 1 || result.Pagelen != 2 || !result.HasNext {
		t.Fatalf("envelope = %+v, want size 42 page 1 pagelen 2 hasNext true", result)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(result.Items))
	}

	first := result.Items[0]
	if first.Slug != "evotorretail" || first.FullName != "evotor/evotorretail" ||
		first.Name != "Evotor Retail" || !first.IsPrivate || first.Language != "Kotlin" ||
		first.MainBranch != "master" || first.HTMLURL != "https://bitbucket.org/evotor/evotorretail" {
		t.Fatalf("first repository decoded wrong: %+v", first)
	}
	if len(first.CloneLinks) != 2 || first.CloneLinks[1].Name != "ssh" ||
		first.CloneLinks[1].Href != "git@bitbucket.org:evotor/evotorretail.git" {
		t.Fatalf("clone links decoded wrong: %+v", first.CloneLinks)
	}

	wantQuery := map[string]string{
		"page":    "1",
		"pagelen": "2",
		"q":       `name~"evotor"`,
		"role":    "member",
		"sort":    "-updated_on",
	}
	for key, want := range wantQuery {
		if gotQuery[key] != want {
			t.Errorf("query[%q] = %q, want %q", key, gotQuery[key], want)
		}
	}
}

func TestListRepositoriesLastPageHasNoNext(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{
			"pagelen": 25,
			"page": 3,
			"size": 42,
			"values": []
		}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	result, err := client.ListRepositories(context.Background(), "evotor", bitbucket.RepositoryListQuery{
		PaginationOptions: bitbucket.PaginationOptions{Page: new(3), Pagelen: new(25)},
	})
	if err != nil {
		t.Fatalf("list repositories: %v", err)
	}
	if result.HasNext || len(result.Items) != 0 {
		t.Fatalf("result = %+v, want empty last page", result)
	}
}

func TestGetRepositoryDecodesSingleObject(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/repositories/evotor/evotorretail" {
			t.Errorf("path = %q, want /2.0/repositories/evotor/evotorretail", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, repositoryFixture)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	repository, err := client.GetRepository(context.Background(), "evotor", "evotorretail")
	if err != nil {
		t.Fatalf("get repository: %v", err)
	}
	if repository.Slug != "evotorretail" || repository.MainBranch != "master" ||
		repository.Language != "Kotlin" || repository.SCM != "git" {
		t.Fatalf("repository decoded wrong: %+v", repository)
	}
	if len(repository.CloneLinks) != 2 || repository.CloneLinks[0].Name != "https" {
		t.Fatalf("clone links decoded wrong: %+v", repository.CloneLinks)
	}
}

func TestGetRepositoryNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, `{"type":"error","error":{"message":"Repository not found"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	_, err := client.GetRepository(context.Background(), "evotor", "nosuchrepo")
	if !errors.Is(err, bitbucket.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestListRepositoriesRejectsMissingEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"pagelen": 10, "page": 1, "size": 0}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	_, err := client.ListRepositories(context.Background(), "evotor", bitbucket.RepositoryListQuery{})
	if !errors.Is(err, bitbucket.ErrUpstream) {
		t.Fatalf("error = %v, want ErrUpstream for missing values envelope", err)
	}
}

func TestGetRepositoryRejectsEmptyBody(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	_, err := client.GetRepository(context.Background(), "evotor", "evotorretail")
	if !errors.Is(err, bitbucket.ErrUpstream) {
		t.Fatalf("error = %v, want ErrUpstream for empty repository body", err)
	}
}
