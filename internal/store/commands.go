package store

import (
	"strconv"
	"time"
)

type LocalCommand struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Command   string `json:"command"`
	Cwd       string `json:"cwd"`
	EnvJSON   string `json:"envJson"`
	Shortcut  string `json:"shortcut"`
	Confirm   bool   `json:"confirm"`
	ShowInRun bool   `json:"showInRun"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type CommandHistory struct {
	ID         int64  `json:"id"`
	Time       int64  `json:"time"`
	Source     string `json:"source"`
	Command    string `json:"command"`
	Cwd        string `json:"cwd"`
	ExitCode   int    `json:"exitCode"`
	DurationMs int64  `json:"durationMs"`
	Truncated  bool   `json:"truncated"`
}

func (s *Store) migrateCommands() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS local_commands(
			id TEXT PRIMARY KEY, name TEXT, command TEXT, cwd TEXT, env_json TEXT,
			shortcut TEXT, confirm INTEGER DEFAULT 0, show_in_run INTEGER DEFAULT 1,
			created_at INTEGER, updated_at INTEGER)`,
		`CREATE TABLE IF NOT EXISTS command_history(
			id INTEGER PRIMARY KEY AUTOINCREMENT, time INTEGER, source TEXT, command TEXT,
			cwd TEXT, exit_code INTEGER, duration_ms INTEGER, truncated INTEGER DEFAULT 0)`,
		`CREATE INDEX IF NOT EXISTS idx_command_history_time ON command_history(time DESC)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) UpsertLocalCommand(c LocalCommand) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	if c.ID == "" {
		c.ID = "cmd-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	confirm, show := 0, 0
	if c.Confirm {
		confirm = 1
	}
	if c.ShowInRun {
		show = 1
	}
	if _, err := s.db.Exec(`INSERT INTO local_commands
		(id,name,command,cwd,env_json,shortcut,confirm,show_in_run,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
		name=excluded.name, command=excluded.command, cwd=excluded.cwd, env_json=excluded.env_json,
		shortcut=excluded.shortcut, confirm=excluded.confirm, show_in_run=excluded.show_in_run,
		updated_at=excluded.updated_at`,
		c.ID, c.Name, c.Command, c.Cwd, c.EnvJSON, c.Shortcut, confirm, show, c.CreatedAt, c.UpdatedAt); err != nil {
		return err
	}
	return nil
}

func (s *Store) DeleteLocalCommand(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM local_commands WHERE id=?`, id)
	return err
}

func (s *Store) ListLocalCommands() ([]LocalCommand, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT id,name,command,cwd,env_json,shortcut,confirm,show_in_run,created_at,updated_at
		FROM local_commands ORDER BY updated_at DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LocalCommand
	for rows.Next() {
		var c LocalCommand
		var confirm, show int
		if err := rows.Scan(&c.ID, &c.Name, &c.Command, &c.Cwd, &c.EnvJSON, &c.Shortcut,
			&confirm, &show, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Confirm, c.ShowInRun = confirm != 0, show != 0
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) AddCommandHistory(h CommandHistory) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h.Time == 0 {
		h.Time = time.Now().UnixMilli()
	}
	trunc := 0
	if h.Truncated {
		trunc = 1
	}
	_, err := s.db.Exec(`INSERT INTO command_history
		(time,source,command,cwd,exit_code,duration_ms,truncated) VALUES(?,?,?,?,?,?,?)`,
		h.Time, h.Source, h.Command, h.Cwd, h.ExitCode, h.DurationMs, trunc)
	return err
}

func (s *Store) ListCommandHistory(limit int) ([]CommandHistory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id,time,source,command,cwd,exit_code,duration_ms,truncated
		FROM command_history ORDER BY time DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CommandHistory
	for rows.Next() {
		var h CommandHistory
		var trunc int
		if err := rows.Scan(&h.ID, &h.Time, &h.Source, &h.Command, &h.Cwd,
			&h.ExitCode, &h.DurationMs, &trunc); err != nil {
			return nil, err
		}
		h.Truncated = trunc != 0
		out = append(out, h)
	}
	return out, rows.Err()
}
