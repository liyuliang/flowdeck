package store

import (
	"testing"

	"flowdeck/internal/tagging"
)

func TestTagsAndReleases(t *testing.T) {
	st, err := Open(t.TempDir() + "/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	_ = st.UpsertPipelines("o1", []PipelineRecord{{PipelineID: 1, Name: "order-api-prod"}, {PipelineID: 2, Name: "order-api-dev"}})
	if err := st.ApplyAutoTags("o1", 1, tagging.NameTags("order-api-prod")); err != nil {
		t.Fatal(err)
	}
	tags, _ := st.ListPipelineTags("o1", 1)
	if len(tags) != 1 || tags[0].Tag != "prod" || tags[0].Source != "auto" || tags[0].State != "active" {
		t.Fatalf("tags=%+v", tags)
	}
	// 人工取消后重算不会加回
	if err := st.RemoveTag("o1", 1, "prod"); err != nil {
		t.Fatal(err)
	}
	_ = st.ApplyAutoTags("o1", 1, tagging.NameTags("order-api-prod"))
	tags, _ = st.ListPipelineTags("o1", 1)
	if tags[0].State != "suppressed" {
		t.Fatalf("expected suppressed: %+v", tags)
	}
	sum, _ := st.ListTagSummaries("o1")
	if len(sum) != 0 {
		t.Fatalf("summary should be empty: %+v", sum)
	}
	// 恢复
	_ = st.RestoreAutoTag("o1", 1, "prod")
	sum, _ = st.ListTagSummaries("o1")
	if len(sum) != 1 || sum[0].Tag != "prod" || sum[0].Count != 1 {
		t.Fatalf("sum=%+v", sum)
	}
	// 手动标签
	if err := st.AddManualTag("o1", 2, "核心"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddManualTag("o1", 2, "prod"); err != nil {
		t.Fatal(err)
	}
	tags2, _ := st.ListPipelineTags("o1", 2)
	if len(tags2) != 2 {
		t.Fatalf("tags2=%+v", tags2)
	}
	// 发版记录
	if err := st.UpsertRelease("o1", ReleaseRecord{PipelineID: 1, RunID: 10, Version: "v1.2.3", RefType: "tag", CommitID: "abc123", Status: "SUCCESS", StartedAt: 2000}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertRelease("o1", ReleaseRecord{PipelineID: 1, RunID: 11, Version: "master", RefType: "branch", CommitID: "def456", Status: "SUCCESS", StartedAt: 3000}); err != nil {
		t.Fatal(err)
	}
	rel, _ := st.ListReleases("o1", 1, 10)
	if len(rel) != 2 || rel[0].RunID != 11 || rel[1].Version != "v1.2.3" {
		t.Fatalf("rel=%+v", rel)
	}
	ex, _ := st.ReleaseRunIDs("o1", 1)
	if !ex[10] || !ex[11] {
		t.Fatalf("existing=%v", ex)
	}
}
