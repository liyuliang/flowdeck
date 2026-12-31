//go:build windows

package terminal

import (
	"encoding/base64"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConPTYSession(t *testing.T) {
	shells := ListShells()
	if len(shells) == 0 {
		t.Fatal("未探测到 Shell")
	}
	var mu sync.Mutex
	var out strings.Builder
	done := make(chan int, 1)
	m := NewManager(func(id, chunk string) {
		b, err := base64.StdEncoding.DecodeString(chunk)
		if err != nil {
			return
		}
		mu.Lock()
		out.Write(b)
		mu.Unlock()
	}, func(id string, code int) {
		done <- code
	})
	info, err := m.Open("cmd", "", 80, 24)
	if err != nil {
		t.Fatalf("ConPTY 启动失败: %v", err)
	}
	defer m.CloseAll()
	time.Sleep(300 * time.Millisecond)
	if err := m.Write(info.ID, "echo FLOWDECK-PTY-OK\r\n"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if err := m.Write(info.ID, "exit\r\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		mu.Lock()
		got := out.String()
		mu.Unlock()
		t.Fatalf("终端会话未退出，输出: %q", got)
	}
	mu.Lock()
	got := out.String()
	mu.Unlock()
	if !strings.Contains(got, "FLOWDECK-PTY-OK") {
		t.Fatalf("未收到预期回显: %q", got)
	}
}
