package commandrunner

import (
	"context"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestSubstituteVariables(t *testing.T) {
	got := SubstituteVariables("echo $PIPELINE_ID ${REPO_PATH} $UNKNOWN", map[string]string{
		"PIPELINE_ID": "123",
		"REPO_PATH":   "D:/work/repo",
	})
	want := "echo 123 D:/work/repo $UNKNOWN"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestIsDangerous(t *testing.T) {
	cases := map[string]bool{
		"echo hello":                      false,
		"rm -rf /":                        true,
		"git push origin main --force":    true,
		"git reset --hard HEAD~1":         true,
		"format C:":                       true,
		"shutdown /s /t 0":                true,
		"del /f /s /q C:\\tmp":            true,
		"go test ./...":                   false,
	}
	for cmd, want := range cases {
		if got := IsDangerous(cmd); got != want {
			t.Errorf("IsDangerous(%q) = %v, want %v", cmd, got, want)
		}
	}
}

func TestRunCapturesOutputAndExitCode(t *testing.T) {
	var mu sync.Mutex
	var out strings.Builder
	opts := Options{Command: `echo flowdeck-ok`}
	res, err := Run(context.Background(), opts, func(s string) {
		mu.Lock()
		out.WriteString(s)
		mu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("exit=%d", res.ExitCode)
	}
	if !strings.Contains(strings.ToLower(out.String()), "flowdeck-ok") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestManagerCancel(t *testing.T) {
	m := NewManager()
	id := m.NextID()
	slow := "sleep 30"
	if runtime.GOOS == "windows" {
		slow = "ping -n 30 127.0.0.1"
	}
	ch := m.Start(id, context.Background(), Options{Command: slow}, nil)
	if err := m.Cancel(id); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	res := <-ch
	if res.Err == nil && res.ExitCode == 0 {
		t.Fatalf("expected non-zero result after cancel, got %+v", res)
	}
}
