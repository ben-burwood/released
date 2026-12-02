package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(srv *httptest.Server) *Client {
	return &Client{token: "test-token", baseURL: srv.URL, assetsURL: srv.URL + "/assets/", http: srv.Client()}
}

func TestUnauthenticatedClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, ok := r.Header["Authorization"]; ok {
			t.Errorf("Authorization sent without a token: %q", got)
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			t.Errorf("asset resolved without a token: %s", r.URL.Path)
		}
		fmt.Fprint(w, `[{"tag_name":"v1"}]`)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	c.token = ""
	if c.Authenticated() {
		t.Fatal("Authenticated() = true without a token")
	}
	if _, err := c.ListReleases(context.Background(), "o/r"); err != nil {
		t.Fatal(err)
	}
	url, err := c.ResolveAsset(context.Background(), "abc-123")
	if err != nil || url != AssetURL("abc-123") {
		t.Errorf("ResolveAsset = %q, %v; want original URL", url, err)
	}
}

func TestListReleasesFollowsPagination(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"tag_name":"v1"}]`)
			return
		}
		w.Header().Set("Link", fmt.Sprintf(`<%s/repos/o/r/releases?per_page=100&page=2>; rel="next", <%[1]s/x>; rel="last"`, srv.URL))
		fmt.Fprint(w, `[{"tag_name":"v2","name":"Two","author":{"login":"me"}}]`)
	}))
	defer srv.Close()

	releases, err := newTestClient(srv).ListReleases(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	if len(releases) != 2 || releases[0].TagName != "v2" || releases[1].TagName != "v1" {
		t.Fatalf("releases = %+v", releases)
	}
	if releases[0].Author.Login != "me" || releases[1].Author != nil {
		t.Errorf("authors = %+v, %+v", releases[0].Author, releases[1].Author)
	}
}

func TestListReleasesError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := newTestClient(srv).ListReleases(context.Background(), "o/r"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err = %v", err)
	}
}

func TestNextLink(t *testing.T) {
	for header, want := range map[string]string{
		"": "",
		`<https://a/x?page=3>; rel="next", <https://a/x?page=9>; rel="last"`:  "https://a/x?page=3",
		`<https://a/x?page=1>; rel="prev", <https://a/x?page=1>; rel="first"`: "",
	} {
		if got := nextLink(header); got != want {
			t.Errorf("nextLink(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestResolveAsset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Path == "/assets/abc-123" {
			http.Redirect(w, r, "https://signed.example/abc", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	c := newTestClient(srv)

	if got, err := c.ResolveAsset(context.Background(), "abc-123"); err != nil || got != "https://signed.example/abc" {
		t.Errorf("ResolveAsset = %q, %v", got, err)
	}
	if _, err := c.ResolveAsset(context.Background(), "def"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("ResolveAsset(missing) err = %v", err)
	}
	if _, err := c.ResolveAsset(context.Background(), "../etc"); !errors.Is(err, ErrInvalidAssetID) {
		t.Errorf("ResolveAsset(invalid) err = %v", err)
	}
}
