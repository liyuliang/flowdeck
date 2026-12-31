//go:build !windows

package terminal

import (
	"os"
	"os/exec"

	"github.com/creack/pty"
)

func ListShells() []ShellInfo {
	list := []ShellInfo{}
	add := func(id, name, path string) {
		if path != "" {
			list = append(list, ShellInfo{ID: id, Name: name, Path: path})
		}
	}
	if p := os.Getenv("SHELL"); p != "" {
		add("default", "默认 Shell", p)
	}
	for _, cand := range []struct{ id, name, path string }{
		{"zsh", "zsh", "/bin/zsh"}, {"bash", "bash", "/bin/bash"}, {"sh", "sh", "/bin/sh"},
	} {
		if _, err := os.Stat(cand.path); err == nil {
			add(cand.id, cand.name, cand.path)
		}
	}
	if len(list) == 0 {
		add("sh", "sh", "/bin/sh")
	}
	return list
}

type unixBackend struct {
	cmd    *exec.Cmd
	master *os.File
}

func startBackend(sh *ShellInfo, cwd string, cols, rows int) (backend, error) {
	cmd := exec.Command(sh.Path)
	if cwd != "" {
		cmd.Dir = cwd
	}
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	f, err := pty.Start(cmd)
	if err != nil {
		return nil, err
	}
	_ = pty.Setsize(f, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	return &unixBackend{cmd: cmd, master: f}, nil
}

func (b *unixBackend) Write(p []byte) (int, error) { return b.master.Write(p) }
func (b *unixBackend) Resize(cols, rows int) error {
	return pty.Setsize(b.master, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
}
func (b *unixBackend) StartRead(emit func([]byte), done func(int)) {
	fw := newFrameWriter(emit)
	go func() {
		defer fw.close()
		buf := make([]byte, 4096)
		for {
			n, err := b.master.Read(buf)
			if n > 0 {
				fw.push(append([]byte(nil), buf[:n]...))
			}
			if err != nil {
				break
			}
		}
		code := 0
		if err := b.cmd.Wait(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				code = -1
			}
		}
		done(code)
	}()
}
func (b *unixBackend) Kill() error {
	if b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
	}
	return b.master.Close()
}
