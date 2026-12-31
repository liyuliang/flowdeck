// Package terminal 提供多标签 PTY 会话管理（Windows ConPTY / Unix pty）。
package terminal

import (
	"encoding/base64"
	"fmt"
	"os"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

type ShellInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type SessionInfo struct {
	ID    string `json:"id"`
	Shell string `json:"shell"`
	Cwd   string `json:"cwd"`
}

type backend interface {
	Write(p []byte) (int, error)
	Resize(cols, rows int) error
	StartRead(emit func([]byte), done func(int))
	Kill() error
}

type Session struct {
	Info    SessionInfo
	backend backend
}

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	onOutput func(id, chunk string)
	onExit   func(id string, code int)
	seq      int
}

func NewManager(onOutput func(id, chunk string), onExit func(id string, code int)) *Manager {
	return &Manager{sessions: map[string]*Session{}, onOutput: onOutput, onExit: onExit}
}

// DecodeOutput 将非 UTF-8 的 Windows 控制台输出按 GBK 解码。
func DecodeOutput(p []byte) string {
	if utf8.Valid(p) {
		return string(p)
	}
	if b, err := simplifiedchinese.GBK.NewDecoder().Bytes(p); err == nil {
		return string(b)
	}
	return string(p)
}

func (m *Manager) ListShells() []ShellInfo { return ListShells() }

func (m *Manager) Open(shell, cwd string, cols, rows int) (*SessionInfo, error) {
	shells := m.ListShells()
	var sh *ShellInfo
	for i := range shells {
		if shells[i].ID == shell {
			sh = &shells[i]
			break
		}
	}
	if sh == nil {
		sh = &shells[0]
	}
	if cwd == "" {
		if h, err := os.UserHomeDir(); err == nil {
			cwd = h
		}
	}
	if st, err := os.Stat(cwd); err != nil || !st.IsDir() {
		cwd = ""
	}
	if cols < 20 {
		cols = 80
	}
	if rows < 5 {
		rows = 24
	}
	b, err := startBackend(sh, cwd, cols, rows)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	m.seq++
	id := fmt.Sprintf("t%d", m.seq)
	sess := &Session{Info: SessionInfo{ID: id, Shell: sh.Name, Cwd: cwd}, backend: b}
	m.sessions[id] = sess
	m.mu.Unlock()

	b.StartRead(func(chunk []byte) {
		if len(chunk) == 0 {
			return
		}
		if m.onOutput != nil {
			m.onOutput(id, base64.StdEncoding.EncodeToString([]byte(DecodeOutput(chunk))))
		}
	}, func(code int) {
		m.mu.Lock()
		delete(m.sessions, id)
		m.mu.Unlock()
		if m.onExit != nil {
			m.onExit(id, code)
		}
	})
	info := sess.Info
	return &info, nil
}

func (m *Manager) Write(id, data string) error {
	m.mu.Lock()
	s := m.sessions[id]
	m.mu.Unlock()
	if s == nil {
		return fmt.Errorf("终端会话不存在")
	}
	_, err := s.backend.Write([]byte(data))
	return err
}

func (m *Manager) Resize(id string, cols, rows int) error {
	m.mu.Lock()
	s := m.sessions[id]
	m.mu.Unlock()
	if s == nil {
		return fmt.Errorf("终端会话不存在")
	}
	if cols < 20 {
		cols = 80
	}
	if rows < 5 {
		rows = 24
	}
	return s.backend.Resize(cols, rows)
}

func (m *Manager) Close(id string) error {
	m.mu.Lock()
	s := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if s == nil {
		return nil
	}
	return s.backend.Kill()
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		_ = m.Close(id)
	}
}

// frameWriter 按 30ms 合帧且单帧不超过 64KB，避免输出洪泛卡死 WebView。
type frameWriter struct {
	emit  func([]byte)
	buf   []byte
	timer *time.Timer
	mu    sync.Mutex
	done  bool
}

func newFrameWriter(emit func([]byte)) *frameWriter {
	fw := &frameWriter{emit: emit}
	fw.timer = time.AfterFunc(30*time.Millisecond, fw.flush)
	fw.timer.Stop()
	return fw
}

func (f *frameWriter) push(p []byte) {
	f.mu.Lock()
	f.buf = append(f.buf, p...)
	over := len(f.buf) >= 64*1024
	if over {
		f.timer.Stop()
		chunk := f.buf
		f.buf = nil
		f.mu.Unlock()
		f.emit(chunk)
		return
	}
	if !f.timer.Stop() {
		select {
		case <-f.timer.C:
		default:
		}
	}
	f.timer.Reset(30 * time.Millisecond)
	f.mu.Unlock()
}

func (f *frameWriter) flush() {
	f.mu.Lock()
	if f.done || len(f.buf) == 0 {
		f.mu.Unlock()
		return
	}
	chunk := f.buf
	f.buf = nil
	f.mu.Unlock()
	f.emit(chunk)
}

func (f *frameWriter) close() {
	f.mu.Lock()
	f.timer.Stop()
	f.done = true
	chunk := f.buf
	f.buf = nil
	f.mu.Unlock()
	if len(chunk) > 0 {
		f.emit(chunk)
	}
}
