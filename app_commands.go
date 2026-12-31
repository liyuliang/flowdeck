package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/commandrunner"
	"flowdeck/internal/store"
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

type RunCommandRequest struct {
	CommandID        string            `json:"commandId"`
	Command          string            `json:"command"`
	Cwd              string            `json:"cwd"`
	Env              map[string]string `json:"env"`
	Variables        map[string]string `json:"variables"`
	ConfirmDangerous bool              `json:"confirmDangerous"`
	Timeout          int               `json:"timeout"` // 秒，0 表示不限时
}

type RunCommandResult struct {
	RunID           string `json:"runId"`
	Command         string `json:"command"`
	Cwd             string `json:"cwd"`
	Dangerous       bool   `json:"dangerous"`
	RequiresConfirm bool   `json:"requiresConfirm"`
	ExitCode        int    `json:"exitCode"`
	DurationMs      int64  `json:"durationMs"`
	Error           string `json:"error"`
}

type CommandOutputEvent struct {
	RunID string `json:"runId"`
	Data  string `json:"data"`
}

type CommandDoneEvent struct {
	RunID      string `json:"runId"`
	ExitCode   int    `json:"exitCode"`
	DurationMs int64  `json:"durationMs"`
	Error      string `json:"error"`
}

func (a *App) commandManager() *commandrunner.Manager {
	a.cmdMu.Lock()
	defer a.cmdMu.Unlock()
	if a.cmds == nil {
		a.cmds = commandrunner.NewManager()
	}
	return a.cmds
}

func toStoreCommand(c LocalCommand) store.LocalCommand {
	return store.LocalCommand{
		ID: c.ID, Name: c.Name, Command: c.Command, Cwd: c.Cwd, EnvJSON: c.EnvJSON,
		Shortcut: c.Shortcut, Confirm: c.Confirm, ShowInRun: c.ShowInRun,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func fromStoreCommand(c store.LocalCommand) LocalCommand {
	return LocalCommand{
		ID: c.ID, Name: c.Name, Command: c.Command, Cwd: c.Cwd, EnvJSON: c.EnvJSON,
		Shortcut: c.Shortcut, Confirm: c.Confirm, ShowInRun: c.ShowInRun,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

// ListCommands 返回本地快捷命令模板。
func (a *App) ListCommands() ([]LocalCommand, error) {
	if err := a.withDB(); err != nil {
		return nil, err
	}
	list, err := a.db.ListLocalCommands()
	if err != nil {
		return nil, err
	}
	out := make([]LocalCommand, 0, len(list))
	for _, c := range list {
		out = append(out, fromStoreCommand(c))
	}
	return out, nil
}

// SaveCommand 新增或更新快捷命令模板。
func (a *App) SaveCommand(cmd LocalCommand) error {
	if err := a.withDB(); err != nil {
		return err
	}
	if strings.TrimSpace(cmd.Name) == "" || strings.TrimSpace(cmd.Command) == "" {
		return errors.New("名称与命令不能为空")
	}
	if cmd.EnvJSON != "" {
		var m map[string]string
		if err := json.Unmarshal([]byte(cmd.EnvJSON), &m); err != nil {
			return fmt.Errorf("环境变量须为 JSON 对象: %w", err)
		}
	}
	if err := a.db.UpsertLocalCommand(toStoreCommand(cmd)); err != nil {
		return err
	}
	a.db.AddAudit("save_command", cmd.ID, cmd.Name, "ok")
	return nil
}

// DeleteCommand 删除快捷命令模板。
func (a *App) DeleteCommand(id string) error {
	if err := a.withDB(); err != nil {
		return err
	}
	if err := a.db.DeleteLocalCommand(id); err != nil {
		return err
	}
	a.db.AddAudit("delete_command", id, "", "ok")
	return nil
}

// IsDangerousCommand 供前端在执行前判断是否触发强制二次确认。
func (a *App) IsDangerousCommand(command string) bool {
	return commandrunner.IsDangerous(command)
}

// RunCommand 执行非交互命令；危险命令未确认时仅返回确认要求，不执行。
func (a *App) RunCommand(req RunCommandRequest) (*RunCommandResult, error) {
        if err := a.requireUnlocked(); err != nil { return nil, err }
        if err := a.withDB(); err != nil {
		return nil, err
	}
	command := strings.TrimSpace(commandrunner.SubstituteVariables(req.Command, req.Variables))
	if command == "" {
		return nil, errors.New("命令为空")
	}
	dangerous := commandrunner.IsDangerous(command)
	res := &RunCommandResult{Command: command, Cwd: req.Cwd, Dangerous: dangerous}
	if dangerous && !req.ConfirmDangerous {
		res.RequiresConfirm = true
		return res, nil
	}
	env := map[string]string{}
	for k, v := range req.Env {
		env[k] = v
	}
	if req.CommandID != "" {
		if list, err := a.db.ListLocalCommands(); err == nil {
			for _, c := range list {
				if c.ID == req.CommandID {
					var m map[string]string
					if c.EnvJSON != "" {
						_ = json.Unmarshal([]byte(c.EnvJSON), &m)
					}
					for k, v := range m {
						if _, exists := env[k]; !exists {
							env[k] = v
						}
					}
					if req.Cwd == "" {
						res.Cwd = c.Cwd
					}
					break
				}
			}
		}
	}
	opts := commandrunner.Options{
		Command: command,
		Cwd:     res.Cwd,
		Env:     env,
	}
	if req.Timeout > 0 {
		opts.Timeout = time.Duration(req.Timeout) * time.Second
	}
	runID := a.commandManager().NextID()
	res.RunID = runID
	ch := a.commandManager().Start(runID, a.baseCtx(), opts, func(chunk string) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "command:output", CommandOutputEvent{RunID: runID, Data: chunk})
		}
	})
	go func() {
		r := <-ch
		errMsg := ""
		if r.Err != nil {
			errMsg = r.Err.Error()
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "command:done", CommandDoneEvent{
				RunID: runID, ExitCode: r.ExitCode, DurationMs: r.DurationMs, Error: errMsg,
			})
		}
		source := "manual"
		if req.CommandID != "" {
			source = "template"
		}
		stored := command
		truncated := false
		if len(stored) > 500 {
			stored = stored[:500]
			truncated = true
		}
		_ = a.db.AddCommandHistory(store.CommandHistory{
			Source: source, Command: stored, Cwd: res.Cwd,
			ExitCode: r.ExitCode, DurationMs: r.DurationMs, Truncated: truncated,
		})
		a.db.AddAudit("run_command", runID, command+"; exit="+fmt.Sprint(r.ExitCode), okOrFail(errMsg == ""))
	}()
	return res, nil
}

func okOrFail(ok bool) string {
	if ok {
		return "ok"
	}
	return "fail"
}

// CancelCommand 终止运行中的命令进程树。
func (a *App) CancelCommand(id string) error {
	return a.commandManager().Cancel(id)
}

// ListCommandHistory 返回本地命令执行记录（不含完整输出）。
func (a *App) ListCommandHistory(limit int) ([]CommandHistory, error) {
	if err := a.withDB(); err != nil {
		return nil, err
	}
	list, err := a.db.ListCommandHistory(limit)
	if err != nil {
		return nil, err
	}
	out := make([]CommandHistory, 0, len(list))
	for _, h := range list {
		out = append(out, CommandHistory{
			ID: h.ID, Time: h.Time, Source: h.Source, Command: h.Command, Cwd: h.Cwd,
			ExitCode: h.ExitCode, DurationMs: h.DurationMs, Truncated: h.Truncated,
		})
	}
	return out, nil
}
