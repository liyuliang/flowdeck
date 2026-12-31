package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"flowdeck/internal/yunxiao"
)

// SecuritySettings 保存本地主密码校验材料（仅哈希，不含明文）。
type SecuritySettings struct {
	PasswordHash string `json:"-"`
	Salt         string `json:"-"`
	Iterations   int    `json:"-"`
	UpdatedAt    int64  `json:"updatedAt"`
}

func (s *Store) migrateSecurity() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS security_settings(
			id INTEGER PRIMARY KEY CHECK(id=1), password_hash TEXT, salt TEXT, iterations INTEGER, updated_at INTEGER)`,
		`CREATE TABLE IF NOT EXISTS latest_run_params(
			org_id TEXT, pipeline_id INTEGER, run_id INTEGER, params_json TEXT, updated_at INTEGER,
			PRIMARY KEY(org_id, pipeline_id))`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

// GetSecuritySettings 返回主密码设置；未设置时返回 (nil, nil)。
func (s *Store) GetSecuritySettings() (*SecuritySettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out SecuritySettings
	err := s.db.QueryRow(`SELECT password_hash, salt, iterations, updated_at FROM security_settings WHERE id=1`).
		Scan(&out.PasswordHash, &out.Salt, &out.Iterations, &out.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// SaveSecuritySettings 写入或覆盖主密码哈希。
func (s *Store) SaveSecuritySettings(hash, salt string, iterations int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO security_settings(id,password_hash,salt,iterations,updated_at) VALUES(1,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET password_hash=excluded.password_hash,salt=excluded.salt,
		iterations=excluded.iterations,updated_at=excluded.updated_at`, hash, salt, iterations, time.Now().UnixMilli())
	return err
}

// DeleteSecuritySettings 清除主密码设置（关闭锁屏）。
func (s *Store) DeleteSecuritySettings() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM security_settings WHERE id=1`)
	return err
}

// GetLatestParams 读取指定流水线的最近运行参数缓存；runID 不一致时返回 nil。
func (s *Store) GetLatestParams(orgID string, pipelineID, runID int64) ([]yunxiao.RunParam, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var storedRun int64
	var raw string
	err := s.db.QueryRow(`SELECT run_id, params_json FROM latest_run_params WHERE org_id=? AND pipeline_id=?`, orgID, pipelineID).
		Scan(&storedRun, &raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if storedRun != runID {
		return nil, nil
	}
	var out []yunxiao.RunParam
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, nil
	}
	return out, nil
}

// SaveLatestParams 覆盖指定流水线的最近运行参数缓存。
func (s *Store) SaveLatestParams(orgID string, pipelineID, runID int64, params []yunxiao.RunParam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO latest_run_params(org_id,pipeline_id,run_id,params_json,updated_at) VALUES(?,?,?,?,?)
		ON CONFLICT(org_id,pipeline_id) DO UPDATE SET run_id=excluded.run_id,params_json=excluded.params_json,
		updated_at=excluded.updated_at`, orgID, pipelineID, runID, string(raw), time.Now().UnixMilli())
	return err
}
