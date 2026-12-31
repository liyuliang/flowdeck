// Package store 提供本地 SQLite 缓存与审计（流水线、运行、参数、批次、操作记录）。
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	mu sync.Mutex
	db *sql.DB
}

type PipelineRecord struct {
	PipelineID int64    `json:"pipelineId"`
	Name       string   `json:"name"`
	Creator    string   `json:"creator"`
	CreateTime int64    `json:"createTime"`
	GroupID    int64    `json:"groupId"`
	GroupName  string   `json:"groupName"`
	EnvID      int64    `json:"envId"`
	EnvName    string   `json:"envName"`
	Type       string   `json:"type"`
	Tags       []string `json:"tags"`
	Denied     bool     `json:"denied"`
	SyncedAt   int64    `json:"syncedAt"`
}

type RunRecord struct {
	PipelineID int64  `json:"pipelineId"`
	RunID      int64  `json:"pipelineRunId"`
	Status     string `json:"status"`
	StartTime  int64  `json:"startTime"`
	EndTime    int64  `json:"endTime"`
	Trigger    int    `json:"triggerMode"`
	Creator    string `json:"creatorAccountId"`
	Branch     string `json:"branch"`
	CommitID   string `json:"commitId"`
}

type BatchRecord struct {
	ID         string `json:"id"`
	OrgID      string `json:"orgId"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	ParamsJSON string `json:"paramsJson"`
	Status     string `json:"status"`
	CreatedAt  int64  `json:"createdAt"`
	FinishedAt int64  `json:"finishedAt"`
}

type BatchItem struct {
	BatchID  string `json:"batchId"`
	Idx      int    `json:"idx"`
	Target   string `json:"target"`
	Label    string `json:"label"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	ResultID int64  `json:"resultRunId"`
	RunID    int64  `json:"runId"`
	Started  int64  `json:"startedAt"`
	Finished int64  `json:"finishedAt"`
}

type AuditLog struct {
	ID     int64  `json:"id"`
	Time   int64  `json:"time"`
	Action string `json:"action"`
	Target string `json:"target"`
	Detail string `json:"detail"`
	Result string `json:"result"`
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "flowdeck", "flowdeck.db"), nil
}

func Open(path string) (*Store, error) {
	if path == "" {
		p, err := DefaultPath()
		if err != nil {
			return nil, err
		}
		path = p
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS pipelines(
			org_id TEXT, pipeline_id INTEGER, name TEXT, creator TEXT, create_time INTEGER,
			group_id INTEGER, group_name TEXT, env_id INTEGER, env_name TEXT, type TEXT,
			tags_json TEXT, denied INTEGER DEFAULT 0, synced_at INTEGER, PRIMARY KEY(org_id, pipeline_id))`,
		`CREATE TABLE IF NOT EXISTS pipeline_details(
			org_id TEXT, pipeline_id INTEGER, detail_json TEXT, params_json TEXT, updated_at INTEGER, PRIMARY KEY(org_id, pipeline_id))`,
		`CREATE TABLE IF NOT EXISTS pipeline_runs(
			org_id TEXT, pipeline_id INTEGER, run_id INTEGER, status TEXT, start_time INTEGER, end_time INTEGER,
			trigger_mode INTEGER, creator TEXT, branch TEXT, commit_id TEXT, raw_json TEXT, synced_at INTEGER,
			PRIMARY KEY(org_id, pipeline_id, run_id))`,
		`CREATE TABLE IF NOT EXISTS pipeline_groups(
			org_id TEXT, group_id INTEGER, name TEXT, created_at INTEGER, PRIMARY KEY(org_id, group_id))`,
		`CREATE TABLE IF NOT EXISTS batches(
			id TEXT PRIMARY KEY, org_id TEXT, kind TEXT, title TEXT, params_json TEXT, status TEXT, created_at INTEGER, finished_at INTEGER)`,
		`CREATE TABLE IF NOT EXISTS batch_items(
			batch_id TEXT, idx INTEGER, target TEXT, label TEXT, status TEXT, message TEXT, result_id INTEGER, run_id INTEGER,
			started_at INTEGER, finished_at INTEGER, PRIMARY KEY(batch_id, idx))`,
		`CREATE TABLE IF NOT EXISTS audit_logs(
			id INTEGER PRIMARY KEY AUTOINCREMENT, time INTEGER, action TEXT, target TEXT, detail TEXT, result TEXT)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
        if err := s.migrateTagsReleases(); err != nil {
                return err
        }
        if err := s.migrateSecurity(); err != nil {
                return err
        }
        return s.migrateP2()
}

func (s *Store) UpsertPipelines(orgID string, list []PipelineRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	stmt, err := tx.Prepare(`INSERT INTO pipelines(org_id,pipeline_id,name,creator,create_time,group_id,group_name,env_id,env_name,type,tags_json,synced_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(org_id,pipeline_id) DO UPDATE SET name=excluded.name,creator=excluded.creator,create_time=excluded.create_time,
		group_id=excluded.group_id,group_name=excluded.group_name,env_id=excluded.env_id,env_name=excluded.env_name,type=excluded.type,
		tags_json=excluded.tags_json,synced_at=excluded.synced_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range list {
		tags, _ := json.Marshal(p.Tags)
		if _, err := stmt.Exec(orgID, p.PipelineID, p.Name, p.Creator, p.CreateTime, p.GroupID, p.GroupName, p.EnvID, p.EnvName, p.Type, string(tags), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListPipelines(orgID string) ([]PipelineRecord, error) {
	rows, err := s.db.Query(`SELECT pipeline_id,name,creator,create_time,group_id,group_name,env_id,env_name,type,tags_json,denied,synced_at FROM pipelines WHERE org_id=? ORDER BY name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PipelineRecord{}
	for rows.Next() {
		var p PipelineRecord
		var tags string
		var denied int
		if err := rows.Scan(&p.PipelineID, &p.Name, &p.Creator, &p.CreateTime, &p.GroupID, &p.GroupName, &p.EnvID, &p.EnvName, &p.Type, &tags, &denied, &p.SyncedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(tags), &p.Tags)
		p.Denied = denied == 1
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPipeline(orgID string, id int64) (PipelineRecord, bool, error) {
	var p PipelineRecord
	var tags string
	var denied int
	err := s.db.QueryRow(`SELECT pipeline_id,name,creator,create_time,group_id,group_name,env_id,env_name,type,tags_json,denied,synced_at FROM pipelines WHERE org_id=? AND pipeline_id=?`, orgID, id).
		Scan(&p.PipelineID, &p.Name, &p.Creator, &p.CreateTime, &p.GroupID, &p.GroupName, &p.EnvID, &p.EnvName, &p.Type, &tags, &denied, &p.SyncedAt)
	if err == sql.ErrNoRows {
		return p, false, nil
	}
	if err != nil {
		return p, false, err
	}
	_ = json.Unmarshal([]byte(tags), &p.Tags)
	p.Denied = denied == 1
	return p, true, nil
}

func (s *Store) MarkDenied(orgID string, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE pipelines SET denied=1 WHERE org_id=? AND pipeline_id=?`, orgID, id)
	return err
}

func (s *Store) SaveDetail(orgID string, id int64, detailJSON, paramsJSON string, denied bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if denied {
		_, err := s.db.Exec(`UPDATE pipelines SET denied=1 WHERE org_id=? AND pipeline_id=?`, orgID, id)
		return err
	}
	if _, err := s.db.Exec(`UPDATE pipelines SET denied=0 WHERE org_id=? AND pipeline_id=?`, orgID, id); err != nil {
		return err
	}
	_, err := s.db.Exec(`INSERT INTO pipeline_details(org_id,pipeline_id,detail_json,params_json,updated_at) VALUES(?,?,?,?,?)
		ON CONFLICT(org_id,pipeline_id) DO UPDATE SET detail_json=excluded.detail_json,params_json=excluded.params_json,updated_at=excluded.updated_at`,
		orgID, id, detailJSON, paramsJSON, time.Now().UnixMilli())
	return err
}

func (s *Store) GetDetail(orgID string, id int64) (detailJSON, paramsJSON string, ok bool, err error) {
	err = s.db.QueryRow(`SELECT detail_json,params_json FROM pipeline_details WHERE org_id=? AND pipeline_id=?`, orgID, id).Scan(&detailJSON, &paramsJSON)
	if err == sql.ErrNoRows {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return detailJSON, paramsJSON, true, nil
}

func (s *Store) UpsertGroups(orgID string, groups []struct {
	ID      int64
	Name    string
	Created int64
}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, g := range groups {
		if _, err := tx.Exec(`INSERT INTO pipeline_groups(org_id,group_id,name,created_at) VALUES(?,?,?,?)
			ON CONFLICT(org_id,group_id) DO UPDATE SET name=excluded.name`, orgID, g.ID, g.Name, g.Created); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpsertRuns(orgID string, runs []RunRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range runs {
		if _, err := tx.Exec(`INSERT INTO pipeline_runs(org_id,pipeline_id,run_id,status,start_time,end_time,trigger_mode,creator,branch,commit_id,synced_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(org_id,pipeline_id,run_id) DO UPDATE SET status=excluded.status,start_time=excluded.start_time,end_time=excluded.end_time,
			trigger_mode=excluded.trigger_mode,creator=excluded.creator,branch=excluded.branch,commit_id=excluded.commit_id,synced_at=excluded.synced_at`,
			orgID, r.PipelineID, r.RunID, r.Status, r.StartTime, r.EndTime, r.Trigger, r.Creator, r.Branch, r.CommitID, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) LatestRun(orgID string, pipelineID int64) (RunRecord, bool, error) {
	var r RunRecord
	err := s.db.QueryRow(`SELECT pipeline_id,run_id,status,start_time,end_time,trigger_mode,creator,branch,commit_id FROM pipeline_runs
		WHERE org_id=? AND pipeline_id=? ORDER BY run_id DESC LIMIT 1`, orgID, pipelineID).
		Scan(&r.PipelineID, &r.RunID, &r.Status, &r.StartTime, &r.EndTime, &r.Trigger, &r.Creator, &r.Branch, &r.CommitID)
	if err == sql.ErrNoRows {
		return r, false, nil
	}
	if err != nil {
		return r, false, err
	}
	return r, true, nil
}

func (s *Store) ListRuns(orgID string, pipelineID int64, limit int) ([]RunRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	q := `SELECT pipeline_id,run_id,status,start_time,end_time,trigger_mode,creator,branch,commit_id FROM pipeline_runs
		WHERE org_id=?`
	args := []any{orgID}
	if pipelineID > 0 {
		q += ` AND pipeline_id=?`
		args = append(args, pipelineID)
	}
	q += ` ORDER BY run_id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RunRecord{}
	for rows.Next() {
		var r RunRecord
		if err := rows.Scan(&r.PipelineID, &r.RunID, &r.Status, &r.StartTime, &r.EndTime, &r.Trigger, &r.Creator, &r.Branch, &r.CommitID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) CreateBatch(b BatchRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO batches(id,org_id,kind,title,params_json,status,created_at,finished_at) VALUES(?,?,?,?,?,?,?,?)`,
		b.ID, b.OrgID, b.Kind, b.Title, b.ParamsJSON, b.Status, b.CreatedAt, b.FinishedAt)
	return err
}

func (s *Store) UpdateBatch(id, status string, finishedAt int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE batches SET status=?, finished_at=? WHERE id=?`, status, finishedAt, id)
	return err
}

func (s *Store) SaveBatchItem(it BatchItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO batch_items(batch_id,idx,target,label,status,message,result_id,run_id,started_at,finished_at) VALUES(?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(batch_id,idx) DO UPDATE SET status=excluded.status,message=excluded.message,result_id=excluded.result_id,run_id=excluded.run_id,
		started_at=excluded.started_at,finished_at=excluded.finished_at`,
		it.BatchID, it.Idx, it.Target, it.Label, it.Status, it.Message, it.ResultID, it.RunID, it.Started, it.Finished)
	return err
}

type BatchWithItems struct {
	BatchRecord
	Items []BatchItem `json:"items"`
}

func (s *Store) ListBatches(limit int) ([]BatchWithItems, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(`SELECT id,org_id,kind,title,params_json,status,created_at,finished_at FROM batches ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BatchWithItems{}
	for rows.Next() {
		var b BatchWithItems
		if err := rows.Scan(&b.ID, &b.OrgID, &b.Kind, &b.Title, &b.ParamsJSON, &b.Status, &b.CreatedAt, &b.FinishedAt); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		out[i].Items, _ = s.BatchItems(out[i].ID)
	}
	return out, nil
}

func (s *Store) BatchItems(batchID string) ([]BatchItem, error) {
	rows, err := s.db.Query(`SELECT batch_id,idx,target,label,status,message,result_id,run_id,started_at,finished_at FROM batch_items WHERE batch_id=? ORDER BY idx`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BatchItem{}
	for rows.Next() {
		var it BatchItem
		if err := rows.Scan(&it.BatchID, &it.Idx, &it.Target, &it.Label, &it.Status, &it.Message, &it.ResultID, &it.RunID, &it.Started, &it.Finished); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) AddAudit(action, target, detail, result string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.db.Exec(`INSERT INTO audit_logs(time,action,target,detail,result) VALUES(?,?,?,?,?)`, time.Now().UnixMilli(), action, target, detail, result)
}

func (s *Store) ListAudit(limit int) ([]AuditLog, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT id,time,action,target,detail,result FROM audit_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditLog{}
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(&a.ID, &a.Time, &a.Action, &a.Target, &a.Detail, &a.Result); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Ping() error { return s.db.Ping() }

var _ = fmt.Sprintf
