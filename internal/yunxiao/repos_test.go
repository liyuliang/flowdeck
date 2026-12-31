package yunxiao

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRepositoriesAndNamespaces(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/namespaces"):
			_, _ = w.Write([]byte(`[{"id":1,"name":"platform","fullPath":"nimbus/platform"}]`))
		case strings.HasSuffix(r.URL.Path, "/groups/1/repositories"):
			_, _ = w.Write([]byte(`[{"id":10,"name":"order-api","pathWithNamespace":"nimbus/platform/order-api"}]`))
		case strings.HasSuffix(r.URL.Path, "/branches"):
			_, _ = w.Write([]byte(`[{"name":"master"}]`))
		default:
			_, _ = w.Write([]byte(`[{"id":10,"name":"order-api","pathWithNamespace":"nimbus/platform/order-api","accessLevel":30}]`))
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL, staticToken("tok"), srv.Client())
	ctx := context.Background()
	repos, err := c.ListRepositories(ctx, "org1", 1, 100, "last_activity_at", "desc")
	if err != nil || len(repos) != 1 || repos[0].ID != 10 {
		t.Fatalf("ListRepositories = %+v, %v", repos, err)
	}
	ns, err := c.ListNamespaces(ctx, "org1", 1, 100)
	if err != nil || len(ns) != 1 || ns[0].FullPath != "nimbus/platform" {
		t.Fatalf("ListNamespaces = %+v, %v", ns, err)
	}
	inGroup, err := c.ListGroupRepositories(ctx, "org1", 1, 1, 100)
	if err != nil || len(inGroup) != 1 {
		t.Fatalf("ListGroupRepositories = %+v, %v", inGroup, err)
	}
	refs, err := c.ListRefs(ctx, "org1", 10, "branches", "", 1, 100)
	if err != nil || len(refs) != 1 || refs[0].Name != "master" {
		t.Fatalf("ListRefs = %+v, %v", refs, err)
	}
	for _, p := range paths {
		if !strings.HasPrefix(p, "/oapi/v1/codeup/organizations/org1") {
			t.Errorf("unexpected path %s", p)
		}
	}
}

type staticToken string

func (s staticToken) AccessToken(context.Context) (string, error)    { return string(s), nil }
func (s staticToken) ForceRefresh(context.Context) (string, error)   { return string(s), nil }

func TestExtractDerivedEdges(t *testing.T) {
	detail := &PipelineDetail{
		ID: 100,
		PipelineConfig: PipelineConfig{
			Flow: `steps:
  - plugin: trigger
    pipelineId: 200`,
			Settings: `{"runningPipelineArtifacts":{"flow://300":"1"}}`,
			Sources:  []byte(`[{"sign":"code","data":{"repo":"https://codeup.aliyun.com/org/g/order.git","branch":"master","serviceConnectionId":"sc1"}}]`),
			Triggers: []byte(`[{"codeSource":{"point":"https://codeup.aliyun.com/org/g/hook.git"}}]`),
		},
	}
	edges, repos := ExtractDerivedEdges(detail)
	if len(edges) != 2 {
		t.Fatalf("edges = %+v, want 2", edges)
	}
	kinds := map[int64]string{}
	for _, e := range edges {
		kinds[e.ToPipelineID] = e.RelationType
	}
	if kinds[200] != "trigger" || kinds[300] != "artifact" {
		t.Errorf("unexpected edge types: %+v", kinds)
	}
	if len(repos) != 2 || repos[0].DefaultBranch != "master" {
		t.Errorf("repos = %+v", repos)
	}
}
