//go:build windows

package terminal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/UserExistsError/conpty"
)

func ListShells() []ShellInfo {
	list := []ShellInfo{}
	add := func(id, name, path string) {
		if path != "" {
			list = append(list, ShellInfo{ID: id, Name: name, Path: path})
		}
	}
	if p, err := exec.LookPath("pwsh.exe"); err == nil {
		add("pwsh", "PowerShell 7", p)
	}
	if p, err := exec.LookPath("powershell.exe"); err == nil {
		add("powershell", "PowerShell", p)
	}
	for _, p := range []string{`C:\Program Files\Git\bin\bash.exe`, `C:\Program Files (x86)\Git\bin\bash.exe`} {
		if _, err := os.Stat(p); err == nil {
			add("gitbash", "Git Bash", p)
			break
		}
	}
	if p, err := exec.LookPath("cmd.exe"); err == nil {
		add("cmd", "CMD", p)
	}
	if len(list) == 0 {
		add("cmd", "CMD", `C:\Windows\System32\cmd.exe`)
	}
	return list
}

type winBackend struct {
	cpty *conpty.ConPty
	once sync.Once
}

func startBackend(sh *ShellInfo, cwd string, cols, rows int) (backend, error) {
	if !conpty.IsConPtyAvailable() {
		return nil, fmt.Errorf("当前 Windows 版本不支持 ConPTY（需 10 1809 及以上）")
	}
	opts := []conpty.ConPtyOption{conpty.ConPtyDimensions(cols, rows)}
	if cwd != "" {
		opts = append(opts, conpty.ConPtyWorkDir(cwd))
	}
	c, err := conpty.Start(sh.Path, opts...)
	if err != nil {
		return nil, fmt.Errorf("启动 %s 失败: %w", sh.Name, err)
	}
	return &winBackend{cpty: c}, nil
}

func (b *winBackend) Write(p []byte) (int, error) { return b.cpty.Write(p) }
func (b *winBackend) Resize(cols, rows int) error  { return b.cpty.Resize(cols, rows) }

func (b *winBackend) StartRead(emit func([]byte), done func(int)) {
	fw := newFrameWriter(emit)
	exit := make(chan int, 1)
	// ConPTY 的 Read 在子进程退出后可能仍阻塞，需独立等待进程退出并释放管道。
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Hour)
		defer cancel()
		code, _ := b.cpty.Wait(ctx)
		exit <- int(code)
	}()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := b.cpty.Read(buf)
			if n > 0 {
				fw.push(append([]byte(nil), buf[:n]...))
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		code := <-exit
		time.Sleep(80 * time.Millisecond)
		_ = b.Kill()
		fw.close()
		b.once.Do(func() { done(code) })
	}()
}

func (b *winBackend) Kill() error {
	if pid := b.cpty.Pid(); pid > 0 {
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
	}
	return b.cpty.Close()
}
