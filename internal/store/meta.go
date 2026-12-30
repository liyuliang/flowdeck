package store

// UpdatePipelineMeta 在获取详情后补全分组/环境/标签/类型。
func (s *Store) UpdatePipelineMeta(orgID string, id, groupID int64, groupName string, envID int64, envName, typ, tagsJSON string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE pipelines SET group_id=?, group_name=?, env_id=?, env_name=?, type=?, tags_json=? WHERE org_id=? AND pipeline_id=?`,
		groupID, groupName, envID, envName, typ, tagsJSON, orgID, id)
	return err
}

// UpdateRunBranch 补全运行的 branch / commit。
func (s *Store) UpdateRunBranch(orgID string, pipelineID, runID int64, branch, commit string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE pipeline_runs SET branch=?, commit_id=? WHERE org_id=? AND pipeline_id=? AND run_id=?`, branch, commit, orgID, pipelineID, runID)
	return err
}
