package yunxiao

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPipelineAndStartRun(t *testing.T) {
	var gotParams string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/oapi/v1/flow/organizations/org1/pipelines/12":
			_, _ = w.Write([]byte(`{"id":12,"name":"demo","pipelineConfig":{"settings":"{\"globalParams\":[{\"key\":\"envname\",\"runningConfig\":true,\"type\":\"multiple\",\"metaData\":\"[\\\"prod\\\"]\"}]}","sources":"[{\"sign\":\"repo_0\",\"type\":\"codeup\",\"data\":{\"branch\":\"master\",\"repo\":\"https://codeup.aliyun.com/o/r.git\"}}]"},"groupId":7,"envName":"日常"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/oapi/v1/flow/organizations/org1/pipelines/12/run":
			var body struct {
				Params string `json:"params"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotParams = body.Params
			_, _ = w.Write([]byte(`{"success":true,"pipelineRunId":99,"requestId":"x","errorCode":"","errorMessage":""}`))
		case r.Method == http.MethodPut && r.URL.Path == "/oapi/v1/flow/organizations/org1/pipelines/12/runs/99":
			_, _ = w.Write([]byte("true"))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL, &fakeTokens{token: "tok"}, srv.Client())
	d, err := c.GetPipeline(context.Background(), "org1", 12)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "demo" || d.GroupID != 7 || d.PipelineConfig.Settings == "" {
		t.Fatalf("detail=%+v", d)
	}
	rid, err := c.StartPipelineRun(context.Background(), "org1", 12, `{"envs":{"envname":"prod"}}`)
	if err != nil || rid != 99 {
		t.Fatalf("runId=%d err=%v", rid, err)
	}
	if gotParams != `{"envs":{"envname":"prod"}}` {
		t.Fatalf("params=%s", gotParams)
	}
	if err := c.UpdatePipelineRunStop(context.Background(), "org1", 12, 99); err != nil {
		t.Fatal(err)
	}
}

func TestStartRunAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":false,"errorCode":"InvalidPipeline.NotFound","errorMessage":"流水线不存在"}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, &fakeTokens{token: "tok"}, srv.Client())
	_, err := c.StartPipelineRun(context.Background(), "org1", 1, "{}")
	var ae *APIError
	if err == nil || !errors.As(err, &ae) || ae.Code != "InvalidPipeline.NotFound" {
		t.Fatalf("err=%v", err)
	}
}
