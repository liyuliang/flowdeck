package store

import (
	"strings"
	"time"

	"flowdeck/internal/tagging"
)

type PipelineTagView struct {
	Tag    string `json:"tag"`
	Source string `json:"source"` // auto / manual / both
	State  string `json:"state"`  // active / suppressed
	Reason string `json:"reason"`
}

type PipelineTagSummary struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type ReleaseRecord struct {
	PipelineID  int64  `json:"pipelineId"`
	RunID       int64  `json:"runId"`
	Version     string `json:"version"`
	RefType     string `json:"refType"`
	CommitID    string `json:"commitId"`
	RepoURL     string `json:"repoUrl"`
	Status      string `json:"status"`
	TriggerMode int    `json:"triggerMode"`
	Creator     string `json:"creator"`
	Comment     string `json:"comment"`
	StartedAt   int64  `json:"startedAt"`
	FinishedAt  int64  `json:"finishedAt"`
	FetchedAt   int64  `json:"fetchedAt"`
}

func (s *Store) migrateTagsReleases() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS pipeline_tags(
			org_id TEXT, pipeline_id INTEGER, tag TEXT, source TEXT, state TEXT, reason TEXT, updated_at INTEGER,
			PRIMARY KEY(org_id, pipeline_id, tag, source))`,
		`CREATE TABLE IF NOT EXISTS pipeline_releases(
			org_id TEXT, pipeline_id INTEGER, run_id INTEGER, version TEXT, ref_type TEXT, commit_id TEXT, repo_url TEXT,
			status TEXT, trigger_mode INTEGER, creator TEXT, comment TEXT, started_at INTEGER, finished_at INTEGER, fetched_at INTEGER,
			PRIMARY KEY(org_id, pipeline_id, run_id))`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

// ApplyAutoTags 应用自动标签候选：已取消（suppressed）的不自动恢复；不再命中的 active 自动标签移除。
func (s *Store) ApplyAutoTags(orgID string, pipelineID int64, matches []tagging.Match) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	cand := map[string]string{}
	for _, m := range matches {
		cand[m.Tag] = m.Reason
	}
	rows, err := s.db.Query(`SELECT tag, state FROM pipeline_tags WHERE org_id=? AND pipeline_id=? AND source='auto'`, orgID, pipelineID)
	if err != nil {
		return err
	}
	existing := map[string]string{}
	for rows.Next() {
		var tag, state string
		if err := rows.Scan(&tag, &state); err != nil {
			rows.Close()
			return err
		}
		existing[tag] = state
	}
	rows.Close()
	for tag, reason := range cand {
		state, ok := existing[tag]
		if !ok {
			if _, err := s.db.Exec(`INSERT INTO pipeline_tags(org_id,pipeline_id,tag,source,state,reason,updated_at) VALUES(?,?,?,?,?,?,?)`, orgID, pipelineID, tag, "auto", "active", reason, now); err != nil {
				return err
			}
			continue
		}
		if state == "active" {
			_, _ = s.db.Exec(`UPDATE pipeline_tags SET reason=?, updated_at=? WHERE org_id=? AND pipeline_id=? AND tag=? AND source='auto'`, reason, now, orgID, pipelineID, tag)
		}
	}
	for tag, state := range existing {
		if _, ok := cand[tag]; !ok && state == "active" {
			_, _ = s.db.Exec(`DELETE FROM pipeline_tags WHERE org_id=? AND pipeline_id=? AND tag=? AND source='auto'`, orgID, pipelineID, tag)
		}
	}
	return nil
}

// AddManualTag 添加手动标签；若该标签已有被取消的自动标签，保留取消记录（手动来源使其重新生效）。
func (s *Store) AddManualTag(orgID string, pipelineID int64, tag string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO pipeline_tags(org_id,pipeline_id,tag,source,state,reason,updated_at) VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(org_id,pipeline_id,tag,source) DO UPDATE SET state='active', updated_at=excluded.updated_at`, orgID, pipelineID, tag, "manual", "active", "", time.Now().UnixMilli())
	return err
}

// RemoveTag 移除标签：删除 manual 来源并取消 auto 来源（suppressed）。
func (s *Store) RemoveTag(orgID string, pipelineID int64, tag string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	if _, err := s.db.Exec(`DELETE FROM pipeline_tags WHERE org_id=? AND pipeline_id=? AND tag=? AND source='manual'`, orgID, pipelineID, tag); err != nil {
		return err
	}
	_, err := s.db.Exec(`UPDATE pipeline_tags SET state='suppressed', updated_at=? WHERE org_id=? AND pipeline_id=? AND tag=? AND source='auto'`, now, orgID, pipelineID, tag)
	return err
}

// RestoreAutoTag 恢复被人工取消的自动标签。
func (s *Store) RestoreAutoTag(orgID string, pipelineID int64, tag string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE pipeline_tags SET state='active', updated_at=? WHERE org_id=? AND pipeline_id=? AND tag=? AND source='auto'`, time.Now().UnixMilli(), orgID, pipelineID, tag)
	return err
}

func (s *Store) ListPipelineTags(orgID string, pipelineID int64) ([]PipelineTagView, error) {
	rows, err := s.db.Query(`SELECT tag, source, state, reason FROM pipeline_tags WHERE org_id=? AND pipeline_id=? ORDER BY tag, source`, orgID, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	agg := map[string]*PipelineTagView{}
	order := []string{}
	for rows.Next() {
		var tag, source, state, reason string
		if err := rows.Scan(&tag, &source, &state, &reason); err != nil {
			return nil, err
		}
		v, ok := agg[tag]
		if !ok {
			v = &PipelineTagView{Tag: tag, State: "suppressed"}
			agg[tag] = v
			order = append(order, tag)
		}
		if state == "active" {
			v.State = "active"
		}
		if v.Source == "" {
			v.Source = source
		} else if v.Source != source {
			v.Source = "both"
		}
		if source == "auto" && reason != "" {
			v.Reason = reason
		}
	}
	out := make([]PipelineTagView, 0, len(order))
	for _, t := range order {
		out = append(out, *agg[t])
	}
	return out, nil
}

// ListTagSummaries 返回组织内生效标签及流水线数量（prod 优先）。
func (s *Store) ListTagSummaries(orgID string) ([]PipelineTagSummary, error) {
	rows, err := s.db.Query(`SELECT tag, COUNT(DISTINCT pipeline_id) FROM pipeline_tags WHERE org_id=? AND state='active' GROUP BY tag ORDER BY CASE WHEN tag='prod' THEN 0 ELSE 1 END, tag`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PipelineTagSummary{}
	for rows.Next() {
		var x PipelineTagSummary
		if err := rows.Scan(&x.Tag, &x.Count); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// PipelinesWithTag 返回带某生效标签的流水线 ID。
func (s *Store) PipelinesWithTag(orgID, tag string) ([]int64, error) {
	rows, err := s.db.Query(`SELECT DISTINCT pipeline_id FROM pipeline_tags WHERE org_id=? AND tag=? AND state='active' ORDER BY pipeline_id`, orgID, tag)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Store) UpsertRelease(orgID string, rec ReleaseRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO pipeline_releases(org_id,pipeline_id,run_id,version,ref_type,commit_id,repo_url,status,trigger_mode,creator,comment,started_at,finished_at,fetched_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(org_id,pipeline_id,run_id) DO UPDATE SET version=excluded.version,ref_type=excluded.ref_type,commit_id=excluded.commit_id,repo_url=excluded.repo_url,
		status=excluded.status,trigger_mode=excluded.trigger_mode,creator=excluded.creator,comment=excluded.comment,started_at=excluded.started_at,finished_at=excluded.finished_at,fetched_at=excluded.fetched_at`,
		orgID, rec.PipelineID, rec.RunID, rec.Version, rec.RefType, rec.CommitID, rec.RepoURL, rec.Status, rec.TriggerMode, rec.Creator, rec.Comment, rec.StartedAt, rec.FinishedAt, rec.FetchedAt)
	return err
}

// ReleaseExists 判断某次运行的发版记录是否已采集（有 commit 视为已采集）。
func (s *Store) ReleaseRunIDs(orgID string, pipelineID int64) (map[int64]bool, error) {
	rows, err := s.db.Query(`SELECT run_id FROM pipeline_releases WHERE org_id=? AND pipeline_id=? AND commit_id<>''`, orgID, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (s *Store) ListReleases(orgID string, pipelineID int64, limit int) ([]ReleaseRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT pipeline_id,run_id,version,ref_type,commit_id,repo_url,status,trigger_mode,creator,comment,started_at,finished_at,fetched_at
		FROM pipeline_releases WHERE org_id=? AND pipeline_id=? ORDER BY started_at DESC, run_id DESC LIMIT ?`, orgID, pipelineID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReleaseRecord{}
	for rows.Next() {
		var r ReleaseRecord
		if err := rows.Scan(&r.PipelineID, &r.RunID, &r.Version, &r.RefType, &r.CommitID, &r.RepoURL, &r.Status, &r.TriggerMode, &r.Creator, &r.Comment, &r.StartedAt, &r.FinishedAt, &r.FetchedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

var _ = strings.TrimSpace
