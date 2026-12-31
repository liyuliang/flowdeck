// Package commandrunner 提供非交互本地命令执行、变量替换与危险命令识别。
package commandrunner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"flowdeck/internal/terminal"
)

type Options struct {
	Command string
	Cwd     string
	Env     map[string]string
	Timeout time.Duration
}

type Result struct {
	ExitCode   int
	DurationMs int64
	Err        error
}

var varRe = regexp.MustCompile(`\$\{?([A-Z_][A-Z0-9_]*)\}?`)

// SubstituteVariables 替换 $VAR / ${VAR}，未提供的变量保持原样。
func SubstituteVariables(command string, vars map[string]string) string {
	return varRe.ReplaceAllStringFunc(command, func(m string) string {
		name := varRe.FindStringSubmatch(m)[1]
		if v, ok := vars[name]; ok {
			return v
		}
		return m
	})
}

var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\brm\s+-[a-z]*[rf][a-z]*[rf][a-z]*\s+(/|~|\$HOME|\*)`),
	regexp.MustCompile(`(?i)\b(format|diskpart|mkfs(\.[a-z0-9]+)?|dd\s+if=)\b`),
	regexp.MustCompile(`(?i)\b(shutdown|reboot|halt|poweroff)\b`),
	regexp.MustCompile(`(?i)\bdel\s+(/[a-z]+\s+)*/[a-z]*s[a-z]*\s+(/[a-z]+\s+)*/[a-z]*q`),
	regexp.MustCompile(`(?i)\bdel\s+(/[a-z]+\s+)*/[a-z]*q[a-z]*\s+(/[a-z]+\s+)*/[a-z]*s`),
	regexp.MustCompile(`(?i)\brd\s+/s\s+/q\b`),
	regexp.MustCompile(`(?i)\bgit\s+push\b.*--force`),
	regexp.MustCompile(`(?i)\bgit\s+reset\s+--hard\b`),
	regexp.MustCompile(`(?i)\bchmod\s+-R\s+777\s+/`),
}

// IsDangerous 识别需要强制二次确认的高危命令。
func IsDangerous(command string) bool {
	for _, re := range dangerousPatterns {
		if re.MatchString(command) {
			return true
		}
	}
	return false
}

func buildCommand(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd", "/C", command)
	}
	return exec.CommandContext(ctx, "sh", "-c", command)
}

func pumpOutput(r io.Reader, emit func(string)) {
	br := bufio.NewReaderSize(r, 32*1024)
	buf := make([]byte, 32*1024)
	for {
		n, err := br.Read(buf)
		if n > 0 && emit != nil {
			emit(terminal.DecodeOutput(buf[:n]))
		}
		if err != nil {
			return
		}
	}
}

// Run 执行单条命令并实时推送输出（不保存完整输出）。
func Run(ctx context.Context, opts Options, onOutput func(string)) (Result, error) {
	cmd := buildCommand(ctx, opts.Command)
	cmd.Dir = opts.Cwd
	env := os.Environ()
	for k, v := range opts.Env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	setProcessGroup(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return Result{}, err
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); pumpOutput(stdout, onOutput) }()
	go func() { defer wg.Done(); pumpOutput(stderr, onOutput) }()
	wg.Wait()

	waitErr := cmd.Wait()
	res := Result{DurationMs: time.Since(start).Milliseconds()}
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			res.ExitCode = ee.ExitCode()
			return res, nil
		}
		res.Err = waitErr
		return res, waitErr
	}
	return res, nil
}

// Manager 跟踪运行中的本地命令，支持按 runID 终止进程树。
type Manager struct {
	mu      sync.Mutex
	jobs    map[string]*exec.Cmd
	cancels map[string]context.CancelFunc
	seq     int
}

func NewManager() *Manager {
	return &Manager{jobs: map[string]*exec.Cmd{}, cancels: map[string]context.CancelFunc{}}
}

// NextID 生成唯一的运行 ID，调用方可先持有 ID 再绑定输出回调。
func (m *Manager) NextID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	return fmt.Sprintf("c%d", m.seq)
}

// Start 启动异步命令，返回的 channel 在命令结束后收到唯一一条 Result。
func (m *Manager) Start(id string, parent context.Context, opts Options, onOutput func(string)) <-chan Result {
	if strings.TrimSpace(opts.Command) == "" {
		ch := make(chan Result, 1)
		ch <- Result{Err: errors.New("命令为空")}
		return ch
	}
	ctx := parent
	if ctx == nil {
		ctx = context.Background()
	}
	var cancel context.CancelFunc
	if opts.Timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, opts.Timeout)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	cmd := buildCommand(ctx, opts.Command)
	cmd.Dir = opts.Cwd
	env := os.Environ()
	for k, v := range opts.Env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	setProcessGroup(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		ch := make(chan Result, 1)
		ch <- Result{Err: err}
		return ch
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		ch := make(chan Result, 1)
		ch <- Result{Err: err}
		return ch
	}
	m.mu.Lock()
	m.jobs[id] = cmd
	m.cancels[id] = cancel
	m.mu.Unlock()

	ch := make(chan Result, 1)
	go func() {
		defer cancel()
		defer func() {
			m.mu.Lock()
			delete(m.jobs, id)
			delete(m.cancels, id)
			m.mu.Unlock()
		}()
		start := time.Now()
		if err := cmd.Start(); err != nil {
			ch <- Result{DurationMs: time.Since(start).Milliseconds(), Err: err}
			return
		}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); pumpOutput(stdout, onOutput) }()
		go func() { defer wg.Done(); pumpOutput(stderr, onOutput) }()
		wg.Wait()
		waitErr := cmd.Wait()
		res := Result{DurationMs: time.Since(start).Milliseconds()}
		if waitErr != nil {
			var ee *exec.ExitError
			if errors.As(waitErr, &ee) {
				res.ExitCode = ee.ExitCode()
			} else {
				res.Err = waitErr
			}
		}
		ch <- res
	}()
	return ch
}

// Cancel 终止命令及其子进程。
func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	cmd := m.jobs[id]
	cancel := m.cancels[id]
	m.mu.Unlock()
	if cancel == nil {
		return fmt.Errorf("命令不存在或已结束")
	}
	cancel()
	if cmd != nil && cmd.Process != nil {
		return killProcessTree(cmd)
	}
	return nil
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.jobs))
	for id := range m.jobs {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		_ = m.Cancel(id)
	}
}
