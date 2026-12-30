package yunxiao

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestActionableJobsAndActions(t *testing.T) {
	stages := json.RawMessage(`[{"index":0,"name":"构建","stageInfo":{"id":1,"name":"构建","status":"FAIL","jobs":[
		{"id":573217873,"jobSign":"stage_0-job_0","name":"编译","status":"FAIL","actions":[
			{"type":"LogPipelineJobRun","disable":false},
			{"type":"RetryPipelineJobRun","disable":false}
		]},
		{"id":573217874,"name":"无权限任务","status":"FAIL","actions":[
			{"type":"RetryPipelineJobRun","disable":true}
		]}
	]}},{"index":1,"name":"审批","stageInfo":{"id":2,"name":"审批","status":"WAITING","jobs":[
		{"id":574298974,"name":"发布卡点","status":"WAITING","startTime":1798000000000,"actions":[
			{"type":"PassPipelineValidate","disable":false,"params":{"validators":["u1"]}},
			{"type":"RefusePipelineValidate","disable":false,"params":{"validators":["u1"]}}
		]}
	]}}]`)
	d := &RunDetail{PipelineID: 12, PipelineRunID: 99, Stages: stages}
	jobs := ActionableJobs(d)
	if len(jobs) != 3 {
		t.Fatalf("expected 3 actionable jobs, got %d: %+v", len(jobs), jobs)
	}
	if jobs[0].Action != "RetryPipelineJobRun" || jobs[0].JobID != 573217873 || jobs[0].StageName != "构建" {
		t.Fatalf("unexpected first job: %+v", jobs[0])
	}
	if jobs[1].Action != "PassPipelineValidate" || jobs[1].JobID != 574298974 || jobs[1].Status != "WAITING" {
		t.Fatalf("unexpected pass job: %+v", jobs[1])
	}
	if jobs[2].Action != "RefusePipelineValidate" {
		t.Fatalf("unexpected refuse job: %+v", jobs[2])
	}
}

func TestJobActionRequests(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		buf := make([]byte, r.ContentLength)
		if r.ContentLength > 0 {
			_, _ = r.Body.Read(buf)
		}
		gotBody = string(buf)
		_, _ = w.Write([]byte(`true`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, &fakeTokens{token: "tok"}, srv.Client())
	ctx := context.Background()
	if err := c.RetryJob(ctx, "org1", 12, 99, 573217873); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPut || gotPath != "/oapi/v1/flow/organizations/org1/pipelines/12/pipelineRuns/99/jobs/573217873/retry" {
		t.Fatalf("retry: %s %s", gotMethod, gotPath)
	}
	if err := c.SkipJob(ctx, "org1", 12, 99, 573217873); err != nil || gotPath[len(gotPath)-4:] != "skip" {
		t.Fatalf("skip: %s %s %v", gotMethod, gotPath, err)
	}
	if err := c.StopJob(ctx, "org1", 12, 99, 573217873); err != nil || gotPath[len(gotPath)-4:] != "stop" {
		t.Fatalf("stop: %s %s %v", gotMethod, gotPath, err)
	}
	payload := json.RawMessage(`{"validators":["u1"]}`)
	if err := c.PassValidate(ctx, "org1", 12, 99, 574298974, payload); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath[len(gotPath)-4:] != "pass" || gotBody != `{"validators":["u1"]}` {
		t.Fatalf("pass: %s %s body=%s", gotMethod, gotPath, gotBody)
	}
	if err := c.RefuseValidate(ctx, "org1", 12, 99, 574298974, nil); err != nil {
		t.Fatal(err)
	}
	if gotBody != `{}` {
		t.Fatalf("refuse body=%s", gotBody)
	}
}
