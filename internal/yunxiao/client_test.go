package yunxiao

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeTokens struct {
	token     string
	refreshed bool
}

func (f *fakeTokens) AccessToken(ctx context.Context) (string, error) { return f.token, nil }
func (f *fakeTokens) ForceRefresh(ctx context.Context) (string, error) {
	f.refreshed = true
	f.token = "fresh"
	return f.token, nil
}

func TestListPipelinesParsesHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oapi/v1/flow/organizations/org-1/pipelines" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("pipelineName") != "构建" || r.URL.Query().Get("perPage") != "30" || r.URL.Query().Get("page") != "2" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		if r.Header.Get("x-yunxiao-token") != "tok" {
			t.Errorf("missing token header")
		}
		w.Header().Set("x-total", "45")
		w.Header().Set("x-total-pages", "2")
		_, _ = w.Write([]byte(`[{"pipelineId":1,"pipelineName":"构建","createAccountId":"u1","createTime":1729178040000}]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, &fakeTokens{token: "tok"}, srv.Client())
	page, err := c.ListPipelines(context.Background(), "org-1", "构建", 2, 100)
	if err != nil {
		t.Fatalf("ListPipelines: %v", err)
	}
	if page.Total != 45 || page.TotalPages != 2 || page.PerPage != 30 || len(page.Items) != 1 || page.Items[0].PipelineID != 1 {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestListOrganizationsRefreshesOn401(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/oapi/v1/platform/organizations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-yunxiao-token") == "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errorCode":"InvalidToken","errorMessage":"token invalid"}`))
			return
		}
		_, _ = w.Write([]byte(`[{"id":"org-1","name":"研发","description":"d"}]`))
	}))
	defer srv.Close()

	tokens := &fakeTokens{token: "tok"}
	c := NewClient(srv.URL, tokens, srv.Client())
	orgs, err := c.ListOrganizations(context.Background())
	if err != nil {
		t.Fatalf("ListOrganizations: %v", err)
	}
	if !tokens.refreshed || calls != 2 || len(orgs) != 1 || orgs[0].ID != "org-1" || orgs[0].Name != "研发" {
		t.Fatalf("unexpected result: refreshed=%v calls=%d orgs=%+v", tokens.refreshed, calls, orgs)
	}
}

func TestAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errorCode":"InvalidOrganization.NotFound","errorMessage":"组织不存在"}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, &fakeTokens{token: "tok"}, srv.Client())
	_, err := c.ListOrganizations(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "InvalidOrganization.NotFound" || apiErr.Message != "组织不存在" {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = time.Now()
}
