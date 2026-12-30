package store

import "testing"

func TestStorePipelinesRunsBatches(t *testing.T) {
	st, err := Open(t.TempDir() + "/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.UpsertPipelines("o1", []PipelineRecord{{PipelineID: 1, Name: "a"}, {PipelineID: 2, Name: "b", Tags: []string{"核心"}}}); err != nil {
		t.Fatal(err)
	}
	list, _ := st.ListPipelines("o1")
	if len(list) != 2 || list[0].Name != "a" {
		t.Fatalf("list=%+v", list)
	}
	if err := st.UpdatePipelineMeta("o1", 2, 9, "发版", 2, "正式", "PIPELINEASCODE", `["核心","发版"]`); err != nil {
		t.Fatal(err)
	}
	p, ok, _ := st.GetPipeline("o1", 2)
	if !ok || p.GroupName != "发版" || p.EnvName != "正式" || len(p.Tags) != 2 {
		t.Fatalf("p=%+v", p)
	}
	if err := st.UpsertRuns("o1", []RunRecord{{PipelineID: 1, RunID: 10, Status: "FAIL"}, {PipelineID: 1, RunID: 11, Status: "RUNNING"}}); err != nil {
		t.Fatal(err)
	}
	latest, ok, _ := st.LatestRun("o1", 1)
	if !ok || latest.RunID != 11 || latest.Status != "RUNNING" {
		t.Fatalf("latest=%+v", latest)
	}
	if err := st.UpdateRunBranch("o1", 1, 11, "master", "abc"); err != nil {
		t.Fatal(err)
	}
	latest, _, _ = st.LatestRun("o1", 1)
	if latest.Branch != "master" || latest.CommitID != "abc" {
		t.Fatalf("branch=%+v", latest)
	}
	st.AddAudit("run", "pipeline=1", "x", "ok")
	logs, _ := st.ListAudit(10)
	if len(logs) != 1 || logs[0].Action != "run" {
		t.Fatalf("logs=%+v", logs)
	}
}
