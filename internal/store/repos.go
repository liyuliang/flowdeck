package store

import (
	"fmt"
	"time"
)

type RepositoryRecord struct {
	OrgID          string `json:"-"`
	RepoID         int64  `json:"repoId"`
	Name           string `json:"name"`
	Path           string `json:"path"`
	HTTPURL        string `json:"httpUrl"`
	SSHURL         string `json:"sshUrl"`
	WebURL         string `json:"webUrl"`
	DefaultBranch  string `json:"defaultBranch"`
	Visibility     string `json:"visibility"`
	AccessLevel    int    `json:"accessLevel"`
	Archived       bool   `json:"archived"`
	LastActivityAt int64  `json:"lastActivityAt"`
	NamespaceID    int64  `json:"namespaceId"`
	LocalPath      string `json:"localPath"`
	Fav            bool   `json:"fav"`
	SyncedAt       int64  `json:"syncedAt"`
}

type NamespaceRecord struct {
	OrgID             string `json:"-"`
	GroupID           int64  `json:"groupId"`
	ParentID          int64  `json:"parentId"`
	Name              string `json:"name"`
	Path              string `json:"path"`
	FullPath          string `json:"fullPath"`
	PathWithNamespace string `json:"pathWithNamespace"`
	Kind              string `json:"kind"`
	Visibility        string `json:"visibility"`
	WebURL            string `json:"webUrl"`
	SyncedAt          int64  `json:"syncedAt"`
}

type RepoPipelineRecord struct {
	OrgID               string `json:"-"`
	RepoKey             string `json:"repoKey"`
	PipelineID          int64  `json:"pipelineId"`
	RelationType        string `json:"relationType"`
	Sign                string `json:"sign"`
	DefaultBranch       string `json:"defaultBranch"`
	ServiceConnectionID string `json:"serviceConnectionId"`
	UpdatedAt           int64  `json:"updatedAt"`
}

type RelationRecord struct {
	OrgID          string `json:"-"`
	FromPipelineID int64  `json:"fromPipelineId"`
	ToPipelineID   int64  `json:"toPipelineId"`
	RelationType   string `json:"relationType"`
	Confidence     string `json:"confidence"`
	Evidence       string `json:"evidence"`
	UpdatedAt      int64  `json:"updatedAt"`
}

func (s *Store) migrateP2() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS repositories(
			org_id TEXT, repo_id INTEGER, name TEXT, path_with_namespace TEXT, http_url TEXT, ssh_url TEXT,
			web_url TEXT, default_branch TEXT, visibility TEXT, access_level INTEGER, archived INTEGER,
			last_activity_at INTEGER, namespace_id INTEGER, local_path TEXT, fav INTEGER DEFAULT 0,
			synced_at INTEGER, PRIMARY KEY(org_id, repo_id))`,
		`CREATE TABLE IF NOT EXISTS code_groups(
			org_id TEXT, group_id INTEGER, parent_id INTEGER, name TEXT, path TEXT, full_path TEXT,
			path_with_namespace TEXT, kind TEXT, visibility TEXT, web_url TEXT, synced_at INTEGER,
			PRIMARY KEY(org_id, group_id))`,
		`CREATE TABLE IF NOT EXISTS repository_pipelines(
			org_id TEXT, repo_key TEXT, pipeline_id INTEGER, relation_type TEXT, sign TEXT,
			default_branch TEXT, service_connection_id TEXT, updated_at INTEGER,
			PRIMARY KEY(org_id, repo_key, pipeline_id, relation_type))`,
		`CREATE TABLE IF NOT EXISTS pipeline_relations(
			org_id TEXT, from_pipeline_id INTEGER, to_pipeline_id INTEGER, relation_type TEXT,
			confidence TEXT, evidence TEXT, updated_at INTEGER,
			PRIMARY KEY(org_id, from_pipeline_id, to_pipeline_id, relation_type))`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return s.migrateCommands()
}

func (s *Store) UpsertRepositories(orgID string, list []RepositoryRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO repositories(org_id,repo_id,name,path_with_namespace,http_url,ssh_url,web_url,
		default_branch,visibility,access_level,archived,last_activity_at,namespace_id,synced_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(org_id,repo_id) DO UPDATE SET name=excluded.name,path_with_namespace=excluded.path_with_namespace,
		http_url=excluded.http_url,ssh_url=excluded.ssh_url,web_url=excluded.web_url,default_branch=excluded.default_branch,
		visibility=excluded.visibility,access_level=excluded.access_level,archived=excluded.archived,
		last_activity_at=excluded.last_activity_at,namespace_id=excluded.namespace_id,synced_at=excluded.synced_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().UnixMilli()
	for _, r := range list {
		archived := 0
		if r.Archived {
			archived = 1
		}
		if _, err := stmt.Exec(orgID, r.RepoID, r.Name, r.Path, r.HTTPURL, r.SSHURL, r.WebURL, r.DefaultBranch,
			r.Visibility, r.AccessLevel, archived, r.LastActivityAt, r.NamespaceID, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpsertCodeGroups(orgID string, list []NamespaceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO code_groups(org_id,group_id,parent_id,name,path,full_path,path_with_namespace,kind,visibility,web_url,synced_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(org_id,group_id) DO UPDATE SET parent_id=excluded.parent_id,name=excluded.name,path=excluded.path,
		full_path=excluded.full_path,path_with_namespace=excluded.path_with_namespace,kind=excluded.kind,
		visibility=excluded.visibility,web_url=excluded.web_url,synced_at=excluded.synced_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().UnixMilli()
	for _, g := range list {
		if _, err := stmt.Exec(orgID, g.GroupID, g.ParentID, g.Name, g.Path, g.FullPath, g.PathWithNamespace,
			g.Kind, g.Visibility, g.WebURL, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListRepositories(orgID string) ([]RepositoryRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT repo_id,name,path_with_namespace,http_url,ssh_url,web_url,default_branch,
		visibility,access_level,archived,last_activity_at,namespace_id,COALESCE(local_path,''),fav,synced_at
		FROM repositories WHERE org_id=? ORDER BY last_activity_at DESC,name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RepositoryRecord{}
	for rows.Next() {
		var r RepositoryRecord
		var archived, fav int
		if err := rows.Scan(&r.RepoID, &r.Name, &r.Path, &r.HTTPURL, &r.SSHURL, &r.WebURL, &r.DefaultBranch,
			&r.Visibility, &r.AccessLevel, &archived, &r.LastActivityAt, &r.NamespaceID, &r.LocalPath, &fav, &r.SyncedAt); err != nil {
			return nil, err
		}
		r.Archived = archived != 0
		r.Fav = fav != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListCodeGroups(orgID string) ([]NamespaceRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT group_id,parent_id,name,path,full_path,path_with_namespace,kind,visibility,web_url,synced_at
		FROM code_groups WHERE org_id=? ORDER BY full_path`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []NamespaceRecord{}
	for rows.Next() {
		var g NamespaceRecord
		if err := rows.Scan(&g.GroupID, &g.ParentID, &g.Name, &g.Path, &g.FullPath, &g.PathWithNamespace,
			&g.Kind, &g.Visibility, &g.WebURL, &g.SyncedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) ToggleRepositoryFavorite(orgID string, repoID int64, fav bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := 0
	if fav {
		v = 1
	}
	res, err := s.db.Exec(`UPDATE repositories SET fav=? WHERE org_id=? AND repo_id=?`, v, orgID, repoID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("未找到代码库")
	}
	return nil
}

func (s *Store) SetRepositoryLocalPath(orgID string, repoID int64, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`UPDATE repositories SET local_path=? WHERE org_id=? AND repo_id=?`, path, orgID, repoID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("未找到代码库")
	}
	return nil
}

func (s *Store) ReplaceRepoPipelines(orgID string, list []RepoPipelineRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM repository_pipelines WHERE org_id=? AND relation_type IN ('source','trigger')`, orgID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO repository_pipelines(org_id,repo_key,pipeline_id,relation_type,sign,default_branch,service_connection_id,updated_at)
		VALUES(?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().UnixMilli()
	for _, r := range list {
		if _, err := stmt.Exec(orgID, r.RepoKey, r.PipelineID, r.RelationType, r.Sign, r.DefaultBranch, r.ServiceConnectionID, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListRepoPipelines(orgID string) ([]RepoPipelineRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT repo_key,pipeline_id,relation_type,sign,default_branch,service_connection_id,updated_at
		FROM repository_pipelines WHERE org_id=? ORDER BY pipeline_id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RepoPipelineRecord{}
	for rows.Next() {
		var r RepoPipelineRecord
		if err := rows.Scan(&r.RepoKey, &r.PipelineID, &r.RelationType, &r.Sign, &r.DefaultBranch,
			&r.ServiceConnectionID, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ReplaceRelations(orgID string, list []RelationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM pipeline_relations WHERE org_id=? AND relation_type != 'local_manual'`, orgID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO pipeline_relations(org_id,from_pipeline_id,to_pipeline_id,relation_type,confidence,evidence,updated_at)
		VALUES(?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().UnixMilli()
	for _, r := range list {
		if _, err := stmt.Exec(orgID, r.FromPipelineID, r.ToPipelineID, r.RelationType, r.Confidence, r.Evidence, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListRelations(orgID string) ([]RelationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT from_pipeline_id,to_pipeline_id,relation_type,confidence,evidence,updated_at
		FROM pipeline_relations WHERE org_id=? ORDER BY from_pipeline_id,to_pipeline_id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RelationRecord{}
	for rows.Next() {
		var r RelationRecord
		if err := rows.Scan(&r.FromPipelineID, &r.ToPipelineID, &r.RelationType, &r.Confidence, &r.Evidence, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
