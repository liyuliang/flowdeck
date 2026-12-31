package store

import (
	"path/filepath"
	"testing"
)

func TestP2ReposAndRelations(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.UpsertCodeGroups("org1", []NamespaceRecord{
		{GroupID: 1, Name: "platform", FullPath: "nimbus/platform"},
		{GroupID: 2, ParentID: 1, Name: "core", FullPath: "nimbus/platform/core"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertRepositories("org1", []RepositoryRecord{
		{RepoID: 10, Name: "order-api", Path: "nimbus/platform/core/order-api", AccessLevel: 30, NamespaceID: 2},
		{RepoID: 11, Name: "legacy", Path: "nimbus/legacy", AccessLevel: 20, Archived: true},
	}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListRepositories("org1")
	if err != nil || len(list) != 2 {
		t.Fatalf("ListRepositories = %+v, %v", list, err)
	}
	if err := s.ToggleRepositoryFavorite("org1", 10, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRepositoryLocalPath("org1", 10, `D:\work\order`); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListRepositories("org1")
	var got *RepositoryRecord
	for i := range list {
		if list[i].RepoID == 10 {
			got = &list[i]
		}
	}
	if got == nil || !got.Fav || got.LocalPath != `D:\work\order` {
		t.Errorf("favorite/path not persisted: %+v", got)
	}
	groups, err := s.ListCodeGroups("org1")
	if err != nil || len(groups) != 2 {
		t.Fatalf("ListCodeGroups = %+v, %v", groups, err)
	}
	if err := s.ReplaceRepoPipelines("org1", []RepoPipelineRecord{
		{RepoKey: "nimbus/platform/core/order-api", PipelineID: 100, RelationType: "source"},
	}); err != nil {
		t.Fatal(err)
	}
	links, err := s.ListRepoPipelines("org1")
	if err != nil || len(links) != 1 || links[0].PipelineID != 100 {
		t.Fatalf("ListRepoPipelines = %+v, %v", links, err)
	}
	if err := s.ReplaceRelations("org1", []RelationRecord{
		{FromPipelineID: 100, ToPipelineID: 200, RelationType: "trigger", Confidence: "medium"},
	}); err != nil {
		t.Fatal(err)
	}
	rels, err := s.ListRelations("org1")
	if err != nil || len(rels) != 1 || rels[0].ToPipelineID != 200 {
		t.Fatalf("ListRelations = %+v, %v", rels, err)
	}
	if err := s.ReplaceRelations("org1", nil); err != nil {
		t.Fatal(err)
	}
	rels, _ = s.ListRelations("org1")
	if len(rels) != 0 {
		t.Errorf("relations not cleared: %+v", rels)
	}
}
