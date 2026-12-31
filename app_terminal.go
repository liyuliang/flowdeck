package main

import (
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/terminal"
)

type TerminalSession struct {
	ID    string `json:"id"`
	Shell string `json:"shell"`
	Cwd   string `json:"cwd"`
}

type TerminalOutputEvent struct {
	ID   string `json:"id"`
	Data string `json:"data"` // base64(UTF-8)，避免控制字符在 JSON 中丢失
}

type TerminalExitEvent struct {
	ID   string `json:"id"`
	Code int    `json:"code"`
}

func (a *App) terminalManager() *terminal.Manager {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.term == nil {
		a.term = terminal.NewManager(
			func(id, chunk string) {
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, "terminal:output", TerminalOutputEvent{ID: id, Data: chunk})
				}
			},
			func(id string, code int) {
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, "terminal:exit", TerminalExitEvent{ID: id, Code: code})
				}
			},
		)
	}
	return a.term
}

// ListShells 探测当前系统可用的交互式 Shell。
func (a *App) ListShells() ([]terminal.ShellInfo, error) {
	return a.terminalManager().ListShells(), nil
}

// OpenTerminal 创建 PTY 会话；cwd 为空时默认用户主目录。
func (a *App) OpenTerminal(shell, cwd string) (*TerminalSession, error) {
if err := a.requireUnlocked(); err != nil { return nil, err }
info, err := a.terminalManager().Open(shell, cwd, 100, 30)
	if err != nil {
		return nil, err
	}
	return &TerminalSession{ID: info.ID, Shell: info.Shell, Cwd: info.Cwd}, nil
}

// WriteTerminal 向指定会话写入用户输入。
func (a *App) WriteTerminal(id, data string) error {
	return a.terminalManager().Write(id, data)
}

// ResizeTerminal 同步前端终端列数与行数。
func (a *App) ResizeTerminal(id string, cols, rows int) error {
	return a.terminalManager().Resize(id, cols, rows)
}

// CloseTerminal 终止指定会话及其子进程。
func (a *App) CloseTerminal(id string) error {
	return a.terminalManager().Close(id)
}
